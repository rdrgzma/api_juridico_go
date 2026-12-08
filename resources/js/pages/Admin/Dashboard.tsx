import { Head, Link, usePage } from '@inertiajs/react';
import AdminLayout from '../../layouts/AdminLayout';
import { formatBRL } from '../../lib/csrf';

interface Stats {
    clientes_ativos: number;
    total_clientes: number;
    mrr_centavos: number;
    consultas_mes: number;
    chaves_ativas: number;
    leads_novos: number;
    total_leads: number;
}

interface TopCliente {
    id: number;
    nome: string;
    empresa: string;
    plano: string;
    limite_mensal: number;
    usado_mes: number;
}

interface DiaConsumo {
    dia: string;
    label: string;
    cobradas: number;
    total: number;
}

interface Evento {
    id: number;
    momento: string;
    user_email: string;
    acao: string;
    alvo: string;
    detalhe: string;
}

interface FilaCNJMetricas {
    origem?: string;
    ultima_execucao_em?: string;
    duracao_ms: number;
    itens_processados: number;
    itens_concluidos: number;
    itens_reagendados: number;
    itens_com_erro: number;
    pendentes_restantes: number;
    idade_mais_antigo_seg: number;
    ultimo_erro?: string;
}

interface Props {
    stats: Stats;
    topClientes: TopCliente[];
    consumo14Dias: DiaConsumo[];
    eventosRecentes: Evento[];
    filaCNJMetricas?: FilaCNJMetricas;
}

function formatarIdadeSeg(seg: number): string {
    if (!seg || seg <= 0) return '—';
    if (seg < 60) return `${seg}s`;
    const min = Math.floor(seg / 60);
    if (min < 60) return `${min}m`;
    const h = Math.floor(min / 60);
    return `${h}h ${min % 60}m`;
}

