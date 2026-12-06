package actions

import (
	"strings"
	"testing"
	"time"

	"app/models"
)

func TestAdminTimezoneFormattingAndOffset(t *testing.T) {
	refUTC := time.Date(2026, 12, 6, 16, 40, 0, 0, time.UTC)

	cfgSP := DefaultConfiguracaoSistema()
	gotSP := FormatarDataHoraComConfig(refUTC, cfgSP)
	if !strings.HasPrefix(gotSP, "06/12/2026 13:40") {
		t.Fatalf("esperado horário de Brasília 06/12/2026 13:40, obtido: %s", gotSP)
	}

	cfgManaus := models.ConfiguracaoSistema{
		Timezone:            "America/Manaus",
		FormatoData:         "2006-01-02",
		FormatoHora:         "15:04:05",
		ExibirSiglaFuso:     true,
		OffsetMinutosAjuste: 60,
	}
	gotManaus := FormatarDataHoraComConfig(refUTC, cfgManaus)
	if !strings.HasPrefix(gotManaus, "2026-12-06 13:40:00") || !strings.Contains(gotManaus, "UTC-03") {
		t.Fatalf("esperado 2026-12-06 13:40:00 (UTC-03) com offset +60min em Manaus, obtido: %s", gotManaus)
	}

	if got := NormalizarFormatoData("invalid"); got != "02/01/2006" {
		t.Fatalf("esperado 02/01/2006 para formato inválido, obtido: %s", got)
	}
	if got := NormalizarFormatoHora("03:04 PM"); got != "03:04 PM" {
		t.Fatalf("esperado 03:04 PM, obtido: %s", got)
	}
}
