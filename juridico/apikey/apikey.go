package apikey

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/time/rate"

	"app/juridico/domain"
	"app/models"
)

type Identidade struct {
	ClienteID       int64
	NomeCliente     string
	Plano           string
	LimiteMensal    *int64
	LimitePorMinuto int64
	ChaveID         int64
	EhInterna       bool
}

func IdentidadeFromCliente(cliente models.Cliente) *Identidade {
	lim := cliente.LimiteMensal
	return &Identidade{
		ClienteID:       cliente.ID,
		NomeCliente:     cliente.Nome,
		Plano:           string(cliente.Plano),
		LimiteMensal:    &lim,
		LimitePorMinuto: cliente.LimitePorMinuto,
		ChaveID:         0,
		EhInterna:       false,
	}
}

type Service struct {
	chavesInternas   map[string][32]byte
	limitersCliente  sync.Map
	limitersIPFalhas sync.Map
	limitePadraoRPM  int64
}

func NewService(chavesInternasCSV string, limitePadraoRPM int64) *Service {
	if limitePadraoRPM <= 0 {
		limitePadraoRPM = 60
	}

	return &Service{
		chavesInternas:  parseChavesInternas(chavesInternasCSV),
		limitePadraoRPM: limitePadraoRPM,
	}
}

func HashSHA256(chave string) string {
	h := sha256.Sum256([]byte(chave))
	return hex.EncodeToString(h[:])
}

func GenerateKey() (plain, prefixo, hash string, err error) {
	raw := make([]byte, 24)
	if _, err = rand.Read(raw); err != nil {
		return "", "", "", fmt.Errorf("gerar chave de api: %w", err)
	}

	plain = "rj_live_" + hex.EncodeToString(raw)
	prefixo = plain[:16]
	hash = HashSHA256(plain)

	return plain, prefixo, hash, nil
}

func (s *Service) Autenticar(ctx context.Context, chave, ip string) (*Identidade, error) {
	if s.ipBloqueado(ip) {
		return nil, domain.NovoErroComRetry(429, "muitas_tentativas", "Muitas tentativas com chave inválida. Aguarde.", 60)
	}

	if chave == "" || len(chave) > 200 {
		s.registrarFalhaIP(ip)
		return nil, domain.ErrNaoAutorizado
	}

	hashRecebido := sha256.Sum256([]byte(chave))
	hashHex := hex.EncodeToString(hashRecebido[:])

	for nome, hashEsperado := range s.chavesInternas {
		if hmac.Equal(hashRecebido[:], hashEsperado[:]) {
			return &Identidade{
				NomeCliente:     nome,
				Plano:           "interno",
				LimiteMensal:    nil,
				LimitePorMinuto: s.limitePadraoRPM,
				EhInterna:       true,
			}, nil
		}
	}

	type chaveClienteRow struct {
		ChaveID         int64  `db:"chave_id"`
		ClienteID       int64  `db:"cliente_id"`
		NomeCliente     string `db:"nome"`
		Ativo           bool   `db:"ativo"`
		Plano           string `db:"plano"`
		Perfil          string `db:"perfil"`
		LimiteMensal    int64  `db:"limite_mensal"`
		LimitePorMinuto int64  `db:"limite_por_minuto"`
	}

	row, err := db.SelectOne[chaveClienteRow](ctx, `
		SELECT k.id AS chave_id, c.id AS cliente_id, c.nome, c.ativo, c.plano, c.perfil, c.limite_mensal, c.limite_por_minuto
		FROM chaves k
		JOIN clientes c ON c.id = k.cliente_id
		WHERE k.hash = ? AND k.revogada_em IS NULL
	`, hashHex)
	if err != nil {
		if db.IsNotFound(err) {
			s.registrarFalhaIP(ip)
			return nil, domain.ErrNaoAutorizado
		}
		return nil, domain.ErrErroInterno
	}

	if !row.Ativo {
		return nil, domain.ErrContaSuspensa
	}

	if !(models.Cliente{Perfil: models.PerfilCliente(row.Perfil)}).PermiteAPI() {
		return nil, domain.NovoErroAPI(403, "perfil_sem_api",
			"Esta conta possui perfil exclusivo Web e não permite chamadas diretas à API. Solicite ao administrador a ativação do perfil API ou Ambos.")
	}

	lim := row.LimiteMensal
	return &Identidade{
		ClienteID:       row.ClienteID,
		NomeCliente:     row.NomeCliente,
		Plano:           row.Plano,
		LimiteMensal:    &lim,
		LimitePorMinuto: row.LimitePorMinuto,
		ChaveID:         row.ChaveID,
		EhInterna:       false,
	}, nil
}

func (s *Service) VerificarLimiteTaxa(identidade *Identidade) bool {
	rpm := identidade.LimitePorMinuto
	if rpm <= 0 {
		rpm = s.limitePadraoRPM
	}

	key := fmt.Sprintf("cli:%d:%s", identidade.ClienteID, identidade.NomeCliente)
	val, _ := s.limitersCliente.LoadOrStore(key, rate.NewLimiter(rate.Every(time.Minute/time.Duration(rpm)), int(rpm)))
	limiter := val.(*rate.Limiter)

	return limiter.Allow()
}