export default function Dashboard({
    stats,
    topClientes,
    consumo14Dias,
    eventosRecentes,
    filaCNJMetricas,
}: Props) {
    const page = usePage<{
        appBuild?: {
            versao?: string;
            commit?: string;
            built_at?: string;
            go_version?: string;
        };
    }>();
    const appBuild = page.props.appBuild;
    const maxDia = Math.max(1, ...consumo14Dias.map((d) => d.total));

    return (
        <>
            <Head title="Dashboard — Painel Admin" />

            <AdminLayout
                title="Visão Executiva"
                subtitle="Receita recorrente (MRR), consumo global da API e funil de leads."
            >
                {appBuild?.versao && (
                    <div className="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-slate-200 bg-white px-4 py-2.5 text-xs shadow-xs">
                        <div className="flex flex-wrap items-center gap-2 text-slate-600">
                            <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-2.5 py-0.5 font-mono text-[11px] font-semibold text-emerald-700 ring-1 ring-emerald-200">
                                <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                                Versão v{appBuild.versao}
                            </span>
                            {appBuild.commit && (
                                <span className="font-mono text-[11px] text-slate-500">
                                    Commit <strong className="text-slate-700">{appBuild.commit}</strong>
                                </span>
                            )}
                            {appBuild.go_version && (
                                <span className="hidden font-mono text-[11px] text-slate-400 sm:inline">
                                    · {appBuild.go_version}
                                </span>
                            )}
                            {appBuild.built_at && (
                                <span className="hidden font-mono text-[11px] text-slate-400 md:inline">
                                    · Build {appBuild.built_at}
                                </span>
                            )}
                        </div>
                        <a
                            href="/saude"
                            target="_blank"
                            rel="noreferrer"
                            className="font-mono text-[11px] font-semibold text-indigo-600 hover:underline"
                        >
                            GET /saude ↗
                        </a>
                    </div>
                )}
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">MRR Ativo</p>
                        <p className="mt-2 text-2xl font-bold text-emerald-700">
                            {formatBRL(stats.mrr_centavos / 100)}
                        </p>
                        <p className="mt-1 text-[11px] text-slate-500">Assinaturas mensais ativas</p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">Clientes Ativos</p>
                        <p className="mt-2 text-2xl font-bold text-slate-900">
                            {stats.clientes_ativos}{' '}
                            <span className="text-sm font-normal text-slate-400">/ {stats.total_clientes}</span>
                        </p>
                        <Link href="/admin/clientes" className="mt-1 inline-block text-[11px] text-indigo-600 hover:underline">
                            Gerenciar clientes →
                        </Link>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">Consultas Cobradas (Mês)</p>
                        <p className="mt-2 text-2xl font-bold text-slate-900">
                            {stats.consultas_mes.toLocaleString('pt-BR')}
                        </p>
                        <Link href="/admin/usos" className="mt-1 inline-block text-[11px] text-indigo-600 hover:underline">
                            Ver extrato global →
                        </Link>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">Chaves API Ativas</p>
                        <p className="mt-2 text-2xl font-bold text-slate-900">{stats.chaves_ativas}</p>
                        <Link href="/admin/chaves" className="mt-1 inline-block text-[11px] text-indigo-600 hover:underline">
                            Gerenciar chaves →
                        </Link>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">Leads CRM (Novos)</p>
                        <p className="mt-2 text-2xl font-bold text-indigo-700">
                            {stats.leads_novos}{' '}
                            <span className="text-sm font-normal text-slate-400">/ {stats.total_leads}</span>
                        </p>
                        <Link href="/admin/leads" className="mt-1 inline-block text-[11px] text-indigo-600 hover:underline">
                            Abrir funil CRM →
                        </Link>
                    </div>
                </div>

                <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-12">
                    {/* Gráfico 14 dias */}
                    <section className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-7">
                        <h2 className="text-sm font-semibold text-slate-900">
                            Volume Global da API (Últimos 14 Dias)
                        </h2>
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
                                            className="relative flex w-full max-w-[26px] items-end justify-center overflow-hidden rounded-t-md bg-slate-100"
                                            style={{ height: `${hTotal}px` }}
                                        >
                                            <div className="w-full bg-indigo-200" style={{ height: '100%' }} />
                                            {hCob > 0 && (
                                                <div
                                                    className="absolute bottom-0 w-full bg-indigo-600"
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

                    {/* Top 5 Clientes */}
                    <section className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-5">
                        <h2 className="text-sm font-semibold text-slate-900">Top Clientes por Consumo no Mês</h2>
                        <div className="mt-4 space-y-3">
                            {topClientes.length === 0 ? (
                                <p className="text-xs text-slate-500">Nenhum cliente cadastrado.</p>
                            ) : (
                                topClientes.map((cli) => {
                                    const pct =
                                        cli.limite_mensal > 0
                                            ? Math.min(100, Math.round((cli.usado_mes / cli.limite_mensal) * 100))
                                            : 0;
                                    return (
                                        <div key={cli.id} className="text-xs">
                                            <div className="flex items-center justify-between">
                                                <span className="font-medium text-slate-900">{cli.nome}</span>
                                                <span className="text-slate-600">
                                                    {cli.usado_mes.toLocaleString('pt-BR')} /{' '}
                                                    {cli.limite_mensal.toLocaleString('pt-BR')}
                                                </span>
                                            </div>
                                            <div className="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
                                                <div
                                                    className="h-full rounded-full bg-indigo-600"
                                                    style={{ width: `${pct}%` }}
                                                />
                                            </div>
                                        </div>
                                    );
                                })
                            )}
                        </div>
                    </section>
                </div>

                {/* Saúde da Fila de Sincronização CNJ (dados agregados sem PII) */}
                {filaCNJMetricas && (
                    <section className="mt-6 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
                            <div>
                                <h2 className="text-sm font-semibold text-slate-900">
                                    Fila de Sincronização CNJ / DataJud
                                </h2>
                                <p className="text-xs text-slate-500">
                                    Contadores agregados da última execução e pendências atuais (sem dados de partes ou credenciais).
                                </p>
                            </div>
                            <span className="text-xs text-slate-500">
                                Última execução:{' '}
                                <strong className="text-slate-800">
                                    {filaCNJMetricas.ultima_execucao_em
                                        ? `${new Date(filaCNJMetricas.ultima_execucao_em).toLocaleString('pt-BR')} (${filaCNJMetricas.duracao_ms} ms)`
                                        : 'Ainda não executada'}
                                </strong>
                            </span>
                        </div>
                        <div className="mt-4 grid grid-cols-2 gap-3 text-xs sm:grid-cols-6">
                            <div className="rounded-xl bg-slate-50 p-3">
                                <p className="text-slate-500">Processados</p>
                                <p className="mt-1 text-lg font-bold text-slate-900">
                                    {filaCNJMetricas.itens_processados}
                                </p>
                            </div>
                            <div className="rounded-xl bg-emerald-50 p-3">
                                <p className="text-emerald-700">Concluídos</p>
                                <p className="mt-1 text-lg font-bold text-emerald-900">
                                    {filaCNJMetricas.itens_concluidos}
                                </p>
                            </div>
                            <div className="rounded-xl bg-amber-50 p-3">
                                <p className="text-amber-800">Reagendados</p>
                                <p className="mt-1 text-lg font-bold text-amber-950">
                                    {filaCNJMetricas.itens_reagendados}
                                </p>
                            </div>
                            <div className="rounded-xl bg-rose-50 p-3">
                                <p className="text-rose-700">Com Erro</p>
                                <p className="mt-1 text-lg font-bold text-rose-900">
                                    {filaCNJMetricas.itens_com_erro}
                                </p>
                            </div>
                            <div className="rounded-xl bg-indigo-50 p-3">
                                <p className="text-indigo-700">Pendentes</p>
                                <p className="mt-1 text-lg font-bold text-indigo-950">
                                    {filaCNJMetricas.pendentes_restantes}
                                </p>
                            </div>
                            <div className="rounded-xl bg-slate-50 p-3">
                                <p className="text-slate-500">Mais antigo</p>
                                <p className="mt-1 text-lg font-bold text-slate-900">
                                    {formatarIdadeSeg(filaCNJMetricas.idade_mais_antigo_seg)}
                                </p>
                            </div>
                        </div>
                        {filaCNJMetricas.ultimo_erro && (
                            <p className="mt-3 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-[11px] text-rose-900">
                                Último motivo registrado: {filaCNJMetricas.ultimo_erro}
                            </p>
                        )}
                    </section>
                )}

                {/* Auditoria recente */}
                <section className="mt-6 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4">
                        <h2 className="text-sm font-semibold text-slate-900">Auditoria Recente</h2>
                        <Link href="/admin/eventos" className="text-xs font-medium text-indigo-600 hover:underline">
                            Ver todos →
                        </Link>
                    </div>
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-2.5 font-semibold">Momento</th>
                                    <th className="px-4 py-2.5 font-semibold">Usuário</th>
                                    <th className="px-4 py-2.5 font-semibold">Ação</th>
                                    <th className="px-4 py-2.5 font-semibold">Detalhe</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {eventosRecentes.map((ev) => (
                                    <tr key={ev.id}>
                                        <td className="px-4 py-2 whitespace-nowrap text-slate-500">
                                            {new Date(ev.momento).toLocaleString('pt-BR')}
                                        </td>
                                        <td className="px-4 py-2 text-slate-700">{ev.user_email || 'sistema'}</td>
                                        <td className="px-4 py-2 font-mono text-[11px] font-semibold text-indigo-700">
                                            {ev.acao}
                                        </td>
                                        <td className="px-4 py-2 text-slate-600">{ev.detalhe}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </section>
            </AdminLayout>
        </>
    );
}
