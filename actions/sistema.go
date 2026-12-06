package actions

import (
	"context"
	"strings"
	"time"
	_ "time/tzdata"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type TimezoneOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

var TimezonesDisponiveis = []TimezoneOption{
	{ID: "America/Sao_Paulo", Label: "Brasília / São Paulo / Sul / Sudeste (UTC-03:00)"},
	{ID: "America/Fortaleza", Label: "Nordeste — Fortaleza / Recife / Salvador (UTC-03:00)"},
	{ID: "America/Belem", Label: "Pará / Amapá — Belém (UTC-03:00)"},
	{ID: "America/Manaus", Label: "Amazonas / Roraima / Rondônia — Manaus (UTC-04:00)"},
	{ID: "America/Cuiaba", Label: "Mato Grosso / Mato Grosso do Sul — Cuiabá (UTC-04:00)"},
	{ID: "America/Rio_Branco", Label: "Acre — Rio Branco (UTC-05:00)"},
	{ID: "America/Noronha", Label: "Fernando de Noronha (UTC-02:00)"},
	{ID: "America/Argentina/Buenos_Aires", Label: "Buenos Aires (UTC-03:00)"},
	{ID: "America/New_York", Label: "Nova York — Eastern Time"},
	{ID: "Europe/Lisbon", Label: "Lisboa — Portugal"},
	{ID: "Europe/Madrid", Label: "Madri — Espanha"},
	{ID: "UTC", Label: "UTC (Tempo Universal Coordenado)"},
}

func DefaultConfiguracaoSistema() models.ConfiguracaoSistema {
	return models.ConfiguracaoSistema{
		Timezone:            "America/Sao_Paulo",
		FormatoData:         "02/01/2006",
		FormatoHora:         "15:04",
		ExibirSiglaFuso:     true,
		OffsetMinutosAjuste: 0,
	}
}

func NormalizarFormatoData(raw string) string {
	switch strings.TrimSpace(raw) {
	case "2006-01-02", "01/02/2006", "02/01/2006":
		return strings.TrimSpace(raw)
	default:
		return "02/01/2006"
	}
}

func NormalizarFormatoHora(raw string) string {
	switch strings.TrimSpace(raw) {
	case "15:04:05", "03:04 PM", "15:04":
		return strings.TrimSpace(raw)
	default:
		return "15:04"
	}
}

func ObterConfiguracaoSistema(ctx context.Context) models.ConfiguracaoSistema {
	def := DefaultConfiguracaoSistema()
	if ctx == nil {
		return def
	}
	cfg, err := model.Query[models.ConfiguracaoSistema]().OrderBy("id").First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return def
		}
		return def
	}
	if strings.TrimSpace(cfg.Timezone) == "" {
		cfg.Timezone = def.Timezone
	}
	cfg.FormatoData = NormalizarFormatoData(cfg.FormatoData)
	cfg.FormatoHora = NormalizarFormatoHora(cfg.FormatoHora)
	if cfg.OffsetMinutosAjuste < -720 {
		cfg.OffsetMinutosAjuste = -720
	} else if cfg.OffsetMinutosAjuste > 720 {
		cfg.OffsetMinutosAjuste = 720
	}
	return cfg
}

func LocationFromConfig(cfg models.ConfiguracaoSistema) *time.Location {
	tz := strings.TrimSpace(cfg.Timezone)
	if tz == "" {
		tz = "America/Sao_Paulo"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("BRT", -3*3600)
	}
	return loc
}

func AdminLocation(ctx context.Context) (*time.Location, models.ConfiguracaoSistema) {
	cfg := ObterConfiguracaoSistema(ctx)
	return LocationFromConfig(cfg), cfg
}

func ConverterComConfig(t time.Time, cfg models.ConfiguracaoSistema) time.Time {
	loc := LocationFromConfig(cfg)
	local := t.In(loc)
	if cfg.OffsetMinutosAjuste != 0 {
		local = local.Add(time.Duration(cfg.OffsetMinutosAjuste) * time.Minute)
	}
	return local
}

func ConverterParaHorarioAdmin(ctx context.Context, t time.Time) (time.Time, models.ConfiguracaoSistema) {
	cfg := ObterConfiguracaoSistema(ctx)
	return ConverterComConfig(t, cfg), cfg
}

func AgoraAdmin(ctx context.Context) time.Time {
	t, _ := ConverterParaHorarioAdmin(ctx, time.Now().UTC())
	return t
}

func FormatarDataComConfig(t time.Time, cfg models.ConfiguracaoSistema) string {
	return ConverterComConfig(t, cfg).Format(NormalizarFormatoData(cfg.FormatoData))
}

func FormatarDataAdmin(ctx context.Context, t time.Time) string {
	cfg := ObterConfiguracaoSistema(ctx)
	return FormatarDataComConfig(t, cfg)
}

func FormatarDataHoraComConfig(t time.Time, cfg models.ConfiguracaoSistema) string {
	local := ConverterComConfig(t, cfg)
	layout := NormalizarFormatoData(cfg.FormatoData) + " " + NormalizarFormatoHora(cfg.FormatoHora)
	out := local.Format(layout)
	if cfg.ExibirSiglaFuso {
		zoneName, offsetSec := local.Zone()
		if cfg.OffsetMinutosAjuste == 0 && zoneName != "" {
			out += " (" + zoneName + ")"
		} else {
			sign := "+"
			off := offsetSec + int(cfg.OffsetMinutosAjuste)*60
			if off < 0 {
				sign = "-"
				off = -off
			}
			hours := off / 3600
			mins := (off % 3600) / 60
			if mins == 0 {
				out += " (UTC" + sign + pad2(hours) + ")"
			} else {
				out += " (UTC" + sign + pad2(hours) + ":" + pad2(mins) + ")"
			}
		}
	}
	return out
}

func FormatarDataHoraAdmin(ctx context.Context, t time.Time) string {
	cfg := ObterConfiguracaoSistema(ctx)
	return FormatarDataHoraComConfig(t, cfg)
}

func pad2(v int) string {
	if v < 10 {
		return "0" + string(rune('0'+v))
	}
	return string(rune('0'+v/10)) + string(rune('0'+v%10))
}
