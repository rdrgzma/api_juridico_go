package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&ColetarIndices{},
	&GerarRelatorios{},
	&VerificarWebhooks{},
	&SincronizarCNJ{},
	&BackupDB{},
	&LimparRegistros{},
}
