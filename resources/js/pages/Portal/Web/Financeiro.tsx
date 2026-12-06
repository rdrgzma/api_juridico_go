import { Head } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import WebAreaNav from '../../../components/WebAreaNav';
import PortalLayout from '../../../layouts/PortalLayout';
import { csrfHeaders, formatBRL } from '../../../lib/csrf';

interface IndiceMeta {
    codigo: string;
    nome: string;
    categoria: string;
    fonte: string;
    periodicidade: string;
    data_inicio_disponivel: string;
    data_fim_disponivel: string;
    descricao: string;
}

interface PontoSerie {
    data: string;
    valor: string | number;
}

interface ParcelaFin {
    numero_parcela: number;
    prestacao_contratada: string;
    prestacao_revisada: string;
    diferenca_parcela: string;
    juros_revisado: string;
    amortizacao_revisada: string;
    saldo_devedor: string;
}

interface FinanciamentoResp {
    sucesso: boolean;
    sistema_amortizacao: string;
    valor_financiado: string;
    numero_parcelas: number;
    taxa_contratada_mensal: string;
    taxa_mercado_mensal: string;
    prestacao_contratada: string;
    prestacao_revisada_inicial: string;
    total_pago_contratado: string;
    total_devido_revisado: string;
    diferenca_total_simples: string;
    indebito_cobrado: string;
    tabela_evolucao: ParcelaFin[];
    notas_metodologicas: string[];
}

interface Props {
    indices: IndiceMeta[];
    statusColeta?: {
        em_execucao: boolean;
        ultima_execucao: string;
    } | null;
}

