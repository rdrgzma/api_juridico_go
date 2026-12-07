import { Head, Link, usePage } from '@inertiajs/react';
import PortalLayout from '../../layouts/PortalLayout';

interface Cliente {
    id: number;
    nome: string;
    email: string;
    empresa: string;
    plano: string;
    perfil?: 'api' | 'web' | 'ambos';
    limite_mensal: number;
    limite_por_minuto: number;
    ativo: boolean;
}

interface Stats {
    usado_mes: number;
    limite_mensal: number;
    restante: number;
    chaves_ativas: number;
    total_calculos: number;
    webhooks_ativos?: number;
    reinicia_em: string;
}

interface DiaConsumo {
    dia: string;
    label: string;
    cobradas: number;
    total: number;
}

interface Props {
    cliente: Cliente;
    stats: Stats;
    consumo14Dias: DiaConsumo[];
}

export default function Dashboard({ cliente, stats, consumo14Dias }: Props) {
    const page = usePage<{
        portalCliente?: {
            perfil?: 'api' | 'web' | 'ambos';
            permite_web?: boolean;
            permite_api?: boolean;
            permite_calculadora?: boolean;
        } | null;
    }>();
    const perfil = page.props.portalCliente?.perfil || cliente.perfil || 'api';
    const permiteWeb = page.props.portalCliente?.permite_web ?? (perfil === 'web' || perfil === 'ambos');
    const permiteAPI = page.props.portalCliente?.permite_api ?? (perfil === 'api' || perfil === 'ambos');
    const permiteCalculadora = page.props.portalCliente?.permite_calculadora ?? permiteWeb;
    const perfilLabel =
        perfil === 'web' ? 'Cliente Web' : perfil === 'ambos' ? 'Web + API' : 'Somente API';

    const pctUso =
        stats.limite_mensal > 0
            ? Math.min(100, Math.round((stats.usado_mes / stats.limite_mensal) * 100))
            : 0;
    const maxDia = Math.max(1, ...consumo14Dias.map((d) => d.total));

    return (
        <>
            <Head title="Meu Plano & Cota — Portal do Cliente" />

            <PortalLayout
                title={`Olá, ${cliente.nome}`}
                subtitle={`${cliente.empresa || cliente.email} · Plano ${cliente.plano.toUpperCase()} · Perfil ${perfilLabel}`}
            >
                {permiteWeb && (
                    <section className="mb-6 rounded-2xl border border-indigo-200 bg-gradient-to-r from-indigo-600 to-slate-900 p-6 text-white shadow-sm">
                        <div className="flex flex-wrap items-center justify-between gap-4">
                            <div>
                                <span className="inline-flex rounded-full bg-white/15 px-2.5 py-0.5 text-[11px] font-semibold">
                                    Área Web Habilitada
                                </span>
                                <h2 className="mt-2 text-lg font-bold">
                                    Todos os recursos da API integrados no seu painel
                                </h2>
                                <p className="mt-1 text-xs text-indigo-100">
                                    Consulte processos CNJ, OAB e publicações DJEN, calcule prazos fatais, revise financiamentos bancários, acompanhe índices econômicos e gerencie webhooks sem escrever código.
                                </p>
                            </div>
                            <Link
                                href="/portal/web"
                                className="rounded-xl bg-white px-4 py-2.5 text-xs font-semibold text-indigo-900 shadow-xs transition hover:bg-indigo-50"
                            >
                                Abrir Área Web →
                            </Link>
                        </div>
                    </section>
                )}

                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">Cota Utilizada no Mês</p>
                        <p className="mt-2 text-2xl font-bold text-slate-900">
                            {stats.usado_mes.toLocaleString('pt-BR')}{' '}
                            <span className="text-sm font-normal text-slate-400">
                                / {stats.limite_mensal.toLocaleString('pt-BR')}
                            </span>
                        </p>
                        <div className="mt-3 h-2 w-full overflow-hidden rounded-full bg-slate-100">
                            <div
                                className={`h-full rounded-full transition-all ${
                                    pctUso >= 90 ? 'bg-rose-500' : pctUso >= 70 ? 'bg-amber-500' : 'bg-emerald-500'
                                }`}
                                style={{ width: `${pctUso}%` }}
                            />
                        </div>
                        <p className="mt-2 text-[11px] text-slate-500">
                            Renova em {stats.reinicia_em} · {stats.restante.toLocaleString('pt-BR')} restantes
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">Plano & Perfil</p>
                        <p className="mt-2 text-2xl font-bold tracking-tight text-slate-900 uppercase">
                            {cliente.plano}
                        </p>
                        <p className="mt-3 text-xs text-slate-600">
                            Perfil <strong>{perfilLabel}</strong> · até{' '}
                            <strong>{cliente.limite_por_minuto} req/min</strong>
                        </p>
                    </div>

                    {permiteAPI ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <p className="text-xs font-medium text-slate-500">Chaves de API Ativas</p>
                            <p className="mt-2 text-2xl font-bold text-slate-900">{stats.chaves_ativas}</p>
                            <Link
                                href="/portal/chaves"
                                className="mt-3 inline-block text-xs font-medium text-indigo-600 hover:underline"
                            >
                                Gerenciar chaves →
                            </Link>
                        </div>
                    ) : (
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <p className="text-xs font-medium text-slate-500">Webhooks & Monitoramento</p>
                            <p className="mt-2 text-2xl font-bold text-slate-900">
                                {stats.webhooks_ativos ?? 0}
                            </p>
                            <Link
                                href="/portal/web/webhooks"
                                className="mt-3 inline-block text-xs font-medium text-indigo-600 hover:underline"
                            >
                                Gerenciar alertas push →
                            </Link>
                        </div>
                    )}

                    {permiteCalculadora ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <p className="text-xs font-medium text-slate-500">Laudos Salvos</p>
                            <p className="mt-2 text-2xl font-bold text-slate-900">{stats.total_calculos}</p>
                            <Link
                                href="/portal/calculos"
                                className="mt-3 inline-block text-xs font-medium text-indigo-600 hover:underline"
                            >
                                Ver histórico de cálculos →
                            </Link>
                        </div>
                    ) : permiteAPI ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <p className="text-xs font-medium text-slate-500">Documentação &amp; Logs</p>
                            <p className="mt-2 text-lg font-bold text-slate-900">API REST v1</p>
                            <Link
                                href="/portal/documentacao"
                                className="mt-3 inline-block text-xs font-medium text-indigo-600 hover:underline"
                            >
                                Abrir documentação API →
                            </Link>
                        </div>
                    ) : (
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <p className="text-xs font-medium text-slate-500">Painel Operacional</p>
                            <p className="mt-2 text-lg font-bold text-slate-900">Área Web</p>
                            <Link
                                href="/portal/web"
                                className="mt-3 inline-block text-xs font-medium text-indigo-600 hover:underline"
                            >
                                Acessar consultas Web →
                            </Link>
                        </div>
                    )}
                </div>

                {/* Gráfico 14 dias */}
                <section className="mt-6 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                    <div className="flex items-center justify-between">
                        <div>
                            <h2 className="text-sm font-semibold text-slate-900">
                                Consumo nos Últimos 14 Dias
                            </h2>
                            <p className="text-xs text-slate-500">
                                Total de requisições diárias (azul) vs. consultas cobráveis (esmeralda)
                            </p>
                        </div>
                        <Link
                            href="/portal/usos"
                            className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            Ver extrato completo
                        </Link>
                    </div>

                    <div className="mt-6 grid grid-cols-14 items-end gap-2" style={{ height: '160px' }}>
                        {consumo14Dias.map((item) => {
                            const hTotal = Math.max(4, Math.round((item.total / maxDia) * 120));
                            const hCob =
                                item.cobradas > 0
                                    ? Math.max(4, Math.round((item.cobradas / maxDia) * 120))
                                    : 0;
                            return (
                                <div key={item.dia} className="flex flex-col items-center gap-1.5">
                                    <div
                                        title={`${item.label}: ${item.total} req (${item.cobradas} cobradas)`}
                                        className="relative flex w-full max-w-[28px] items-end justify-center overflow-hidden rounded-t-md bg-slate-100"
                                        style={{ height: `${hTotal}px` }}
                                    >
                                        <div className="w-full bg-indigo-200" style={{ height: '100%' }} />
                                        {hCob > 0 && (
                                            <div
                                                className="absolute bottom-0 w-full bg-emerald-500"
                                                style={{ height: `${hCob}px` }}
                                            />
                                        )}
                                    </div>
                                    <span className="text-[10px] text-slate-500">{item.label}</span>
                                </div>
                            );
                        })}
                    </div>
                </section>
            </PortalLayout>
        </>
    );
}
