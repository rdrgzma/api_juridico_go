package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Cliente = factory.New(func(fake *factory.Faker) models.Cliente {
	return models.Cliente{
		Nome:                fake.Name(),
		Email:               fake.Unique().Email(),
		Empresa:             fake.Company(),
		Plano:               models.PlanoBasico,
		Perfil:              models.PerfilAPI,
		ValorMensalCentavos: 19900,
		LimiteMensal:        1000,
		LimitePorMinuto:     60,
		Ativo:               true,
	}
})

func Suspenso(_ *factory.Faker, cliente *models.Cliente) {
	cliente.Ativo = false
}

func Pro(_ *factory.Faker, cliente *models.Cliente) {
	cliente.Plano = models.PlanoPro
	cliente.ValorMensalCentavos = 49900
	cliente.LimiteMensal = 5000
	cliente.LimitePorMinuto = 120
}

func PerfilWeb(_ *factory.Faker, cliente *models.Cliente) {
	cliente.Perfil = models.PerfilWeb
}

func PerfilAmbos(_ *factory.Faker, cliente *models.Cliente) {
	cliente.Perfil = models.PerfilAmbos
}
