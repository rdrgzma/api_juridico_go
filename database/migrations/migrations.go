package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_000001_create_clientes_table", Run: createClientesTable},
	{Name: "2026_12_05_000002_add_role_and_cliente_to_users_table", Run: addRoleAndClienteToUsersTable},
	{Name: "2026_12_05_000003_create_chaves_table", Run: createChavesTable},
	{Name: "2026_12_05_000004_create_usos_table", Run: createUsosTable},
	{Name: "2026_12_05_000005_create_eventos_table", Run: createEventosTable},
	{Name: "2026_12_05_000006_create_calculos_salvos_table", Run: createCalculosSalvosTable},
	{Name: "2026_12_05_000007_create_webhooks_table", Run: createWebhooksTable},
	{Name: "2026_12_05_000008_add_perfil_to_clientes_table", Run: addPerfilToClientesTable},
	{Name: "2026_12_06_000009_create_planos_table", Run: createPlanosTable},
	{Name: "2026_12_06_000010_add_crm_fields_and_tokens_table", Run: addCRMFieldsAndTokensTable},
	{Name: "2026_12_06_000011_create_crm_etapas_table", Run: createCRMEtapasTable},
	{Name: "2026_12_06_000012_add_relatorios_config_and_table", Run: addRelatoriosConfigAndTable},
	{Name: "2026_12_06_000013_create_configuracoes_proxy_table", Run: createConfiguracoesProxyTable},
	{Name: "2026_12_06_000014_create_fase1_tables", Run: createFase1Tables},
	{Name: "2026_12_06_000015_create_fase2_tables", Run: createFase2Tables},
	{Name: "2026_12_06_000016_add_equipe_whitelabel_flags", Run: addEquipeWhitelabelFlags},
	{Name: "2026_12_06_000017_add_user_profile_fields", Run: addUserProfileFields},
	{Name: "2026_12_06_000018_create_agenda_tables", Run: createAgendaTables},
	{Name: "2026_12_06_000019_create_financeiro_e_gateways", Run: createFinanceiroEGateways},
	{Name: "2026_12_06_000020_create_cadastros_juridicos", Run: createCadastrosJuridicos},
	{Name: "2026_12_06_000021_enhance_clientes_pf_pj_and_processo_polos", Run: enhanceClientesPFPJAndProcessoPolos},
	{Name: "2026_12_06_000022_create_ged_documentos", Run: createGedDocumentos},
	{Name: "2026_12_06_000023_create_config_sistema_and_faturamento_cliente", Run: createConfigSistemaAndFaturamentoCliente},
	{Name: "2026_12_06_000024_add_calculadora_flag", Run: addCalculadoraFlag},
	{Name: "2026_12_06_000025_add_processo_to_calculos_salvos", Run: addProcessoToCalculosSalvos},
}
