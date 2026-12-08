package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/model"
	"golang.org/x/sync/singleflight"

	"app/juridico/cnj"
	"app/juridico/domain"
	"app/juridico/fontes/mni"
	"app/models"
	"app/services"
	"app/support/vault"
)

var mniSingleflight singleflight.Group

func MontarCredencialExecucaoMNI(ctx context.Context, cred models.CredencialTribunal) (mni.CredencialExecucao, error) {
	endpoints := mni.ResolverEndpoints(cred.Tribunal, cred.EndpointWSDL)
	if len(endpoints) == 0 {
		return mni.CredencialExecucao{}, errors.New("endpoint WSDL/SOAP MNI não configurado para o tribunal " + cred.Tribunal)
	}

	exec := mni.CredencialExecucao{
		Tribunal:      strings.ToUpper(strings.TrimSpace(cred.Tribunal)),
		Sistema:       cred.Sistema,
		Endpoints:     endpoints,
		IDConsultante: strings.TrimSpace(cred.IDConsultante),
	}

	usaSenha := cred.ModoAutenticacao == models.ModoMNIAutenticacaoSenha || cred.ModoAutenticacao == models.ModoMNIAutenticacaoAmbos
	usaCert := cred.ModoAutenticacao == models.ModoMNIAutenticacaoCertificadoA1 || cred.ModoAutenticacao == models.ModoMNIAutenticacaoAmbos

	if usaSenha && cred.SenhaCifrada != "" {
		plainSenha, err := vault.DecifrarTexto(ctx, cred.SenhaCifrada)
		if err != nil {
			return mni.CredencialExecucao{}, err
		}
		exec.SenhaConsultante = plainSenha
	}

	if usaCert {
		if cred.PfxCifrado == "" {
			return mni.CredencialExecucao{}, errors.New("certificado digital A1 (.pfx) não cadastrado para esta credencial")
		}
		pfxBytes, err := vault.DecifrarBytes(ctx, cred.PfxCifrado)
		if err != nil {
			return mni.CredencialExecucao{}, err
		}
		pfxSenha, err := vault.DecifrarTexto(ctx, cred.PfxSenhaCifrada)
		if err != nil {
			return mni.CredencialExecucao{}, err
		}
		info, err := vault.ExtrairCertificadoA1(pfxBytes, pfxSenha)
		if err != nil {
			return mni.CredencialExecucao{}, err
		}
		certCopy := info.TLSCert
		exec.TLSCert = &certCopy
	}

	return exec, nil
}

// ConsultarProcessoPriorizandoMNI verifica se o cliente possui credencial MNI 2.2.2 ativa
// (Certificado A1 e/ou login de advogado eproc/PJe) para o tribunal do processo. Se houver,
// consulta diretamente a base viva do tribunal em tempo real (sem CAPTCHA e sem depender da fila
// do DataJud) e faz fallback automático para DataJud + DJEN + Cache L2 caso necessário.
func ConsultarProcessoPriorizandoMNI(
	ctx context.Context,
	clienteID int64,
	numero string,
	comPublicacoes bool,
	modo string,
) (*domain.Processo, []string, error) {
	proc, avisos, _, err := ConsultarProcessoPriorizandoMNIRastreado(ctx, clienteID, numero, comPublicacoes, modo)
	return proc, avisos, err
}