type ReservaCota struct {
	Permitido  bool
	UsoID      int64
	UsadoNoMes int64
}

func (s *Service) ReservarCota(ctx context.Context, identidade *Identidade, metodo, caminho, ip string, cobravel bool) (ReservaCota, error) {
	if identidade == nil || identidade.EhInterna || identidade.LimiteMensal == nil {
		return ReservaCota{Permitido: true}, nil
	}

	agora := date.Now(ctx).UTC()
	inicioMes := InicioDoMesBrasil(agora)

	return db.TransactionValue(ctx, func(txCtx context.Context) (ReservaCota, error) {
		usado, err := db.SelectOne[int64](txCtx, `
			SELECT COUNT(*) FROM usos WHERE cliente_id = ? AND cobrado = 1 AND momento >= ?
		`, identidade.ClienteID, inicioMes)
		if err != nil {
			return ReservaCota{}, fmt.Errorf("contar consumo mensal: %w", err)
		}

		clienteID := identidade.ClienteID
		var chaveIDPtr *int64
		if identidade.ChaveID > 0 {
			id := identidade.ChaveID
			chaveIDPtr = &id
		}

		if cobravel && usado >= *identidade.LimiteMensal {
			status402 := int64(402)
			msZero := int64(0)
			uso := models.Uso{
				ClienteID: &clienteID,
				ChaveID:   chaveIDPtr,
				Momento:   agora,
				Metodo:    metodo,
				Rota:      caminho,
				Caminho:   caminho,
				Status:    &status402,
				Ms:        &msZero,
				IP:        ip,
				Cobravel:  true,
				Cobrado:   false,
			}
			_ = model.Create(txCtx, &uso)
			return ReservaCota{Permitido: false, UsadoNoMes: usado}, nil
		}

		uso := models.Uso{
			ClienteID: &clienteID,
			ChaveID:   chaveIDPtr,
			Momento:   agora,
			Metodo:    metodo,
			Rota:      caminho,
			Caminho:   caminho,
			IP:        ip,
			Cobravel:  cobravel,
			Cobrado:   cobravel,
		}
		if err := model.Create(txCtx, &uso); err != nil {
			return ReservaCota{}, fmt.Errorf("registrar uso: %w", err)
		}

		if chaveIDPtr != nil {
			_, _ = db.Exec(txCtx, "UPDATE chaves SET ultimo_uso = ?, updated_at = ? WHERE id = ?", agora, agora, *chaveIDPtr)
		}

		totalUsado := usado
		if cobravel {
			totalUsado++
		}

		return ReservaCota{
			Permitido:  true,
			UsoID:      uso.ID,
			UsadoNoMes: totalUsado,
		}, nil
	})
}

func (s *Service) FinalizarUso(ctx context.Context, usoID int64, status int, ms int64, rota string) error {
	if usoID <= 0 {
		return nil
	}

	_, err := db.Exec(ctx, `
		UPDATE usos
		SET status = ?, ms = ?, rota = ?,
		    cobrado = CASE WHEN cobravel = 1 AND ? < 400 THEN 1 ELSE 0 END
		WHERE id = ?
	`, status, ms, rota, status, usoID)

	return err
}

func (s *Service) ObterConsumoMes(ctx context.Context, clienteID int64) (int64, error) {
	inicioMes := InicioDoMesBrasil(date.Now(ctx).UTC())

	return db.SelectOne[int64](ctx, `
		SELECT COUNT(*) FROM usos WHERE cliente_id = ? AND cobrado = 1 AND momento >= ?
	`, clienteID, inicioMes)
}

func InicioDoMesBrasil(now time.Time) time.Time {
	loc := brasilLocation()
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc).UTC()
}

func InicioDoProximoMesBrasil(now time.Time) time.Time {
	loc := brasilLocation()
	local := now.In(loc)
	ano := local.Year()
	mes := local.Month() + 1
	if mes > 12 {
		mes = 1
		ano++
	}
	return time.Date(ano, mes, 1, 0, 0, 0, 0, loc).UTC()
}

func brasilLocation() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*3600)
	}
	return loc
}

func (s *Service) ipBloqueado(ip string) bool {
	val, ok := s.limitersIPFalhas.Load(ip)
	if !ok {
		return false
	}
	limiter := val.(*rate.Limiter)
	return !limiter.Allow()
}

func (s *Service) registrarFalhaIP(ip string) {
	val, _ := s.limitersIPFalhas.LoadOrStore(ip, rate.NewLimiter(rate.Every(15*time.Minute/10), 10))
	limiter := val.(*rate.Limiter)
	_ = limiter.Allow()
}

func parseChavesInternas(texto string) map[string][32]byte {
	chaves := make(map[string][32]byte)
	for _, item := range strings.Split(texto, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		partes := strings.SplitN(item, ":", 2)
		if len(partes) == 2 && len(strings.TrimSpace(partes[1])) >= 32 {
			nome := strings.TrimSpace(partes[0])
			chave := strings.TrimSpace(partes[1])
			chaves[nome] = sha256.Sum256([]byte(chave))
		}
	}
	return chaves
}
