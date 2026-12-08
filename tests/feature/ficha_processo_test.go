package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/juridico/domain"
	"app/juridico/orquestrador"
	"app/models"
	"app/tests"
)

func TestFichaProcessoCarteiraLocalPolosManuaisEPermissoes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 1. Escritório A (perfil web) com processo salvo localmente (sem polos públicos + dois atos no mesmo dia)
	cliA, userA, _ := createPortalUserComPerfil(t, client, "ficha-a@escritorio.com.br", "segredo123", models.PerfilWeb, 50)
	cliA.CadastrosJuridicosHabilitado = true
	if err := model.Save(ctx, &cliA); err != nil {
		t.Fatal(err)
	}
	coletaSnapshot := time.Date(2026, 8, 7, 15, 0, 0, 0, time.UTC)

	procSemPolo := models.ProcessoJuridico{
		ClienteID:            cliA.ID,
		NumeroCNJ:            "5002430-32.2026.8.21.0141",
		Tribunal:             "TJRS",
		Titulo:               "",
		UltimoSincronizadoEm: &coletaSnapshot,
	}
	if err := model.Create(ctx, &procSemPolo); err != nil {
		t.Fatal(err)
	}

	// Dois atos distintos na mesma data (07/08/2026): Conclusão para despacho e Expedição de documento
	dia := time.Date(2026, 8, 7, 10, 0, 0, 0, time.UTC)
	mov1 := models.ProcessoMovimentacao{
		ClienteID:          cliA.ID,
		ProcessoJuridicoID: procSemPolo.ID,
		DataMovimento:      &dia,
		DataFormatada:      "07/08/2026",
		Tipo:               "despacho",
		Descricao:          "Conclusos para despacho",
		Complemento:        "Conclusos para despacho",
		Orgao:              "1ª Vara Cível",
		Fonte:              "datajud",
	}
	mov2 := models.ProcessoMovimentacao{
		ClienteID:          cliA.ID,
		ProcessoJuridicoID: procSemPolo.ID,
		DataMovimento:      &dia,
		DataFormatada:      "07/08/2026",
		Tipo:               "outro",
		Descricao:          "Expedição de mandado de citação",
		Complemento:        "Mandado encaminhado para cumprimento",
		Orgao:              "1ª Vara Cível",
		Fonte:              "datajud",
	}
	if err := model.Create(ctx, &mov1); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &mov2); err != nil {
		t.Fatal(err)
	}

	// Salva snapshot local L2 sem polos (apenas capa/órgão) para testar composição estritamente local
	orquestrador.NovaSQLitePersistencia().SalvarSnapshot(ctx, &domain.Processo{
		Numero:                          "5002430-32.2026.8.21.0141",
		NumeroDigitos:                   "50024303220268210141",
		Tribunal:                        "TJRS",
		Grau:                            "G1",
		Classe:                          "Procedimento Comum Cível",
		Assunto:                         "Responsabilidade Civil",
		OrgaoJulgador:                   "1ª Vara Cível",
		Comarca:                         "Canoas",
		DataUltimaMovimentacaoFormatada: "07/08/2026",
		Fontes:                          []string{"datajud"},
	}, true)

	// Abre a ficha salva na carteira sem chamadas externas
	page := client.ActingAs(&userA).
		Get(fmt.Sprintf("/portal/processos/%d", procSemPolo.ID)).
		AssertOK().
		AssertInertia("Portal/ProcessoDetalhe").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Has("fichaProcesso").Has("rastreabilidade").Has("movimentacoes")
		})
	for _, esperado := range []string{
		`"numero":"5002430-32.2026.8.21.0141"`,
		`"orgao_julgador":"1ª Vara Cível"`,
		`"coletado_em":"2026-08-07T15:00:00Z"`,
		`"atualizacao_agendada":false`,
		`"Conclusos para despacho"`,
		`"Expedição de mandado de citação"`,
	} {
		if !strings.Contains(page.Body, esperado) {
			t.Fatalf("esperava %s no payload Inertia da ficha, não encontrado", esperado)
		}
	}

	// 2. Processo com parte cadastrada manualmente pelo escritório (origem = escritorio)
	cliAdv := models.ClienteAdvogado{
		ClienteID: cliA.ID,
		Nome:      "Maria da Silva (Cliente Escritório)",
		CpfCnpj:   "123.456.789-00",
		Ativo:     true,
	}
	if err := model.Create(ctx, &cliAdv); err != nil {
		t.Fatal(err)
	}
	procComParteManual := models.ProcessoJuridico{
		ClienteID:         cliA.ID,
		ClienteAdvogadoID: &cliAdv.ID,
		PoloCliente:       "ATIVO",
		NumeroCNJ:         "0000832-35.2018.4.01.3202",
		Tribunal:          "TRF1",
	}
	if err := model.Create(ctx, &procComParteManual); err != nil {
		t.Fatal(err)
	}

	pageManual := client.ActingAs(&userA).
		Get(fmt.Sprintf("/portal/processos/%d", procComParteManual.ID)).
		AssertOK().
		AssertInertia("Portal/ProcessoDetalhe").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Has("fichaProcesso")
		})
	for _, esperado := range []string{
		`"Maria da Silva (Cliente Escritório)"`,
		`"origem":"escritorio"`,
	} {
		if !strings.Contains(pageManual.Body, esperado) {
			t.Fatalf("esperava %s no payload Inertia com parte manual, não encontrado", esperado)
		}
	}

	// 3. Isolamento de tenant e permissões nos dois pontos de entrada
	cliB, userB, _ := createPortalUserComPerfil(t, client, "ficha-b@outro.com.br", "segredo123", models.PerfilAmbos, 50)
	cliB.CadastrosJuridicosHabilitado = true
	_ = model.Save(ctx, &cliB)
	client.ActingAs(&userB).
		Get(fmt.Sprintf("/portal/processos/%d", procSemPolo.ID)).
		AssertStatus(http.StatusNotFound)

	// Perfil exclusivo API não pode consultar na Área Web
	_, userAPIOnly, _ := createPortalUserComPerfil(t, client, "apionly-ficha@escritorio.com.br", "segredo123", models.PerfilAPI, 50)
	client.ActingAs(&userAPIOnly).
		PostJSON("/portal/web/processos/consultar", map[string]any{
			"numero": "5002430-32.2026.8.21.0141",
			"modo":   "completo",
		}).
		AssertStatus(http.StatusForbidden)
}