func ConsultarProcessoPriorizandoMNIRastreado(
	ctx context.Context,
	clienteID int64,
	numero string,
	comPublicacoes bool,
	modo string,
) (*domain.Processo, []string, *domain.RastreabilidadeConsulta, error) {
	svcs := services.From(ctx)
	if svcs == nil || svcs.Orquestrador == nil {
		return nil, nil, nil, domain.ErrFonteIndisponivel
	}

	parsed := cnj.Parse(numero)
	if !parsed.Valido {
		return nil, nil, nil, domain.ErrNumeroInvalido
	}

	var avisosMNI []string
	var rastroMNI *domain.RastreabilidadeFonte
	if clienteID > 0 && modo != "rapido" && svcs.MNI != nil && clienteTemMNIHabilitado(ctx, clienteID) {
		cred, errCred := buscarCredencialAtivaCliente(ctx, clienteID, parsed.Tribunal)
		if errCred == nil && cred.ID > 0 {
			exec, errDec := MontarCredencialExecucaoMNI(ctx, cred)
			if errDec != nil {
				avisosMNI = append(avisosMNI, fmt.Sprintf("Credencial MNI (%s) inválida (%s); utilizando consulta pública CNJ.", parsed.Tribunal, errDec.Error()))
				rastroMNI = &domain.RastreabilidadeFonte{
					Fonte:    "mni",
					Nome:     "MNI 2.2.2",
					Estado:   domain.EstadoFonteIndisponivel,
					Origem:   domain.OrigemNaoAplicavel,
					Detalhes: errDec.Error(),
				}
			} else {
				sfKey := fmt.Sprintf("mni:%d:%d:%s", clienteID, cred.ID, parsed.Digitos)
				valMNI, errCall, _ := mniSingleflight.Do(sfKey, func() (any, error) {
					return svcs.MNI.ConsultarProcesso(ctx, exec, parsed.Formatado)
				})
				var procMNI *domain.Processo
				if errCall == nil && valMNI != nil {
					if p, okP := valMNI.(*domain.Processo); okP && p != nil {
						cp := *p
						procMNI = &cp
					}
				}
				if errCall == nil && procMNI != nil {
					avisosDJEN, rastro := svcs.Orquestrador.EnriquecerComDJENECacheRastreado(ctx, procMNI, comPublicacoes)
					return procMNI, avisosDJEN, rastro, nil
				}
				if errCall != nil {
					avisosMNI = append(avisosMNI, fmt.Sprintf("Consulta direta MNI (%s) falhou (%s); utilizando contingência DataJud/DJEN.", parsed.Tribunal, errCall.Error()))
					estadoMNI := domain.EstadoFonteIndisponivel
					if errors.Is(errCall, context.DeadlineExceeded) {
						estadoMNI = domain.EstadoFonteTempoEsgotado
					}
					rastroMNI = &domain.RastreabilidadeFonte{
						Fonte:    "mni",
						Nome:     "MNI 2.2.2",
						Estado:   estadoMNI,
						Origem:   domain.OrigemNaoAplicavel,
						Detalhes: errCall.Error(),
					}
				}
			}
		}
	}

	proc, avisos, rastro, err := svcs.Orquestrador.ConsultarProcessoDetalhadoRastreado(ctx, parsed.Formatado, comPublicacoes, modo)
	if len(avisosMNI) > 0 {
		avisos = append(avisosMNI, avisos...)
	}
	if rastro != nil {
		mniEntry := domain.RastreabilidadeFonte{
			Fonte:  "mni",
			Nome:   "MNI 2.2.2",
			Estado: domain.EstadoFonteNaoConsultada,
			Origem: domain.OrigemNaoAplicavel,
		}
		if rastroMNI != nil {
			mniEntry = *rastroMNI
		}
		rastro.Fontes = append([]domain.RastreabilidadeFonte{mniEntry}, rastro.Fontes...)
	}
	return proc, avisos, rastro, err
}

func clienteTemMNIHabilitado(ctx context.Context, clienteID int64) bool {
	var (
		cli models.Cliente
		err error
	)
	func() {
		defer func() { _ = recover() }()
		cli, err = model.Find[models.Cliente](ctx, clienteID)
	}()
	return err == nil && cli.Ativo && cli.MNIHabilitado
}

func buscarCredencialAtivaCliente(ctx context.Context, clienteID int64, tribunal string) (models.CredencialTribunal, error) {
	var zero models.CredencialTribunal
	var (
		cred models.CredencialTribunal
		err  error
	)
	func() {
		defer func() { _ = recover() }()
		cred, err = model.Query[models.CredencialTribunal]().
			WhereEq("cliente_id", clienteID).
			WhereEq("tribunal", strings.ToUpper(strings.TrimSpace(tribunal))).
			WhereEq("ativo", true).
			First(ctx)
	}()
	if err != nil {
		return zero, err
	}
	return cred, nil
}
