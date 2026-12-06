import { Head, Link } from '@inertiajs/react';
import WebAreaNav from '../../../components/WebAreaNav';
import PortalLayout from '../../../layouts/PortalLayout';

interface Cota {
    usado_mes: number;
    limite_mensal: number;
    restante: number;
    reinicia_em: string;
}

interface Resumo {
    webhooks_ativos: number;
    total_calculos: number;
    total_indices: number;
    ultima_coleta: string;
}

interface UsoItem {
    id: number;
    momento: string;
    metodo: string;
    rota: string;
    caminho: string;
    status: number | null;
    ms: number | null;
    cobrado: boolean;
}

interface Props {
    cliente: {
        nome: string;
        empresa: string;
        plano: string;
        perfil: string;
    };
    cota: Cota;
    resumo: Resumo;
    ultimosUsos: UsoItem[];
}

const MODULOS = [
    {
        href: '/portal/web/processos',
        titulo: 'Processos & Validador CNJ',
        badge: 'DataJud + DJEN',
        custo: 'Validação gratuita · Detalhado -1 cota',
        descricao:
            'Valide números CNJ (dígito verificador, tribunal e comarca), verifique existência rápida ou consulte capa, polos, advogados, movimentações e publicações.',
        cor: 'border-indigo-200 hover:border-indigo-400',
    },
    {
        href: '/portal/web/oab',
        titulo: 'Consulta por OAB & Publicações DJEN',
        badge: 'Monitoramento Diário',
        custo: 'Consulta cobrável (-1 cota)',
        descricao:
            'Busque processos vinculados a qualquer OAB/UF nos últimos 365 dias ou leia intimações e publicações completas do Diário da Justiça Eletrônico Nacional.',
        cor: 'border-sky-200 hover:border-sky-400',
    },
    {
        href: '/portal/web/prazos',
        titulo: 'Prazos Processuais Fatais & Feriados',
        badge: 'CPC/2015 · CLT',
        custo: 'Uso gratuito na Área Web',
        descricao:
            'Calcule vencimentos fatais com dias úteis ou corridos, Art. 220 (recesso forense), prazo em dobro, feriados locais e memória dia a dia auditável.',
        cor: 'border-emerald-200 hover:border-emerald-400',
    },
    {
        href: '/portal/web/financeiro',
        titulo: 'Financiamento Bancário & Índices',
        badge: 'Price · SAC · Gauss',
        custo: 'Uso gratuito na Área Web',
        descricao:
            'Revise contratos bancários com apuração de indébito (simples ou em dobro — Art. 42 CDC), consulte séries históricas (SELIC, IPCA, INPC, IGPM, TR, TJSP) e atualize coletores.',
        cor: 'border-amber-200 hover:border-amber-400',
    },
    {
        href: '/portal/web/webhooks',
        titulo: 'Webhooks Push & Alertas',
        badge: 'HMAC-SHA256',
        custo: 'Uso gratuito na Área Web',
        descricao:
            'Cadastre monitoramentos de processos CNJ ou OAB para receber notificações automáticas no seu sistema e dispare eventos de teste com assinatura criptográfica.',
        cor: 'border-purple-200 hover:border-purple-400',
    },
    {
        href: '/calculadora',
        titulo: 'Calculadora Judicial & Laudo A4',
        badge: 'Importação CSV/XLSX',
        custo: 'Uso gratuito · Salva em Meus Cálculos',
        descricao:
            'Liquide parcelas com correção monetária, juros de mora, multa/honorários Art. 523 CPC, importe/exporte planilhas e emita laudos A4 com QR Code.',
        cor: 'border-slate-200 hover:border-slate-400',
    },
];

