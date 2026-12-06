package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func EnsureDefaultCRMEtapas(ctx context.Context) error {
	count, err := model.Query[models.CRMEtapa]().Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	defaults := []models.CRMEtapa{
		{Slug: "novo", Nome: "Novo", Cor: "sky", Ordem: 1, PadraoInicial: true, EhConvertido: false},
		{Slug: "contatado", Nome: "Contatado", Cor: "amber", Ordem: 2, PadraoInicial: false, EhConvertido: false},
		{Slug: "qualificado", Nome: "Qualificado", Cor: "indigo", Ordem: 3, PadraoInicial: false, EhConvertido: false},
		{Slug: "convertido", Nome: "Convertido", Cor: "emerald", Ordem: 4, PadraoInicial: false, EhConvertido: true},
		{Slug: "perdido", Nome: "Perdido", Cor: "rose", Ordem: 5, PadraoInicial: false, EhConvertido: false},
	}

	for i := range defaults {
		if err := model.Create(ctx, &defaults[i]); err != nil {
			return err
		}
	}

	return nil
}

func ListarCRMEtapas(ctx context.Context) ([]models.CRMEtapa, error) {
	if err := EnsureDefaultCRMEtapas(ctx); err != nil {
		return nil, err
	}
	return model.Query[models.CRMEtapa]().OrderBy("ordem").OrderBy("id").Get(ctx)
}

func EtapaValidaNoCRM(ctx context.Context, slug string) (bool, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if slug == "" {
		return false, nil
	}
	if err := EnsureDefaultCRMEtapas(ctx); err != nil {
		return false, err
	}
	_, err := model.Query[models.CRMEtapa]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func EtapaInicialCRM(ctx context.Context) string {
	if err := EnsureDefaultCRMEtapas(ctx); err != nil {
		return string(models.StatusLeadNovo)
	}
	etapa, err := model.Query[models.CRMEtapa]().WhereEq("padrao_inicial", true).OrderBy("ordem").First(ctx)
	if err == nil && etapa.Slug != "" {
		return etapa.Slug
	}
	etapa, err = model.Query[models.CRMEtapa]().OrderBy("ordem").First(ctx)
	if err == nil && etapa.Slug != "" {
		return etapa.Slug
	}
	return string(models.StatusLeadNovo)
}
