package configuracoes

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type updateSistemaInput struct {
	Timezone            string `json:"timezone"`
	FormatoData         string `json:"formato_data"`
	FormatoHora         string `json:"formato_hora"`
	ExibirSiglaFuso     bool   `json:"exibir_sigla_fuso"`
	OffsetMinutosAjuste int64  `json:"offset_minutos_ajuste"`
}

func Show(r *web.Request) *web.Response {
	cfg := actions.ObterConfiguracaoSistema(r)
	agoraUTC := time.Now().UTC()
	preview := actions.FormatarDataHoraAdmin(r, agoraUTC)

	return inertia.Render("Admin/Configuracoes", inertia.Props{
		"config":        cfg,
		"timezones":     actions.TimezonesDisponiveis,
		"previewAgora":  preview,
		"horaServidor":  agoraUTC.Format(time.RFC3339),
	})
}

func Update(r *web.Request) *web.Response {
	input, err := r.Bind[updateSistemaInput]()
	if err != nil {
		return web.Fail(err)
	}

	tz := strings.TrimSpace(input.Timezone)
	if tz == "" {
		tz = "America/Sao_Paulo"
	}
	if _, lErr := time.LoadLocation(tz); lErr != nil {
		r.Session().Flash("erro", "Fuso horário inválido. Selecione um fuso horário IANA válido.")
		return web.RedirectRoute("admin.configuracoes.show")
	}

	offset := input.OffsetMinutosAjuste
	if offset < -720 {
		offset = -720
	} else if offset > 720 {
		offset = 720
	}

	cfg, findErr := model.Query[models.ConfiguracaoSistema]().OrderBy("id").First(r)
	isNew := db.IsNotFound(findErr)
	if findErr != nil && !isNew {
		return web.Fail(findErr)
	}

	cfg.Timezone = tz
	cfg.FormatoData = actions.NormalizarFormatoData(input.FormatoData)
	cfg.FormatoHora = actions.NormalizarFormatoHora(input.FormatoHora)
	cfg.ExibirSiglaFuso = input.ExibirSiglaFuso
	cfg.OffsetMinutosAjuste = offset

	if isNew {
		if err := model.Create(r, &cfg); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := model.Save(r, &cfg); err != nil {
			return web.Fail(err)
		}
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"configuracoes_sistema_atualizadas",
		"configuracoes_sistema",
		fmt.Sprintf("Data e hora configuradas (timezone=%s, formato=%s %s, offset=%dmin)", cfg.Timezone, cfg.FormatoData, cfg.FormatoHora, cfg.OffsetMinutosAjuste),
		r.IP(),
	)

	r.Session().Flash("toast", "Ajustes de data, hora e fuso horário salvos com sucesso. Os relatórios já utilizam o novo horário.")
	return web.RedirectRoute("admin.configuracoes.show")
}
