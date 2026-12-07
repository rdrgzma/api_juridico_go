package services

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/juridico/apikey"
	jcache "app/juridico/cache"
	"app/juridico/calculator"
	"app/juridico/calculator/collectors"
	"app/juridico/fontes/comunica"
	"app/juridico/fontes/datajud"
	"app/juridico/fontes/mni"
	"app/juridico/network"
	"app/juridico/orquestrador"
	"app/juridico/webhooks"
	"app/support/buildinfo"
)

const defaultDataJudAPIKey = "cDZHYzlZa0JadVREZDJCendQbXY6SkJlTzNjLV9TRENyQk1RdnFKZGRQdw=="

type Services struct {
	Versao       string
	APIKeys      *apikey.Service
	Orquestrador *orquestrador.Orquestrador
	DataJud      *datajud.ClienteDataJud
	Comunica     *comunica.ClienteComunica
	MNI          *mni.ClienteMNI
	ProxyPool    *network.ProxyPool
	HTTPComunica *network.ClienteHTTP
	Cache        *jcache.CacheTTL
	CalcEngine   *calculator.EngineCalculo
	Coletor      *collectors.WorkerColetor
	Webhooks     *webhooks.Service
}

func New(env *config.Env, app *laravel.App) Services {
	versao := env.String("API_VERSAO", buildinfo.Current().Versao)
	dataJudKey := env.String("DATAJUD_API_KEY", defaultDataJudAPIKey)
	dataJudTimeout := time.Duration(env.Int("DATAJUD_TIMEOUT", 90)) * time.Second
	dataJudTentativas := env.Int("DATAJUD_TENTATIVAS", 3)
	comunicaTimeout := time.Duration(env.Int("COMUNICA_TIMEOUT", 12)) * time.Second
	comunicaPagina := env.Int("COMUNICA_TAMANHO_PAGINA", 100)
	comunicaTentativas := env.Int("COMUNICA_TENTATIVAS", 3)
	userAgentExtra := env.String("CONSULTA_USER_AGENT_EXTRA", "")

	proxies := parseList(env.String("CONSULTA_PROXIES", ""))
	gwLogin := network.MontarLoginDataImpulse(
		env.String("CONSULTA_GATEWAY_LOGIN", ""),
		env.String("CONSULTA_GATEWAY_PAIS", ""),
		env.String("CONSULTA_GATEWAY_PARAMS", ""),
	)
	proxyPool := network.NovoProxyPool(
		proxies,
		env.String("CONSULTA_GATEWAY_HOST", ""),
		gwLogin,
		env.String("CONSULTA_GATEWAY_SENHA", ""),
		env.Int("CONSULTA_GATEWAY_PORTA_INICIAL", 10000),
		env.Int("CONSULTA_GATEWAY_PORTAS", 0),
		env.Int("CONSULTA_PROXY_PARALELO", 2),
		env.Int("CONSULTA_PROXY_MAX_TENTATIVAS", 12),
	)

	httpDJ := network.NovoClienteHTTP(dataJudTimeout, userAgentExtra)
	httpCom := network.NovoClienteHTTP(comunicaTimeout, userAgentExtra)

	djClient := datajud.NovoClienteDataJud(httpDJ, dataJudKey, dataJudTimeout, dataJudTentativas)
	comClient := comunica.NovoClienteComunica(httpCom, proxyPool, comunicaTimeout, comunicaPagina, comunicaTentativas)
	mniClient := mni.NovoClienteMNI(time.Duration(env.Int("MNI_TIMEOUT", 18)) * time.Second)
	cacheTTL := jcache.NovoCacheTTL()
	orq := orquestrador.NovoOrquestrador(djClient, comClient, cacheTTL)
	orq.SetPersistencia(orquestrador.NovaSQLitePersistencia())

	apiKeys := apikey.NewService(
		env.String("API_CHAVES", ""),
		int64(env.Int("API_LIMITE_POR_MINUTO", 60)),
	)

	repoIndices := calculator.NovoRepositorioIndices()
	calcEngine := calculator.NovoEngineCalculo(repoIndices)
	coletor := collectors.NovoWorker(repoIndices, 24*time.Hour)
	webhooksSvc := webhooks.NewService()

	return Services{
		Versao:       versao,
		APIKeys:      apiKeys,
		Orquestrador: orq,
		DataJud:      djClient,
		Comunica:     comClient,
		MNI:          mniClient,
		ProxyPool:    proxyPool,
		HTTPComunica: httpCom,
		Cache:        cacheTTL,
		CalcEngine:   calcEngine,
		Coletor:      coletor,
		Webhooks:     webhooksSvc,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func parseList(texto string) []string {
	var res []string
	for _, item := range strings.Split(strings.ReplaceAll(texto, ";", ","), ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			res = append(res, item)
		}
	}
	return res
}
