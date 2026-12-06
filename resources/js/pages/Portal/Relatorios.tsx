import { Head, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TabbedModal from '../../components/TabbedModal';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';
import { csrfHeaders, formatBRL } from '../../lib/csrf';

interface CotaRelatorios {
    habilitado: boolean;
    usados_mes: number;
    limite_mes: number;
    restante: number;
    periodicidade: 'diario' | 'semanal' | 'quinzenal' | 'mensal' | 'sob_demanda';
    horario: string;
    reinicia_em: string;
}

interface RelatorioRow {
    id: number;
    uuid: string;
    titulo: string;
    origem: string;
    periodicidade: string;
    total_processos: number;
    total_movimentacoes: number;
    total_publicacoes: number;
    gerado_em: string;
    gerado_em_formatado?: string;
}

interface CalculoRelatorioItem {
    uuid: string;
    indexador_codigo: string;
    data_inicio: string;
    data_atualizacao: string;
    valor_original: number;
    principal_corrigido: number;
    juros: number;
    total_geral: number;
    emitido_em: string;
}

interface SnapshotProcessoItem {
    numero: string;
    status: string;
    mensagem?: string;
    processo?: {
        tribunal: string;
        classe: string;
        assunto: string;
        orgao_julgador: string;
        movimentacoes?: { data_formatada: string; descricao: string }[];
        publicacoes?: { data_formatada: string; orgao: string; texto: string }[];
    };
    calculos?: CalculoRelatorioItem[];
}

interface RelatorioDetalhe {
    uuid: string;
    titulo: string;
    gerado_em: string;
    gerado_em_formatado?: string;
    escritorio_nome?: string;
    gerado_por_nome?: string;
    gerado_por_email?: string;
    total_processos: number;
    total_encontrados: number;
    total_movimentacoes: number;
    total_publicacoes: number;
    total_calculos?: number;
    itens: SnapshotProcessoItem[];
}

interface ProcessoCarteiraRelatorio {
    id: number;
    numero_cnj: string;
    titulo: string;
    tribunal: string;
    total_calculos: number;
}

interface Props {
    cliente: {
        nome: string;
        plano: string;
        relatorios_habilitados: boolean;
    };
    cota: CotaRelatorios;
    processosMonitorados: string[];
    relatorios: RelatorioRow[];
    processosCarteira?: ProcessoCarteiraRelatorio[];
    prefillCNJ?: string;
}

const PERIODICIDADE_LABEL: Record<string, string> = {
    diario: 'Diário',
    semanal: 'Semanal',
    quinzenal: 'Quinzenal',
    mensal: 'Mensal',
    sob_demanda: 'Sob demanda',
};

export default function Relatorios({
    cliente,
    cota,
    processosMonitorados,
    relatorios,
    processosCarteira = [],
    prefillCNJ = '',
}: Props) {
    const [detalhe, setDetalhe] = useState<RelatorioDetalhe | null>(null);
    const [abaDetalhe, setAbaDetalhe] = useState<'resumo' | 'processos'>('processos');
    const [loadingDetalhe, setLoadingDetalhe] = useState(false);
    const [search, setSearch] = useState('');
    const [origemFilter, setOrigemFilter] = useState('');

    const origemOptions = useMemo(() => {
        const uniq = Array.from(new Set(relatorios.map((r) => r.origem).filter(Boolean)));
        return uniq.map((o) => ({ value: o, label: o.toUpperCase() }));
    }, [relatorios]);

    const filteredRelatorios = useMemo(
        () =>
            relatorios.filter((r) => {
                if (origemFilter && r.origem !== origemFilter) return false;
                return matchesSearch(search, [r.titulo, r.uuid, r.origem, r.periodicidade]);
            }),
        [relatorios, search, origemFilter],
    );

    const gerarForm = useForm({
        titulo: '',
        numeros_texto: prefillCNJ ? prefillCNJ : processosMonitorados.join('\n'),
        oab_uf: '',
        oab_numero: '',
        modo: 'completo',
        incluir_publicacoes: true,
        incluir_calculos: true,
    });

    function adicionarProcessoDaCarteira(cnjNum: string) {
        if (!cnjNum) return;
        const lines = gerarForm.data.numeros_texto
            .split(/[\n\r,;]+/)
            .map((s) => s.trim())
            .filter(Boolean);
        if (!lines.includes(cnjNum)) {
            lines.push(cnjNum);
        }
        gerarForm.setData('numeros_texto', lines.join('\n'));
    }

    const configForm = useForm({
        periodicidade: cota.periodicidade || 'diario',
        horario: cota.horario || '08:00',
        processos_texto: processosMonitorados.join('\n'),
    });

    function handleGerar(e: FormEvent) {
        e.preventDefault();
        gerarForm.post('/portal/relatorios');
    }

    function handleSalvarConfig(e: FormEvent) {
        e.preventDefault();
        configForm.put('/portal/relatorios/configuracao');
    }

    async function handleVerDetalhes(uuid: string) {
        setLoadingDetalhe(true);
        try {
            const res = await fetch(`/portal/relatorios/${uuid}/json`, { headers: csrfHeaders() });
            if (res.ok) {
                const data = await res.json();
                setAbaDetalhe('processos');
                setDetalhe(data.relatorio ?? null);
            }
        } finally {
            setLoadingDetalhe(false);
        }
    }

    function handleExcluir(r: RelatorioRow) {
        if (!window.confirm(`Remover o relatório "${r.titulo}" do histórico?`)) return;
        router.delete(`/portal/relatorios/${r.uuid}`);
    }

    const pct =
        cota.limite_mes > 0 ? Math.min(100, Math.round((cota.usados_mes / cota.limite_mes) * 100)) : 0;

    return (
        <>
            <Head title="Relatórios de Processos — Portal do Cliente" />

            <PortalLayout
                title="Relatórios de Processos (PDF & JSON)"
                subtitle={`Gere relatórios consolidados sob demanda ou configure geração automática periódica · Plano ${cliente.plano.toUpperCase()}`}
            >
                {!cota.habilitado ? (
                    <div className="mb-6 rounded-2xl border border-amber-300 bg-amber-50 p-5 text-sm text-amber-950">
                        <p className="font-bold">Relatórios de Processos não incluídos no plano atual</p>
                        <p className="mt-1 text-xs">
                            Solicite ao administrador a ativação de relatórios no seu plano (Pro ou Enterprise) para liberar relatórios diários automáticos, exportação em PDF e geração via API JSON.
                        </p>
                    </div>
                ) : (
                    <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
                        <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                            <p className="text-[11px] font-medium text-slate-500">Cota Mensal de Relatórios</p>
                            <p className="mt-1 text-xl font-bold text-slate-900">
                                {cota.usados_mes}{' '}
                                <span className="text-xs font-normal text-slate-400">/ {cota.limite_mes}</span>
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
                                {cota.restante} restante(s) · renova em {cota.reinicia_em}
                            </p>
                        </div>

                        <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                            <p className="text-[11px] font-medium text-slate-500">Periodicidade Configurada</p>
                            <p className="mt-1 text-xl font-bold text-indigo-700">
                                {PERIODICIDADE_LABEL[cota.periodicidade] ?? cota.periodicidade}
                            </p>
                            <p className="mt-1.5 text-[11px] text-slate-500">
                                Horário preferencial: {cota.horario}
                            </p>
                        </div>

                        <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                            <p className="text-[11px] font-medium text-slate-500">Processos Monitorados</p>
                            <p className="mt-1 text-xl font-bold text-slate-900">
                                {processosMonitorados.length}
                            </p>
                            <p className="mt-1.5 text-[11px] text-slate-500">
                                Até 25 processos CNJ por relatório consolidado
                            </p>
                        </div>
                    </div>
                )}

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                    {/* Gerar relatório agora */}
                    <form
                        onSubmit={handleGerar}
                        className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-7"
                    >
                        <h2 className="text-sm font-semibold text-slate-900">Gerar Novo Relatório Agora</h2>
                        <p className="mt-0.5 text-xs text-slate-500">
                            Informe números CNJ (um por linha) ou uma OAB. Se deixar vazio, usaremos seus processos monitorados.
                        </p>

                        <div className="mt-4 space-y-3">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Título do Relatório (opcional)
                                </label>
                                <input
                                    type="text"
                                    value={gerarForm.data.titulo}
                                    onChange={(e) => gerarForm.setData('titulo', e.target.value)}
                                    placeholder="Ex: Relatório Diário — Carteira Cível"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>

                            {processosCarteira.length > 0 && (
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Adicionar da Carteira de Processos
                                    </label>
                                    <select
                                        value=""
                                        onChange={(e) => adicionarProcessoDaCarteira(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                    >
                                        <option value="">Selecionar processo da carteira para incluir...</option>
                                        {processosCarteira.map((p) => (
                                            <option key={p.id} value={p.numero_cnj}>
                                                {p.numero_cnj} {p.tribunal ? `(${p.tribunal})` : ''}{' '}
                                                {p.total_calculos > 0 ? `· ${p.total_calculos} cálculo(s)` : ''}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                            )}

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Processos CNJ (um por linha)
                                </label>
                                <textarea
                                    rows={4}
                                    value={gerarForm.data.numeros_texto}
                                    onChange={(e) => gerarForm.setData('numeros_texto', e.target.value)}
                                    placeholder={'0000832-35.2018.4.01.3202\n0000001-23.2024.8.26.0100'}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                />
                            </div>

                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        OAB UF (opcional)
                                    </label>
                                    <input
                                        type="text"
                                        maxLength={2}
                                        value={gerarForm.data.oab_uf}
                                        onChange={(e) => gerarForm.setData('oab_uf', e.target.value.toUpperCase())}
                                        placeholder="SP"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs uppercase"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Número OAB (opcional)
                                    </label>
                                    <input
                                        type="text"
                                        value={gerarForm.data.oab_numero}
                                        onChange={(e) => gerarForm.setData('oab_numero', e.target.value)}
                                        placeholder="123456"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Modo</label>
                                    <select
                                        value={gerarForm.data.modo}
                                        onChange={(e) => gerarForm.setData('modo', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                    >
                                        <option value="completo">Completo (DataJud + DJEN)</option>
                                        <option value="rapido">Rápido</option>
                                    </select>
                                </div>
                            </div>

                            <div className="flex flex-col gap-2">
                                <label className="flex items-center gap-2 text-xs text-slate-700">
                                    <input
                                        type="checkbox"
                                        checked={gerarForm.data.incluir_publicacoes}
                                        onChange={(e) =>
                                            gerarForm.setData('incluir_publicacoes', e.target.checked)
                                        }
                                        className="rounded border-slate-300"
                                    />
                                    Incluir publicações do DJEN no relatório
                                </label>
                                <label className="flex items-center gap-2 text-xs text-slate-700">
                                    <input
                                        type="checkbox"
                                        checked={gerarForm.data.incluir_calculos}
                                        onChange={(e) =>
                                            gerarForm.setData('incluir_calculos', e.target.checked)
                                        }
                                        className="rounded border-slate-300"
                                    />
                                    Incluir memórias de cálculo e laudos vinculados aos processos
                                </label>
                            </div>

                            <button
                                type="submit"
                                disabled={!cota.habilitado || gerarForm.processing}
                                className="rounded-xl bg-indigo-600 px-5 py-2.5 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                            >
                                {gerarForm.processing ? 'Gerando relatório...' : 'Gerar Relatório de Processos'}
                            </button>
                        </div>
                    </form>

                    {/* Configuração de Periodicidade e Monitoramento */}
                    <form
                        onSubmit={handleSalvarConfig}
                        className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-5"
                    >
                        <h2 className="text-sm font-semibold text-slate-900">
                            Periodicidade & Agendamento Automático
                        </h2>
                        <p className="mt-0.5 text-xs text-slate-500">
                            Escolha com que frequência seus processos monitorados terão relatório gerado automaticamente.
                        </p>

                        <div className="mt-4 space-y-3">
                            <div className="grid grid-cols-2 gap-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Periodicidade
                                    </label>
                                    <select
                                        value={configForm.data.periodicidade}
                                        onChange={(e) =>
                                            configForm.setData(
                                                'periodicidade',
                                                e.target.value as CotaRelatorios['periodicidade'],
                                            )
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                    >
                                        <option value="diario">Diário</option>
                                        <option value="semanal">Semanal (7 dias)</option>
                                        <option value="quinzenal">Quinzenal (15 dias)</option>
                                        <option value="mensal">Mensal (30 dias)</option>
                                        <option value="sob_demanda">Apenas sob demanda</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Horário</label>
                                    <input
                                        type="time"
                                        value={configForm.data.horario}
                                        onChange={(e) => configForm.setData('horario', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Carteira de Processos Monitorados (1 CNJ por linha)
                                </label>
                                <textarea
                                    rows={6}
                                    value={configForm.data.processos_texto}
                                    onChange={(e) => configForm.setData('processos_texto', e.target.value)}
                                    placeholder="Cole aqui os números CNJ da sua carteira para relatórios diários/periódicos..."
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                />
                            </div>

                            <button
                                type="submit"
                                disabled={configForm.processing}
                                className="w-full rounded-xl bg-slate-900 px-4 py-2.5 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                            >
                                {configForm.processing ? 'Salvando...' : 'Salvar Periodicidade & Carteira'}
                            </button>
                        </div>
                    </form>
                </div>

                {/* Histórico de Relatórios */}
                <section className="mt-6 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <div className="border-b border-slate-100 px-5 py-3.5">
                        <h3 className="text-sm font-semibold text-slate-900">
                            Histórico de Relatórios ({relatorios.length})
                        </h3>
                    </div>

                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar título, UUID ou origem..."
                        filters={[
                            {
                                key: 'origem',
                                label: 'Origem',
                                value: origemFilter,
                                onChange: setOrigemFilter,
                                options: origemOptions,
                            },
                        ]}
                        totalCount={relatorios.length}
                        filteredCount={filteredRelatorios.length}
                    />

                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Relatório</th>
                                    <th className="px-4 py-3 font-semibold">Origem / Periodicidade</th>
                                    <th className="px-4 py-3 font-semibold">Resumo</th>
                                    <th className="px-4 py-3 font-semibold">Gerado em</th>
                                    <th className="px-4 py-3 text-right font-semibold">Exportar / Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filteredRelatorios.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            {relatorios.length === 0 ? (
                                                <>
                                                    Nenhum relatório gerado ainda. Use o formulário acima ou o endpoint{' '}
                                                    <code>POST /v1/relatorios/processos</code>.
                                                </>
                                            ) : (
                                                'Nenhum relatório corresponde aos filtros aplicados.'
                                            )}
                                        </td>
                                    </tr>
                                ) : (
                                    filteredRelatorios.map((r) => (
                                        <tr key={r.uuid}>
                                            <td className="px-4 py-3">
                                                <p className="font-semibold text-slate-900">{r.titulo}</p>
                                                <p className="font-mono text-[10px] text-slate-400">{r.uuid}</p>
                                            </td>
                                            <td className="px-4 py-3">
                                                <span className="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800 uppercase">
                                                    {r.origem}
                                                </span>
                                                <span className="ml-1.5 text-[11px] text-slate-500">
                                                    {PERIODICIDADE_LABEL[r.periodicidade] ?? r.periodicidade}
                                                </span>
                                            </td>
                                            <td className="px-4 py-3 text-slate-700">
                                                {r.total_processos} proc · {r.total_movimentacoes} mov ·{' '}
                                                {r.total_publicacoes} pub
                                            </td>
                                            <td className="px-4 py-3 whitespace-nowrap text-slate-500">
                                                {r.gerado_em_formatado || new Date(r.gerado_em).toLocaleString('pt-BR')}
                                            </td>
                                            <td className="px-4 py-3 text-right">
                                                <div className="flex justify-end gap-1.5">
                                                    <button
                                                        type="button"
                                                        onClick={() => handleVerDetalhes(r.uuid)}
                                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        {loadingDetalhe ? '...' : 'Visualizar'}
                                                    </button>
                                                    <a
                                                        href={`/portal/relatorios/${r.uuid}/pdf`}
                                                        className="rounded-lg bg-rose-600 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-rose-500"
                                                    >
                                                        Baixar PDF
                                                    </a>
                                                    <a
                                                        href={`/portal/relatorios/${r.uuid}/json`}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                        className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-100"
                                                    >
                                                        JSON
                                                    </a>
                                                    <button
                                                        type="button"
                                                        onClick={() => handleExcluir(r)}
                                                        className="rounded-lg border border-rose-200 px-2 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                                    >
                                                        ✕
                                                    </button>
                                                </div>
                                            </td>
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </section>

                {/* Modal Detalhes do Relatório com Abas */}
                <TabbedModal
                    open={Boolean(detalhe)}
                    onClose={() => setDetalhe(null)}
                    title={detalhe?.titulo || 'Detalhes do Relatório'}
                    subtitle={
                        detalhe
                            ? `${detalhe.total_encontrados}/${detalhe.total_processos} localizado(s) · ${detalhe.total_movimentacoes} movimentações · ${detalhe.total_publicacoes} publicações`
                            : undefined
                    }
                    maxWidthClass="max-w-3xl"
                    tabs={[
                        { id: 'processos', label: 'Processos', badge: detalhe?.itens?.length ?? 0 },
                        { id: 'resumo', label: 'Cabeçalho & Emissão' },
                    ]}
                    activeTab={abaDetalhe}
                    onTabChange={(id) => setAbaDetalhe(id as 'resumo' | 'processos')}
                    footerRight={
                        detalhe ? (
                            <>
                                <button
                                    type="button"
                                    onClick={() => setDetalhe(null)}
                                    className="rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-medium text-slate-700"
                                >
                                    Fechar
                                </button>
                                <a
                                    href={`/portal/relatorios/${detalhe.uuid}/pdf`}
                                    className="rounded-xl bg-rose-600 px-4 py-2 text-xs font-semibold text-white hover:bg-rose-500"
                                >
                                    Baixar PDF
                                </a>
                            </>
                        ) : undefined
                    }
                >
                    {detalhe && abaDetalhe === 'resumo' && (
                        <div className="space-y-3 text-xs">
                            <div className="grid grid-cols-1 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2">
                                <div>
                                    <p className="text-[11px] text-slate-500">Escritório</p>
                                    <p className="font-semibold text-slate-900">
                                        {detalhe.escritorio_nome || '—'}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-[11px] text-slate-500">Data e Hora de Emissão (Admin)</p>
                                    <p className="font-semibold text-slate-900">
                                        {detalhe.gerado_em_formatado ||
                                            new Date(detalhe.gerado_em).toLocaleString('pt-BR')}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-[11px] text-slate-500">Gerado por</p>
                                    <p className="font-semibold text-slate-900">
                                        {detalhe.gerado_por_nome || '—'}{' '}
                                        {detalhe.gerado_por_email ? `(${detalhe.gerado_por_email})` : ''}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-[11px] text-slate-500">Código UUID</p>
                                    <p className="font-mono text-slate-700">{detalhe.uuid}</p>
                                </div>
                            </div>
                        </div>
                    )}

                    {detalhe && abaDetalhe === 'processos' && (
                        <div className="space-y-4">
                            {detalhe.itens.map((item, idx) => (
                                <div
                                    key={idx}
                                    className="rounded-xl border border-slate-200 bg-slate-50/70 p-4 text-xs"
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <span className="font-mono font-bold text-slate-900">{item.numero}</span>
                                        <span
                                            className={`rounded-full px-2 py-0.5 text-[10px] font-semibold uppercase ${
                                                item.status === 'encontrado'
                                                    ? 'bg-emerald-100 text-emerald-800'
                                                    : 'bg-amber-100 text-amber-800'
                                            }`}
                                        >
                                            {item.status}
                                        </span>
                                    </div>

                                    {item.mensagem && <p className="mt-1.5 text-slate-600">{item.mensagem}</p>}

                                    {item.processo && (
                                        <div className="mt-2 space-y-2">
                                            <p className="text-slate-700">
                                                <strong>{item.processo.tribunal}</strong> · {item.processo.classe}{' '}
                                                {item.processo.orgao_julgador
                                                    ? `· ${item.processo.orgao_julgador}`
                                                    : ''}
                                            </p>

                                            {(item.processo.movimentacoes?.length ?? 0) > 0 && (
                                                <div>
                                                    <p className="font-semibold text-slate-800">
                                                        Últimas movimentações:
                                                    </p>
                                                    <ul className="mt-1 list-disc space-y-0.5 pl-4 text-slate-600">
                                                        {item.processo.movimentacoes?.slice(0, 5).map((m, i) => (
                                                            <li key={i}>
                                                                <strong>{m.data_formatada}</strong> — {m.descricao}
                                                            </li>
                                                        ))}
                                                    </ul>
                                                </div>
                                            )}

                                            {(item.calculos?.length ?? 0) > 0 && (
                                                <div className="rounded-lg border border-emerald-200 bg-emerald-50/60 p-2.5">
                                                    <p className="font-semibold text-emerald-900">
                                                        Cálculos / Laudos Vinculados ({item.calculos?.length}):
                                                    </p>
                                                    <ul className="mt-1 space-y-1 text-[11px] text-emerald-900">
                                                        {item.calculos?.map((c) => (
                                                            <li key={c.uuid}>
                                                                <strong>{formatBRL(c.total_geral)}</strong> ({c.indexador_codigo} · {c.data_inicio} a {c.data_atualizacao}) — Original {formatBRL(c.valor_original)} · Juros {formatBRL(c.juros)}
                                                            </li>
                                                        ))}
                                                    </ul>
                                                </div>
                                            )}
                                        </div>
                                    )}
                                </div>
                            ))}
                        </div>
                    )}
                </TabbedModal>
            </PortalLayout>
        </>
    );
}