export default function Index({ cliente, cota, resumo, ultimosUsos }: Props) {
    const pct =
        cota.limite_mensal > 0
            ? Math.min(100, Math.round((cota.usado_mes / cota.limite_mensal) * 100))
            : 0;

    return (
        <>
            <Head title="Área Web — Portal do Cliente" />

            <PortalLayout
                title="Área Web Jurídica"
                subtitle={`Todos os recursos da API integrados no painel · ${cliente.empresa || cliente.nome}`}
            >
                <WebAreaNav />

                {/* Barra de cota e indicadores rápidos */}
                <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <p className="text-[11px] font-medium text-slate-500">Cota Mensal Disponível</p>
                        <p className="mt-1 text-xl font-bold text-slate-900">
                            {cota.restante.toLocaleString('pt-BR')}{' '}
                            <span className="text-xs font-normal text-slate-400">
                                / {cota.limite_mensal.toLocaleString('pt-BR')}
                            </span>
                        </p>
                        <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
                            <div
                                className={`h-full rounded-full ${
                                    pct >= 90 ? 'bg-rose-500' : pct >= 70 ? 'bg-amber-500' : 'bg-indigo-600'
                                }`}
                                style={{ width: `${pct}%` }}
                            />
                        </div>
                        <p className="mt-1.5 text-[11px] text-slate-500">
                            {cota.usado_mes} usadas · renova em {cota.reinicia_em}
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <p className="text-[11px] font-medium text-slate-500">Índices Econômicos</p>
                        <p className="mt-1 text-xl font-bold text-slate-900">{resumo.total_indices}</p>
                        <p className="mt-1.5 text-[11px] text-slate-500">
                            {resumo.ultima_coleta
                                ? `Atualizado em ${new Date(resumo.ultima_coleta).toLocaleDateString('pt-BR')}`
                                : 'Base oficial pré-carregada'}
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <p className="text-[11px] font-medium text-slate-500">Webhooks Ativos</p>
                        <p className="mt-1 text-xl font-bold text-slate-900">{resumo.webhooks_ativos}</p>
                        <Link
                            href="/portal/web/webhooks"
                            className="mt-1.5 inline-block text-[11px] font-medium text-indigo-600 hover:underline"
                        >
                            Configurar monitoramentos →
                        </Link>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <p className="text-[11px] font-medium text-slate-500">Laudos Certificados</p>
                        <p className="mt-1 text-xl font-bold text-slate-900">{resumo.total_calculos}</p>
                        <Link
                            href="/portal/calculos"
                            className="mt-1.5 inline-block text-[11px] font-medium text-indigo-600 hover:underline"
                        >
                            Abrir Meus Cálculos →
                        </Link>
                    </div>
                </div>

                {/* Grade de módulos */}
                <section className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
                    {MODULOS.map((m) => (
                        <Link
                            key={m.href}
                            href={m.href}
                            className={`group flex flex-col justify-between rounded-2xl border bg-white p-5 shadow-xs transition ${m.cor}`}
                        >
                            <div>
                                <div className="flex items-center justify-between gap-2">
                                    <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-[10px] font-semibold text-slate-700">
                                        {m.badge}
                                    </span>
                                    <span className="text-xs text-slate-400 transition group-hover:translate-x-0.5 group-hover:text-indigo-600">
                                        →
                                    </span>
                                </div>
                                <h2 className="mt-3 text-base font-semibold text-slate-900 group-hover:text-indigo-700">
                                    {m.titulo}
                                </h2>
                                <p className="mt-1.5 text-xs leading-relaxed text-slate-600">
                                    {m.descricao}
                                </p>
                            </div>
                            <p className="mt-4 border-t border-slate-100 pt-3 text-[11px] font-medium text-slate-500">
                                {m.custo}
                            </p>
                        </Link>
                    ))}
                </section>

                {/* Atividade recente */}
                <section className="mt-8 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                    <div className="flex items-center justify-between">
                        <h3 className="text-sm font-semibold text-slate-900">Atividade Recente</h3>
                        <Link
                            href="/portal/usos"
                            className="text-xs font-medium text-indigo-600 hover:underline"
                        >
                            Ver histórico completo →
                        </Link>
                    </div>

                    {ultimosUsos.length === 0 ? (
                        <p className="mt-4 text-xs text-slate-500">
                            Nenhuma consulta registrada ainda. Escolha um dos módulos acima para começar.
                        </p>
                    ) : (
                        <div className="mt-3 overflow-x-auto">
                            <table className="min-w-full divide-y divide-slate-100 text-left text-xs">
                                <thead className="text-[11px] text-slate-500">
                                    <tr>
                                        <th className="py-2 pr-4 font-medium">Data</th>
                                        <th className="py-2 pr-4 font-medium">Recurso</th>
                                        <th className="py-2 pr-4 font-medium">Status</th>
                                        <th className="py-2 pr-4 font-medium">Tempo</th>
                                        <th className="py-2 font-medium">Cota</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {ultimosUsos.map((u) => (
                                        <tr key={u.id}>
                                            <td className="py-2 pr-4 whitespace-nowrap text-slate-500">
                                                {new Date(u.momento).toLocaleString('pt-BR')}
                                            </td>
                                            <td className="py-2 pr-4 font-mono text-[11px] text-slate-800">
                                                {u.rota || u.caminho}
                                            </td>
                                            <td className="py-2 pr-4">{u.status ?? '—'}</td>
                                            <td className="py-2 pr-4 text-slate-500">
                                                {u.ms !== null ? `${u.ms} ms` : '—'}
                                            </td>
                                            <td className="py-2">
                                                {u.cobrado ? (
                                                    <span className="font-semibold text-emerald-700">-1 cota</span>
                                                ) : (
                                                    <span className="text-slate-400">Gratuita</span>
                                                )}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </section>
            </PortalLayout>
        </>
    );
}