export default function Financeiro({ indices: indicesIniciais, statusColeta }: Props) {
    const [aba, setAba] = useState<'financiamento' | 'indices'>('financiamento');

    // Financiamento state
    const [sistema, setSistema] = useState<'PRICE' | 'SAC' | 'GAUSS'>('GAUSS');
    const [valorFinanciado, setValorFinanciado] = useState('50000.00');
    const [numeroParcelas, setNumeroParcelas] = useState(48);
    const [taxaContratada, setTaxaContratada] = useState('2.85');
    const [taxaMercado, setTaxaMercado] = useState('1.45');
    const [restituicaoDobro, setRestituicaoDobro] = useState(false);
    const [loadingFin, setLoadingFin] = useState(false);
    const [erroFin, setErroFin] = useState<string | null>(null);
    const [respFin, setRespFin] = useState<FinanciamentoResp | null>(null);

    // Índices state
    const [indices, setIndices] = useState<IndiceMeta[]>(indicesIniciais);
    const [codigoSel, setCodigoSel] = useState<string | null>(null);
    const [serie, setSerie] = useState<PontoSerie[]>([]);
    const [loadingSerie, setLoadingSerie] = useState(false);
    const [coletando, setColetando] = useState(false);
    const [msgColeta, setMsgColeta] = useState<string | null>(
        statusColeta?.ultima_execucao
            ? `Última sincronização: ${new Date(statusColeta.ultima_execucao).toLocaleString('pt-BR')}`
            : null,
    );

    async function handleCalcularFin(e: FormEvent) {
        e.preventDefault();
        setErroFin(null);
        setLoadingFin(true);
        try {
            const res = await fetch('/portal/web/financeiro/financiamento', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({
                    sistema_amortizacao: sistema,
                    valor_financiado: valorFinanciado,
                    numero_parcelas: numeroParcelas,
                    taxa_contratada_mensal: taxaContratada,
                    taxa_mercado_mensal: taxaMercado,
                    restituicao_em_dobro: restituicaoDobro,
                }),
            });
            const data = await res.json();
            if (!res.ok) {
                setErroFin(data?.erro?.mensagem || 'Não foi possível calcular o financiamento.');
                return;
            }
            setRespFin(data);
        } catch {
            setErroFin('Erro de comunicação ao calcular revisão de financiamento.');
        } finally {
            setLoadingFin(false);
        }
    }

    async function handleCarregarSerie(codigo: string) {
        setCodigoSel(codigo);
        setLoadingSerie(true);
        try {
            const res = await fetch(`/portal/web/financeiro/indices/${encodeURIComponent(codigo)}`, {
                headers: csrfHeaders(),
            });
            if (res.ok) {
                const data = await res.json();
                const lista = Array.isArray(data.serie) ? data.serie : [];
                setSerie([...lista].reverse());
            }
        } finally {
            setLoadingSerie(false);
        }
    }

    async function handleColetar() {
        setColetando(true);
        setMsgColeta(null);
        try {
            const res = await fetch('/portal/web/financeiro/coletar', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
            });
            const data = await res.json();
            if (res.ok) {
                if (Array.isArray(data.indices)) {
                    setIndices(data.indices);
                }
                setMsgColeta('Coleta oficial concluída com sucesso.');
            } else {
                setMsgColeta(data?.erro?.mensagem || 'Falha ao coletar índices.');
            }
        } catch {
            setMsgColeta('Erro de rede ao acionar o coletor de índices.');
        } finally {
            setColetando(false);
        }
    }

    return (
        <>
            <Head title="Financiamento Bancário & Índices — Área Web" />

            <PortalLayout
                title="Financiamento Bancário & Índices Econômicos"
                subtitle="Revisão pericial de contratos (Price, SAC e Gauss) e consulta às séries oficiais de correção monetária."
            >
                <WebAreaNav />

                <div className="mb-4 flex gap-2">
                    <button
                        type="button"
                        onClick={() => setAba('financiamento')}
                        className={`rounded-xl px-4 py-2 text-xs font-semibold ${
                            aba === 'financiamento'
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        }`}
                    >
                        Revisão de Financiamento (Price / SAC / Gauss)
                    </button>
                    <button
                        type="button"
                        onClick={() => setAba('indices')}
                        className={`rounded-xl px-4 py-2 text-xs font-semibold ${
                            aba === 'indices'
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        }`}
                    >
                        Índices Econômicos & Coletores ({indices.length})
                    </button>
                </div>

                {aba === 'financiamento' && (
                    <div className="space-y-6">
                        <form
                            onSubmit={handleCalcularFin}
                            className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                        >
                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Sistema Revisional
                                    </label>
                                    <select
                                        value={sistema}
                                        onChange={(e) =>
                                            setSistema(e.target.value as 'PRICE' | 'SAC' | 'GAUSS')
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="GAUSS">GAUSS (Juros Simples)</option>
                                        <option value="PRICE">PRICE (Recalculada)</option>
                                        <option value="SAC">SAC (Amortização Constante)</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Valor Financiado (R$)
                                    </label>
                                    <input
                                        type="number"
                                        step="0.01"
                                        min="1"
                                        required
                                        value={valorFinanciado}
                                        onChange={(e) => setValorFinanciado(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Parcelas (1–600)
                                    </label>
                                    <input
                                        type="number"
                                        min="1"
                                        max="600"
                                        required
                                        value={numeroParcelas}
                                        onChange={(e) => setNumeroParcelas(Number(e.target.value))}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Taxa Contratada (% a.m.)
                                    </label>
                                    <input
                                        type="number"
                                        step="0.01"
                                        min="0"
                                        required
                                        value={taxaContratada}
                                        onChange={(e) => setTaxaContratada(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Taxa Média Mercado (% a.m.)
                                    </label>
                                    <input
                                        type="number"
                                        step="0.01"
                                        min="0"
                                        required
                                        value={taxaMercado}
                                        onChange={(e) => setTaxaMercado(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                            </div>

                            <div className="mt-4 flex flex-wrap items-center justify-between gap-4">
                                <label className="flex items-center gap-2 text-xs text-slate-700">
                                    <input
                                        type="checkbox"
                                        checked={restituicaoDobro}
                                        onChange={(e) => setRestituicaoDobro(e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Aplicar repetição de indébito em dobro (Art. 42, parágrafo único, CDC)
                                </label>

                                <button
                                    type="submit"
                                    disabled={loadingFin}
                                    className="rounded-xl bg-indigo-600 px-5 py-2.5 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                                >
                                    {loadingFin ? 'Calculando...' : 'Executar Revisão Bancária'}
                                </button>
                            </div>
                        </form>

                        {erroFin && (
                            <div
                                role="alert"
                                className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-900"
                            >
                                {erroFin}
                            </div>
                        )}

                        {respFin && (
                            <>
                                <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
                                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                                        <p className="text-[11px] text-slate-500">Prestação Contratada</p>
                                        <p className="mt-1 text-lg font-bold text-slate-900">
                                            {formatBRL(respFin.prestacao_contratada)}
                                        </p>
                                        <p className="text-[11px] text-slate-400">
                                            Total: {formatBRL(respFin.total_pago_contratado)}
                                        </p>
                                    </div>
                                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                                        <p className="text-[11px] text-slate-500">
                                            Prestação Revisada ({respFin.sistema_amortizacao})
                                        </p>
                                        <p className="mt-1 text-lg font-bold text-indigo-700">
                                            {formatBRL(respFin.prestacao_revisada_inicial)}
                                        </p>
                                        <p className="text-[11px] text-slate-400">
                                            Total: {formatBRL(respFin.total_devido_revisado)}
                                        </p>
                                    </div>
                                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                                        <p className="text-[11px] text-slate-500">Diferença Simples</p>
                                        <p className="mt-1 text-lg font-bold text-slate-900">
                                            {formatBRL(respFin.diferenca_total_simples)}
                                        </p>
                                    </div>
                                    <div className="rounded-2xl border border-emerald-300 bg-emerald-50 p-4 shadow-xs">
                                        <p className="text-[11px] font-semibold text-emerald-800">
                                            Indébito a Restituir
                                        </p>
                                        <p className="mt-1 text-xl font-extrabold text-emerald-950">
                                            {formatBRL(respFin.indebito_cobrado)}
                                        </p>
                                    </div>
                                </div>

                                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                    <h3 className="text-xs font-semibold text-slate-900 uppercase">
                                        Notas Metodológicas
                                    </h3>
                                    <ul className="mt-2 list-disc space-y-1 pl-4 text-xs text-slate-600">
                                        {respFin.notas_metodologicas.map((n, i) => (
                                            <li key={i}>{n}</li>
                                        ))}
                                    </ul>
                                </div>

                                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                    <h3 className="text-sm font-semibold text-slate-900">
                                        Evolução Parcela a Parcela ({respFin.tabela_evolucao.length})
                                    </h3>
                                    <div className="mt-3 max-h-96 overflow-auto">
                                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                                            <thead className="bg-slate-50 text-slate-600">
                                                <tr>
                                                    <th className="px-3 py-2 font-semibold">#</th>
                                                    <th className="px-3 py-2 font-semibold">Contratada</th>
                                                    <th className="px-3 py-2 font-semibold">Revisada</th>
                                                    <th className="px-3 py-2 font-semibold">Diferença</th>
                                                    <th className="px-3 py-2 font-semibold">Juros Rev.</th>
                                                    <th className="px-3 py-2 font-semibold">Amortização</th>
                                                    <th className="px-3 py-2 font-semibold">Saldo Devedor</th>
                                                </tr>
                                            </thead>
                                            <tbody className="divide-y divide-slate-100">
                                                {respFin.tabela_evolucao.map((item) => (
                                                    <tr key={item.numero_parcela}>
                                                        <td className="px-3 py-1.5 font-mono">{item.numero_parcela}</td>
                                                        <td className="px-3 py-1.5">{formatBRL(item.prestacao_contratada)}</td>
                                                        <td className="px-3 py-1.5 font-medium text-indigo-700">
                                                            {formatBRL(item.prestacao_revisada)}
                                                        </td>
                                                        <td className="px-3 py-1.5 font-semibold text-emerald-700">
                                                            {formatBRL(item.diferenca_parcela)}
                                                        </td>
                                                        <td className="px-3 py-1.5 text-slate-600">
                                                            {formatBRL(item.juros_revisado)}
                                                        </td>
                                                        <td className="px-3 py-1.5 text-slate-600">
                                                            {formatBRL(item.amortizacao_revisada)}
                                                        </td>
                                                        <td className="px-3 py-1.5 text-slate-700">
                                                            {formatBRL(item.saldo_devedor)}
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                </div>
                            </>
                        )}
                    </div>
                )}

                {aba === 'indices' && (
                    <div className="space-y-5">
                        <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                            <div className="text-xs text-slate-600">
                                <p className="font-semibold text-slate-900">
                                    Base de Índices Econômicos Oficiais (BCB, IBGE, FGV, TJSP)
                                </p>
                                {msgColeta && <p className="mt-0.5 text-slate-500">{msgColeta}</p>}
                            </div>
                            <button
                                type="button"
                                onClick={handleColetar}
                                disabled={coletando}
                                className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                            >
                                {coletando ? 'Sincronizando coletores...' : 'Atualizar Índices Oficiais'}
                            </button>
                        </div>

                        <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:col-span-7">
                                {indices.map((ind) => (
                                    <button
                                        key={ind.codigo}
                                        type="button"
                                        onClick={() => handleCarregarSerie(ind.codigo)}
                                        className={`rounded-2xl border p-4 text-left transition ${
                                            codigoSel === ind.codigo
                                                ? 'border-indigo-500 bg-indigo-50/40'
                                                : 'border-slate-200 bg-white hover:border-slate-300'
                                        }`}
                                    >
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="font-mono text-xs font-bold text-indigo-700">
                                                {ind.codigo}
                                            </span>
                                            <span className="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-medium text-slate-600">
                                                {ind.periodicidade}
                                            </span>
                                        </div>
                                        <p className="mt-1 text-xs font-semibold text-slate-900">{ind.nome}</p>
                                        <p className="mt-1 text-[11px] text-slate-500">
                                            {ind.fonte} · {ind.data_inicio_disponivel} a {ind.data_fim_disponivel}
                                        </p>
                                    </button>
                                ))}
                            </div>

                            <div className="lg:col-span-5">
                                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                    <h3 className="text-sm font-semibold text-slate-900">
                                        {codigoSel
                                            ? `Série Histórica — ${codigoSel}`
                                            : 'Selecione um índice à esquerda'}
                                    </h3>

                                    {loadingSerie ? (
                                        <p className="mt-4 text-xs text-slate-500">Carregando série...</p>
                                    ) : codigoSel && serie.length > 0 ? (
                                        <div className="mt-3 max-h-96 overflow-y-auto">
                                            <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                                                <thead className="bg-slate-50 text-slate-600">
                                                    <tr>
                                                        <th className="px-3 py-2 font-semibold">Competência</th>
                                                        <th className="px-3 py-2 font-semibold">Valor / Fator</th>
                                                    </tr>
                                                </thead>
                                                <tbody className="divide-y divide-slate-100">
                                                    {serie.slice(0, 120).map((p, idx) => (
                                                        <tr key={idx}>
                                                            <td className="px-3 py-1.5 font-mono text-slate-700">
                                                                {p.data}
                                                            </td>
                                                            <td className="px-3 py-1.5 font-mono font-semibold text-slate-900">
                                                                {String(p.valor)}
                                                            </td>
                                                        </tr>
                                                    ))}
                                                </tbody>
                                            </table>
                                        </div>
                                    ) : (
                                        <p className="mt-3 text-xs text-slate-500">
                                            Clique em qualquer índice econômico para visualizar os valores mensais e fatores históricos.
                                        </p>
                                    )}
                                </div>
                            </div>
                        </div>
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
