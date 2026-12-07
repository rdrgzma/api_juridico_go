import { Head, Link } from '@inertiajs/react';
import { useEffect, useState, type ChangeEvent, type FormEvent } from 'react';
import { BrandMark } from '../../components/BrandLogo';
import TabbedModal from '../../components/TabbedModal';
import PortalLayout from '../../layouts/PortalLayout';
import { csrfHeaders, formatBRL, formatDateBR } from '../../lib/csrf';
import type {
    CalculoJudicialResponse,
    IndiceInfo,
    ParcelaFormItem,
    TipoParcela,
} from '../../types/calculo';

interface ProcessoCarteiraOpt {
    id: number;
    numero_cnj: string;
    titulo: string;
    tribunal: string;
}

interface Props {
    indices: IndiceInfo[];
    hoje: string;
    inPortal?: boolean;
    prefillLead?: {
        nome?: string;
        email?: string;
        whatsapp?: string;
    };
    processosOpts?: ProcessoCarteiraOpt[];
    prefillProcessoID?: number | null;
    prefillCNJ?: string;
}

interface AutoFillResponse {
    ok: boolean;
    mensagem?: string;
    numero_formatado?: string;
    tribunal?: string;
    segmento?: string;
    indexador_sugerido?: string;
    data_sugerida?: string;
    valor_sugerido?: number | null;
    descricao_sugerida?: string;
    classe?: string;
    titulo_partes?: string;
    link?: string;
}

interface LaudoEmitido {
    uuid: string;
    hash: string;
    url_laudo: string;
    url_validacao: string;
}

const TIPO_PARCELA_LABELS: Record<TipoParcela, string> = {
    DEBITO: 'Débito / Principal',
    CUSTA_PROCESSUAL: 'Custa Processual',
    DESPESA_PROCESSUAL: 'Despesa Processual',
    PAGAMENTO_PARCIAL: 'Pagamento Parcial (-)',
};

export default function Calculadora({
    indices,
    hoje,
    inPortal = false,
    prefillLead,
    processosOpts = [],
    prefillProcessoID = null,
    prefillCNJ = '',
}: Props) {
    const [processoJuridicoId, setProcessoJuridicoId] = useState<string>(() => {
        if (prefillProcessoID) return String(prefillProcessoID);
        if (prefillCNJ) {
            const match = processosOpts.find((p) => p.numero_cnj === prefillCNJ);
            if (match) return String(match.id);
        }
        return '';
    });
    const [numeroProcesso, setNumeroProcesso] = useState(prefillCNJ || '');

    useEffect(() => {
        if (prefillProcessoID) {
            setProcessoJuridicoId(String(prefillProcessoID));
            const match = processosOpts.find((p) => p.id === prefillProcessoID);
            if (match && !numeroProcesso) {
                setNumeroProcesso(match.numero_cnj);
            }
        } else if (prefillCNJ && !numeroProcesso) {
            setNumeroProcesso(prefillCNJ);
        }
    }, [prefillProcessoID, prefillCNJ]);
    const [dataAtualizacao, setDataAtualizacao] = useState(hoje);
    const [indexadorCodigo, setIndexadorCodigo] = useState('TJSP');
    const [aplicarDeflacao, setAplicarDeflacao] = useState(false);
    const [aplicarProRataCorrecao, setAplicarProRataCorrecao] = useState(false);
    const [imputarArt354, setImputarArt354] = useState(false);

    // Juros Moratórios
    const [jurosTipo, setJurosTipo] = useState<
        'CONVENCIONAL_MENSAL' | 'TAXA_LEGAL' | 'SELIC' | 'SEM_JUROS'
    >('TAXA_LEGAL');
    const [jurosPercentual, setJurosPercentual] = useState('1.0');
    const [jurosModo, setJurosModo] = useState<'SIMPLES' | 'COMPOSTO'>('SIMPLES');
    const [jurosProRata, setJurosProRata] = useState(true);
    const [jurosDataGeral, setJurosDataGeral] = useState('');

    // Fase de Execução
    const [multa523, setMulta523] = useState(false);
    const [honorarios523, setHonorarios523] = useState(false);
    const [multaMoratoriaPct, setMultaMoratoriaPct] = useState('0');
    const [honorariosSucPct, setHonorariosSucPct] = useState('0');

    // Parcelas
    const [parcelas, setParcelas] = useState<ParcelaFormItem[]>([
        {
            numero_item: 1,
            descricao: 'Valor Principal da Condenação',
            tipo: 'DEBITO',
            data_vencimento: '2024-01-15',
            valor_original: '10000.00',
        },
    ]);

    // Estado de UI
    const [autoFillInfo, setAutoFillInfo] = useState<AutoFillResponse | null>(null);
    const [autoFillLoading, setAutoFillLoading] = useState(false);
    const [calcLoading, setCalcLoading] = useState(false);
    const [erroGeral, setErroGeral] = useState<string | null>(null);
    const [resultado, setResultado] = useState<CalculoJudicialResponse | null>(null);

    // Importador
    const [importAberto, setImportAberto] = useState(false);
    const [textoColado, setTextoColado] = useState('');
    const [importLoading, setImportLoading] = useState(false);

    // Modal Lead Magnet / Laudo Certificado
    const [modalLeadAberto, setModalLeadAberto] = useState(false);
    const [leadNome, setLeadNome] = useState(prefillLead?.nome ?? '');
    const [leadEmail, setLeadEmail] = useState(prefillLead?.email ?? '');
    const [leadWhatsapp, setLeadWhatsapp] = useState(prefillLead?.whatsapp ?? '');
    const [leadOab, setLeadOab] = useState('');
    const [emitirLoading, setEmitirLoading] = useState(false);
    const [emitirErro, setEmitirErro] = useState<string | null>(null);
    const [laudoEmitido, setLaudoEmitido] = useState<LaudoEmitido | null>(null);

    function buildPayload() {
        return {
            numero_processo: numeroProcesso.trim() || undefined,
            data_atualizacao: dataAtualizacao,
            indexador_codigo: indexadorCodigo,
            aplicar_deflacao: aplicarDeflacao,
            aplicar_prorata_correcao: aplicarProRataCorrecao,
            imputar_art_354_cc: imputarArt354,
            juros_mora: {
                tipo: jurosTipo,
                percentual_mensal: Number.parseFloat(jurosPercentual) || 0,
                modo: jurosModo,
                data_inicio_geral: jurosDataGeral || undefined,
                aplicar_prorata_die: jurosProRata,
            },
            fase_execucao: {
                aplicar_art_523_multa: multa523,
                aplicar_art_523_honorarios: honorarios523,
                multa_moratoria_percentual: Number.parseFloat(multaMoratoriaPct) || 0,
                honorarios_sucumbenciais_percentual: Number.parseFloat(honorariosSucPct) || 0,
            },
            parcelas: parcelas.map((p, i) => ({
                numero_item: i + 1,
                descricao: p.descricao.trim() || `Parcela ${i + 1}`,
                tipo: p.tipo,
                data_vencimento: p.data_vencimento,
                valor_original: Number.parseFloat(p.valor_original.replace(',', '.')) || 0,
            })),
        };
    }

    async function handleAutoFill() {
        if (!numeroProcesso.trim()) {
            return;
        }
        setAutoFillLoading(true);
        setErroGeral(null);
        setAutoFillInfo(null);

        try {
            const res = await fetch('/calculadora/identificar-processo', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero_processo: numeroProcesso }),
            });
            const data = (await res.json()) as AutoFillResponse;
            if (!res.ok || !data.ok) {
                setErroGeral(data.mensagem ?? 'Não foi possível identificar o número CNJ.');
                return;
            }

            setAutoFillInfo(data);
            if (data.numero_formatado) {
                setNumeroProcesso(data.numero_formatado);
            }
            if (data.indexador_sugerido) {
                setIndexadorCodigo(data.indexador_sugerido);
            }
            if (data.data_sugerida || data.valor_sugerido || data.descricao_sugerida) {
                setParcelas((prev) => {
                    const next = [...prev];
                    const first = next[0] ?? {
                        numero_item: 1,
                        descricao: 'Valor Principal',
                        tipo: 'DEBITO' as TipoParcela,
                        data_vencimento: hoje,
                        valor_original: '10000.00',
                    };
                    next[0] = {
                        ...first,
                        descricao: data.descricao_sugerida || first.descricao,
                        data_vencimento: data.data_sugerida || first.data_vencimento,
                        valor_original:
                            data.valor_sugerido && data.valor_sugerido > 0
                                ? data.valor_sugerido.toFixed(2)
                                : first.valor_original,
                    };
                    return next;
                });
            }
        } catch {
            setErroGeral('Erro de conexão ao consultar o número CNJ.');
        } finally {
            setAutoFillLoading(false);
        }
    }

    async function handleCalcular(e: FormEvent) {
        e.preventDefault();
        setCalcLoading(true);
        setErroGeral(null);
        setLaudoEmitido(null);

        try {
            const res = await fetch('/calculadora/calcular', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify(buildPayload()),
            });
            const data = (await res.json()) as CalculoJudicialResponse;
            if (!res.ok || !data.sucesso) {
                setErroGeral(data.mensagem ?? 'Erro ao processar o cálculo judicial.');
                return;
            }
            setResultado(data);
        } catch {
            setErroGeral('Erro de comunicação com o motor de cálculo.');
        } finally {
            setCalcLoading(false);
        }
    }

    async function handleImportarArquivo(e: ChangeEvent<HTMLInputElement>) {
        const file = e.target.files?.[0];
        if (!file) {
            return;
        }
        setImportLoading(true);
        setErroGeral(null);

        try {
            const formData = new FormData();
            formData.append('planilha', file);

            const res = await fetch('/calculadora/importar-planilha', {
                method: 'POST',
                headers: csrfHeaders(),
                body: formData,
            });
            const data = (await res.json()) as {
                ok: boolean;
                mensagem?: string;
                parcelas?: Array<{
                    descricao: string;
                    data_vencimento: string;
                    valor_original: string | number;
                    tipo?: TipoParcela;
                }>;
            };

            if (!res.ok || !data.ok || !data.parcelas) {
                setErroGeral(data.mensagem ?? 'Falha ao importar planilha.');
                return;
            }

            setParcelas(
                data.parcelas.map((p, idx) => ({
                    numero_item: idx + 1,
                    descricao: p.descricao || `Parcela ${idx + 1}`,
                    tipo: p.tipo || 'DEBITO',
                    data_vencimento: p.data_vencimento,
                    valor_original: String(p.valor_original),
                })),
            );
            setImportAberto(false);
        } catch {
            setErroGeral('Falha ao enviar arquivo para importação.');
        } finally {
            setImportLoading(false);
            e.target.value = '';
        }
    }

    async function handleImportarTexto() {
        if (!textoColado.trim()) {
            return;
        }
        setImportLoading(true);
        setErroGeral(null);

        try {
            const res = await fetch('/calculadora/importar-planilha', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ texto: textoColado }),
            });
            const data = (await res.json()) as {
                ok: boolean;
                mensagem?: string;
                parcelas?: Array<{
                    descricao: string;
                    data_vencimento: string;
                    valor_original: string | number;
                    tipo?: TipoParcela;
                }>;
            };

            if (!res.ok || !data.ok || !data.parcelas) {
                setErroGeral(data.mensagem ?? 'Não foi possível interpretar o texto colado.');
                return;
            }

            setParcelas(
                data.parcelas.map((p, idx) => ({
                    numero_item: idx + 1,
                    descricao: p.descricao || `Parcela ${idx + 1}`,
                    tipo: p.tipo || 'DEBITO',
                    data_vencimento: p.data_vencimento,
                    valor_original: String(p.valor_original),
                })),
            );
            setTextoColado('');
            setImportAberto(false);
        } catch {
            setErroGeral('Falha ao importar texto colado.');
        } finally {
            setImportLoading(false);
        }
    }

    async function handleExportar(formato: 'xlsx' | 'csv') {
        if (!resultado) {
            return;
        }
        const res = await fetch(`/calculadora/exportar-planilha?formato=${formato}`, {
            method: 'POST',
            headers: csrfHeaders({ 'Content-Type': 'application/json' }),
            body: JSON.stringify(resultado),
        });
        if (!res.ok) {
            setErroGeral('Falha ao exportar planilha.');
            return;
        }
        const blob = await res.blob();
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `memoria-calculo-judicial.${formato}`;
        document.body.appendChild(a);
        a.click();
        a.remove();
        URL.revokeObjectURL(url);
    }

    async function handleEmitirLaudo(e: FormEvent) {
        e.preventDefault();
        setEmitirLoading(true);
        setEmitirErro(null);

        try {
            const res = await fetch('/calculadora/emitir-laudo', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({
                    nome: leadNome,
                    email: leadEmail,
                    whatsapp: leadWhatsapp,
                    oab: leadOab,
                    processo_juridico_id: processoJuridicoId ? Number(processoJuridicoId) : null,
                    dados_calculo: buildPayload(),
                }),
            });
            const data = (await res.json()) as {
                ok: boolean;
                mensagem?: string;
                uuid?: string;
                hash?: string;
                url_laudo?: string;
                url_validacao?: string;
            };
            if (!res.ok || !data.ok || !data.uuid) {
                setEmitirErro(data.mensagem ?? 'Erro ao emitir o laudo certificado.');
                return;
            }
            setLaudoEmitido({
                uuid: data.uuid,
                hash: data.hash ?? '',
                url_laudo: data.url_laudo ?? `/laudo/${data.uuid}/imprimir`,
                url_validacao: data.url_validacao ?? `/validar/${data.uuid}`,
            });
        } catch {
            setEmitirErro('Falha de rede ao gerar o laudo certificado.');
        } finally {
            setEmitirLoading(false);
        }
    }

    function adicionarParcela() {
        setParcelas((prev) => [
            ...prev,
            {
                numero_item: prev.length + 1,
                descricao: `Parcela ${prev.length + 1}`,
                tipo: 'DEBITO',
                data_vencimento: '2024-06-15',
                valor_original: '1000.00',
            },
        ]);
    }

    function atualizarParcela(idx: number, patch: Partial<ParcelaFormItem>) {
        setParcelas((prev) => prev.map((item, i) => (i === idx ? { ...item, ...patch } : item)));
    }

    function removerParcela(idx: number) {
        setParcelas((prev) => (prev.length > 1 ? prev.filter((_, i) => i !== idx) : prev));
    }

    const itensResultado = resultado?.itens_liquidados ?? resultado?.itens ?? [];

    const mainContent = (
        <>
            {inPortal && (
                <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs text-slate-500">
                        Motor de atualização monetária integrado ao seu painel · seus laudos ficam salvos em Meus Cálculos.
                    </span>
                    <Link
                        href="/portal/calculos"
                        className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        Ver Meus Cálculos Salvos →
                    </Link>
                </div>
            )}
            {/* Barra 1-Click Auto-Fill CNJ */}
                    <section className="mb-6 rounded-2xl border border-indigo-200 bg-gradient-to-r from-indigo-950 via-slate-900 to-slate-900 p-6 text-white shadow-sm">
                        <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
                            <div className="max-w-xl">
                                <span className="inline-flex items-center rounded-full bg-indigo-500/20 px-2.5 py-0.5 text-xs font-medium text-indigo-200 ring-1 ring-inset ring-indigo-400/30">
                                    1-Click Liquidation · DataJud + DJEN
                                </span>
                                <h2 className="mt-2 text-xl font-semibold tracking-tight">
                                    Autopreenchimento por Número CNJ
                                </h2>
                                <p className="mt-1 text-sm text-slate-300">
                                    Identifica o tribunal, seleciona o indexador oficial e busca valor da causa,
                                    data de ajuizamento e partes automaticamente.
                                </p>
                            </div>

                            <div className="flex w-full max-w-lg flex-col gap-2">
                                {inPortal && processosOpts.length > 0 && (
                                    <select
                                        value={processoJuridicoId}
                                        onChange={(e) => {
                                            const val = e.target.value;
                                            setProcessoJuridicoId(val);
                                            const chosen = processosOpts.find((p) => String(p.id) === val);
                                            if (chosen) {
                                                setNumeroProcesso(chosen.numero_cnj);
                                            }
                                        }}
                                        className="w-full rounded-xl border border-white/15 bg-slate-900/80 px-3.5 py-2 text-xs text-white focus:border-indigo-400 focus:outline-none"
                                    >
                                        <option value="">
                                            Vincular a processo da carteira (opcional — ou automático pelo CNJ)
                                        </option>
                                        {processosOpts.map((p) => (
                                            <option key={p.id} value={p.id}>
                                                {p.numero_cnj} {p.tribunal ? `(${p.tribunal})` : ''}{' '}
                                                {p.titulo ? `— ${p.titulo.slice(0, 40)}` : ''}
                                            </option>
                                        ))}
                                    </select>
                                )}
                                <div className="flex w-full flex-col gap-2 sm:flex-row">
                                    <input
                                        type="text"
                                        value={numeroProcesso}
                                        onChange={(e) => setNumeroProcesso(e.target.value)}
                                        placeholder="0000000-00.2024.8.26.0100"
                                        className="w-full rounded-xl border border-white/15 bg-white/10 px-4 py-2.5 text-sm text-white placeholder-slate-400 focus:border-indigo-400 focus:outline-none"
                                    />
                                    <button
                                        type="button"
                                        onClick={handleAutoFill}
                                        disabled={autoFillLoading}
                                        className="shrink-0 rounded-xl bg-indigo-500 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-indigo-400 disabled:opacity-50"
                                    >
                                        {autoFillLoading ? 'Consultando...' : 'Auto-preencher'}
                                    </button>
                                </div>
                            </div>
                        </div>

                        {autoFillInfo && autoFillInfo.ok && (
                            <div className="mt-4 flex flex-wrap items-center gap-3 rounded-xl bg-white/10 px-4 py-3 text-xs text-slate-100">
                                <span className="font-semibold text-emerald-300">
                                    ✓ {autoFillInfo.tribunal} ({autoFillInfo.segmento})
                                </span>
                                <span>Indexador sugerido: {autoFillInfo.indexador_sugerido}</span>
                                {autoFillInfo.titulo_partes && <span>Partes: {autoFillInfo.titulo_partes}</span>}
                                {autoFillInfo.link && (
                                    <a
                                        href={autoFillInfo.link}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="underline decoration-indigo-300 hover:text-white"
                                    >
                                        Consultar no Tribunal ↗
                                    </a>
                                )}
                            </div>
                        )}
                    </section>

                    {erroGeral && (
                        <div className="mb-6 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800">
                            {erroGeral}
                        </div>
                    )}

                    <form onSubmit={handleCalcular} className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                        {/* Coluna Esquerda: Parâmetros */}
                        <div className="flex flex-col gap-6 lg:col-span-5">
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-sm font-semibold text-slate-900">
                                    1. Correção Monetária e Data-Base
                                </h3>

                                <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-600">
                                            Data de Atualização
                                        </label>
                                        <input
                                            type="date"
                                            value={dataAtualizacao}
                                            onChange={(e) => setDataAtualizacao(e.target.value)}
                                            required
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                        />
                                    </div>

                                    <div>
                                        <label className="block text-xs font-medium text-slate-600">
                                            Indexador Oficial ({indices.length})
                                        </label>
                                        <select
                                            value={indexadorCodigo}
                                            onChange={(e) => setIndexadorCodigo(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                        >
                                            {indices.map((idx) => (
                                                <option key={idx.codigo} value={idx.codigo}>
                                                    {idx.codigo} — {idx.nome}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                </div>

                                <div className="mt-4 flex flex-col gap-2 text-xs text-slate-700">
                                    <label className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={aplicarProRataCorrecao}
                                            onChange={(e) => setAplicarProRataCorrecao(e.target.checked)}
                                            className="rounded border-slate-300"
                                        />
                                        Aplicar correção monetária pro rata die linear
                                    </label>
                                    <label className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={aplicarDeflacao}
                                            onChange={(e) => setAplicarDeflacao(e.target.checked)}
                                            className="rounded border-slate-300"
                                        />
                                        Permitir deflação negativa (índices abaixo de zero)
                                    </label>
                                    <label className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={imputarArt354}
                                            onChange={(e) => setImputarArt354(e.target.checked)}
                                            className="rounded border-slate-300"
                                        />
                                        Imputação de pagamentos parciais (Art. 354 do Código Civil)
                                    </label>
                                </div>
                            </div>

                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-sm font-semibold text-slate-900">
                                    2. Juros Moratórios & Lei 14.905/2024
                                </h3>

                                <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs font-medium text-slate-600">
                                            Regime de Juros
                                        </label>
                                        <select
                                            value={jurosTipo}
                                            onChange={(e) =>
                                                setJurosTipo(
                                                    e.target.value as
                                                        | 'CONVENCIONAL_MENSAL'
                                                        | 'TAXA_LEGAL'
                                                        | 'SELIC'
                                                        | 'SEM_JUROS',
                                                )
                                            }
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                        >
                                            <option value="TAXA_LEGAL">
                                                Taxa Legal (Lei 14.905/2024 — SELIC menos IPCA)
                                            </option>
                                            <option value="CONVENCIONAL_MENSAL">
                                                Taxa Mensal Convencional / Legal (ex: 1% a.m.)
                                            </option>
                                            <option value="SELIC">SELIC Pura (Correção + Juros)</option>
                                            <option value="SEM_JUROS">Sem Juros Moratórios</option>
                                        </select>
                                    </div>

                                    {jurosTipo === 'CONVENCIONAL_MENSAL' && (
                                        <div>
                                            <label className="block text-xs font-medium text-slate-600">
                                                Taxa (% ao mês)
                                            </label>
                                            <input
                                                type="number"
                                                step="0.01"
                                                value={jurosPercentual}
                                                onChange={(e) => setJurosPercentual(e.target.value)}
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                            />
                                        </div>
                                    )}

                                    <div>
                                        <label className="block text-xs font-medium text-slate-600">
                                            Capitalização
                                        </label>
                                        <select
                                            value={jurosModo}
                                            onChange={(e) =>
                                                setJurosModo(e.target.value as 'SIMPLES' | 'COMPOSTO')
                                            }
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                        >
                                            <option value="SIMPLES">Simples (Padrão Judicial)</option>
                                            <option value="COMPOSTO">Composta</option>
                                        </select>
                                    </div>

                                    <div>
                                        <label className="block text-xs font-medium text-slate-600">
                                            Termo Inicial Geral (ex: Citação)
                                        </label>
                                        <input
                                            type="date"
                                            value={jurosDataGeral}
                                            onChange={(e) => setJurosDataGeral(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                        />
                                    </div>
                                </div>

                                <label className="mt-3 flex items-center gap-2 text-xs text-slate-700">
                                    <input
                                        type="checkbox"
                                        checked={jurosProRata}
                                        onChange={(e) => setJurosProRata(e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Calcular juros diários pro rata die
                                </label>
                            </div>

                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-sm font-semibold text-slate-900">
                                    3. Encargos, Multas e Honorários (Art. 523 e Art. 85 CPC)
                                </h3>

                                <div className="mt-3 flex flex-col gap-2 text-xs text-slate-700">
                                    <label className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={multa523}
                                            onChange={(e) => setMulta523(e.target.checked)}
                                            className="rounded border-slate-300"
                                        />
                                        Multa de 10% do Cumprimento de Sentença (Art. 523, §1º CPC)
                                    </label>
                                    <label className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={honorarios523}
                                            onChange={(e) => setHonorarios523(e.target.checked)}
                                            className="rounded border-slate-300"
                                        />
                                        Honorários Executivos de 10% (Art. 523, §1º CPC)
                                    </label>
                                </div>

                                <div className="mt-4 grid grid-cols-2 gap-4">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-600">
                                            Multa Moratória (%)
                                        </label>
                                        <input
                                            type="number"
                                            step="0.1"
                                            min="0"
                                            value={multaMoratoriaPct}
                                            onChange={(e) => setMultaMoratoriaPct(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-600">
                                            Honorários Sucumbenciais (%)
                                        </label>
                                        <input
                                            type="number"
                                            step="0.5"
                                            min="0"
                                            value={honorariosSucPct}
                                            onChange={(e) => setHonorariosSucPct(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
                                        />
                                    </div>
                                </div>
                            </div>
                        </div>

                        {/* Coluna Direita: Parcelas + Resultados */}
                        <div className="flex flex-col gap-6 lg:col-span-7">
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <h3 className="text-sm font-semibold text-slate-900">
                                        4. Parcelas, Custas e Abatimentos ({parcelas.length})
                                    </h3>
                                    <div className="flex items-center gap-2">
                                        <button
                                            type="button"
                                            onClick={() => setImportAberto((v) => !v)}
                                            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                        >
                                            Importar Excel / CSV
                                        </button>
                                        <button
                                            type="button"
                                            onClick={adicionarParcela}
                                            className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800"
                                        >
                                            + Adicionar Parcela
                                        </button>
                                    </div>
                                </div>

                                {importAberto && (
                                    <div className="mt-4 rounded-xl border border-slate-200 bg-slate-50 p-4">
                                        <div className="flex flex-col gap-3">
                                            <div>
                                                <label className="block text-xs font-medium text-slate-700">
                                                    Enviar arquivo .xlsx ou .csv
                                                </label>
                                                <input
                                                    type="file"
                                                    accept=".xlsx,.csv,.txt"
                                                    onChange={handleImportarArquivo}
                                                    disabled={importLoading}
                                                    className="mt-1 block w-full text-xs text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-slate-900 file:px-3 file:py-1.5 file:text-xs file:font-medium file:text-white"
                                                />
                                            </div>
                                            <div>
                                                <label className="block text-xs font-medium text-slate-700">
                                                    Ou cole linhas (descrição;data;valor)
                                                </label>
                                                <textarea
                                                    rows={3}
                                                    value={textoColado}
                                                    onChange={(e) => setTextoColado(e.target.value)}
                                                    placeholder="Aluguel Jan/2024;2024-01-10;1500,00"
                                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs focus:border-slate-900 focus:outline-none"
                                                />
                                                <button
                                                    type="button"
                                                    onClick={handleImportarTexto}
                                                    disabled={importLoading}
                                                    className="mt-2 rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                                                >
                                                    {importLoading ? 'Importando...' : 'Importar Texto'}
                                                </button>
                                            </div>
                                        </div>
                                    </div>
                                )}

                                <div className="mt-4 flex flex-col gap-3">
                                    {parcelas.map((parcela, idx) => (
                                        <div
                                            key={idx}
                                            className="grid grid-cols-1 gap-2 rounded-xl border border-slate-200 bg-slate-50/70 p-3 sm:grid-cols-12"
                                        >
                                            <div className="sm:col-span-4">
                                                <label className="block text-[11px] font-medium text-slate-500">
                                                    Descrição
                                                </label>
                                                <input
                                                    type="text"
                                                    value={parcela.descricao}
                                                    onChange={(e) =>
                                                        atualizarParcela(idx, { descricao: e.target.value })
                                                    }
                                                    className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                                />
                                            </div>
                                            <div className="sm:col-span-3">
                                                <label className="block text-[11px] font-medium text-slate-500">
                                                    Natureza
                                                </label>
                                                <select
                                                    value={parcela.tipo}
                                                    onChange={(e) =>
                                                        atualizarParcela(idx, {
                                                            tipo: e.target.value as TipoParcela,
                                                        })
                                                    }
                                                    className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5 text-xs"
                                                >
                                                    {Object.entries(TIPO_PARCELA_LABELS).map(([k, label]) => (
                                                        <option key={k} value={k}>
                                                            {label}
                                                        </option>
                                                    ))}
                                                </select>
                                            </div>
                                            <div className="sm:col-span-2">
                                                <label className="block text-[11px] font-medium text-slate-500">
                                                    Vencimento
                                                </label>
                                                <input
                                                    type="date"
                                                    value={parcela.data_vencimento}
                                                    onChange={(e) =>
                                                        atualizarParcela(idx, { data_vencimento: e.target.value })
                                                    }
                                                    required
                                                    className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5 text-xs"
                                                />
                                            </div>
                                            <div className="sm:col-span-2">
                                                <label className="block text-[11px] font-medium text-slate-500">
                                                    Valor (R$)
                                                </label>
                                                <input
                                                    type="text"
                                                    value={parcela.valor_original}
                                                    onChange={(e) =>
                                                        atualizarParcela(idx, { valor_original: e.target.value })
                                                    }
                                                    required
                                                    className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                                />
                                            </div>
                                            <div className="flex items-end justify-end sm:col-span-1">
                                                <button
                                                    type="button"
                                                    onClick={() => removerParcela(idx)}
                                                    title="Remover parcela"
                                                    className="rounded-lg px-2 py-1.5 text-xs font-semibold text-rose-600 hover:bg-rose-50"
                                                >
                                                    ✕
                                                </button>
                                            </div>
                                        </div>
                                    ))}
                                </div>

                                <div className="mt-5 flex items-center justify-end">
                                    <button
                                        type="submit"
                                        disabled={calcLoading}
                                        className="w-full rounded-xl bg-slate-900 px-6 py-3 text-sm font-semibold text-white shadow-xs transition hover:bg-slate-800 disabled:opacity-50 sm:w-auto"
                                    >
                                        {calcLoading ? 'Calculando Liquidação...' : 'Calcular Liquidação Judicial'}
                                    </button>
                                </div>
                            </div>

                            {/* Painel de Resultados */}
                            {resultado && (
                                <div className="rounded-2xl border border-emerald-200 bg-white p-6 shadow-xs">
                                    <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4">
                                        <div>
                                            <span className="text-xs font-semibold tracking-wider text-emerald-700 uppercase">
                                                Memória Liquidada · {resultado.resumo.indexador}
                                            </span>
                                            <h3 className="text-lg font-bold text-slate-900">
                                                Total Geral Devido: {formatBRL(resultado.resumo.total_geral_devido)}
                                            </h3>
                                        </div>

                                        <div className="flex flex-wrap items-center gap-2">
                                            <button
                                                type="button"
                                                onClick={() => handleExportar('xlsx')}
                                                className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                            >
                                                Baixar Excel (.xlsx)
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => handleExportar('csv')}
                                                className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                            >
                                                CSV
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => setModalLeadAberto(true)}
                                                className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white shadow-xs hover:bg-emerald-500"
                                            >
                                                Emitir Laudo Certificado (QR Code / PDF)
                                            </button>
                                        </div>
                                    </div>

                                    {/* Cards KPI */}
                                    <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
                                        <div className="rounded-xl bg-slate-50 p-3">
                                            <p className="text-[11px] font-medium text-slate-500">
                                                Principal Original
                                            </p>
                                            <p className="mt-1 text-sm font-semibold text-slate-900">
                                                {formatBRL(resultado.resumo.total_principal_original)}
                                            </p>
                                        </div>
                                        <div className="rounded-xl bg-slate-50 p-3">
                                            <p className="text-[11px] font-medium text-slate-500">
                                                Principal Corrigido
                                            </p>
                                            <p className="mt-1 text-sm font-semibold text-slate-900">
                                                {formatBRL(resultado.resumo.total_principal_corrigido)}
                                            </p>
                                        </div>
                                        <div className="rounded-xl bg-slate-50 p-3">
                                            <p className="text-[11px] font-medium text-slate-500">
                                                Juros Totais
                                            </p>
                                            <p className="mt-1 text-sm font-semibold text-slate-900">
                                                {formatBRL(resultado.resumo.total_juros)}
                                            </p>
                                        </div>
                                        <div className="rounded-xl bg-slate-50 p-3">
                                            <p className="text-[11px] font-medium text-slate-500">
                                                Multas + Honorários
                                            </p>
                                            <p className="mt-1 text-sm font-semibold text-slate-900">
                                                {formatBRL(
                                                    Number(resultado.resumo.total_multas) +
                                                        Number(resultado.resumo.total_honorarios),
                                                )}
                                            </p>
                                        </div>
                                    </div>

                                    {/* Tabela Analítica */}
                                    <div className="mt-5 overflow-x-auto">
                                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                                            <thead className="bg-slate-50 text-slate-600">
                                                <tr>
                                                    <th className="px-3 py-2 font-semibold">Parcela</th>
                                                    <th className="px-3 py-2 font-semibold">Venc.</th>
                                                    <th className="px-3 py-2 text-right font-semibold">Original</th>
                                                    <th className="px-3 py-2 text-right font-semibold">Corrigido</th>
                                                    <th className="px-3 py-2 text-right font-semibold">Juros</th>
                                                    <th className="px-3 py-2 text-right font-semibold">Total</th>
                                                </tr>
                                            </thead>
                                            <tbody className="divide-y divide-slate-100">
                                                {itensResultado.map((item) => (
                                                    <tr key={item.numero_item}>
                                                        <td className="px-3 py-2 font-medium text-slate-900">
                                                            {item.descricao}
                                                        </td>
                                                        <td className="px-3 py-2 text-slate-600">
                                                            {formatDateBR(item.data_vencimento)}
                                                        </td>
                                                        <td className="px-3 py-2 text-right text-slate-700">
                                                            {formatBRL(item.valor_original)}
                                                        </td>
                                                        <td className="px-3 py-2 text-right text-slate-700">
                                                            {formatBRL(item.valor_corrigido)}
                                                        </td>
                                                        <td className="px-3 py-2 text-right text-slate-700">
                                                            {formatBRL(item.valor_juros_mora)}
                                                        </td>
                                                        <td className="px-3 py-2 text-right font-semibold text-slate-900">
                                                            {formatBRL(item.total_item)}
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>

                                    {resultado.notas_metodologicas?.length > 0 && (
                                        <div className="mt-4 rounded-xl bg-slate-50 p-3 text-[11px] text-slate-600">
                                            <p className="font-semibold text-slate-800">Notas Metodológicas:</p>
                                            <ul className="mt-1 list-disc space-y-0.5 pl-4">
                                                {resultado.notas_metodologicas.map((nota, i) => (
                                                    <li key={i}>{nota}</li>
                                                ))}
                                            </ul>
                                        </div>
                                    )}
                                </div>
                            )}
                        </div>
                    </form>
        </>
    );

    return (
        <>
            <Head title="Calculadora Judicial — Robô Jurídico" />

            {inPortal ? (
                <PortalLayout
                    title="Calculadora Judicial"
                    subtitle="Motor Go de alta precisão · Lei 14.905/2024 · Paridade DrCalc / PJe-Calc"
                >
                    {mainContent}
                </PortalLayout>
            ) : (
                <div className="min-h-screen bg-slate-50 text-slate-900">
                    <header className="border-b border-slate-200 bg-white">
                        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-4 sm:px-6 lg:px-8">
                            <div className="flex items-center gap-3">
                                <BrandMark className="h-10 w-10" />
                                <div>
                                    <div className="flex items-center gap-2">
                                        <h1 className="text-base font-semibold tracking-tight text-slate-900">
                                            Liquidação Judicial
                                        </h1>
                                        <span className="rounded-md border border-indigo-200 bg-indigo-50 px-1.5 py-0.5 text-[10px] font-bold tracking-wider text-indigo-700 uppercase">
                                            Beta
                                        </span>
                                    </div>
                                    <p className="text-xs text-slate-500">
                                        Motor Go de alta precisão · Lei 14.905/2024 · Paridade DrCalc / PJe-Calc
                                    </p>
                                </div>
                            </div>

                            <nav className="flex items-center gap-3 text-sm font-medium">
                                <a
                                    href="/docs"
                                    target="_blank"
                                    rel="noreferrer"
                                    className="rounded-lg border border-slate-200 px-3 py-1.5 text-slate-700 transition hover:bg-slate-100"
                                >
                                    API Swagger
                                </a>
                                <Link
                                    href="/portal"
                                    className="rounded-lg border border-slate-200 px-3 py-1.5 text-slate-700 transition hover:bg-slate-100"
                                >
                                    Portal do Cliente
                                </Link>
                                <Link
                                    href="/login"
                                    className="rounded-lg bg-slate-900 px-3 py-1.5 text-white transition hover:bg-slate-800"
                                >
                                    Entrar
                                </Link>
                            </nav>
                        </div>
                    </header>

                    <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">{mainContent}</main>
                </div>
            )}

            {/* Modal Lead Magnet / Laudo Certificado */}
            <TabbedModal
                open={modalLeadAberto}
                onClose={() => setModalLeadAberto(false)}
                title="Emitir Laudo Pericial Certificado"
                subtitle="Gere o relatório A4 para peticionamento com selo de autenticidade SHA-256 e QR Code verificável."
                maxWidthClass="max-w-md"
                onSubmit={laudoEmitido ? undefined : handleEmitirLaudo}
                errorBanner={emitirErro}
                processing={emitirLoading}
                submitLabel="Gerar Laudo Certificado Agora"
                submitProcessingLabel="Certificando Laudo..."
                submitTone="emerald"
            >
                {laudoEmitido ? (
                    <div className="space-y-4">
                        <div className="rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-xs text-emerald-900">
                            <p className="font-semibold">✓ Laudo certificado emitido com sucesso!</p>
                            <p className="mt-1 break-all font-mono text-[11px] text-emerald-800">
                                SHA-256: {laudoEmitido.hash}
                            </p>
                        </div>
                        <div className="flex flex-col gap-2">
                            <Link
                                href={laudoEmitido.url_laudo}
                                className="rounded-xl bg-slate-900 px-4 py-2.5 text-center text-sm font-semibold text-white hover:bg-slate-800"
                            >
                                Abrir Laudo A4 para Impressão / PDF
                            </Link>
                            <Link
                                href={laudoEmitido.url_validacao}
                                className="rounded-xl border border-slate-300 px-4 py-2 text-center text-xs font-medium text-slate-700 hover:bg-slate-50"
                            >
                                Ver Selo Público de Autenticidade
                            </Link>
                        </div>
                    </div>
                ) : (
                    <div className="space-y-3">
                        {inPortal && (processoJuridicoId || numeroProcesso.trim()) && (
                            <div className="rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-2 text-[11px] text-indigo-900">
                                {processoJuridicoId ? (
                                    <span>
                                        Será vinculado ao processo selecionado e registrado no histórico de movimentações.
                                    </span>
                                ) : (
                                    <span>
                                        CNJ <strong className="font-mono">{numeroProcesso}</strong>: se cadastrado na carteira, o laudo será vinculado automaticamente.
                                    </span>
                                )}
                            </div>
                        )}
                        <div>
                            <label className="block text-xs font-medium text-slate-700">Nome Completo *</label>
                            <input
                                type="text"
                                required
                                value={leadNome}
                                onChange={(e) => setLeadNome(e.target.value)}
                                placeholder="Dr(a). Maria Silva"
                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-medium text-slate-700">
                                E-mail Profissional *
                            </label>
                            <input
                                type="email"
                                required
                                value={leadEmail}
                                onChange={(e) => setLeadEmail(e.target.value)}
                                placeholder="contato@escritorio.adv.br"
                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                            />
                        </div>
                        <div className="grid grid-cols-2 gap-3">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">WhatsApp *</label>
                                <input
                                    type="text"
                                    required
                                    value={leadWhatsapp}
                                    onChange={(e) => setLeadWhatsapp(e.target.value)}
                                    placeholder="(11) 99999-9999"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    OAB (Opcional)
                                </label>
                                <input
                                    type="text"
                                    value={leadOab}
                                    onChange={(e) => setLeadOab(e.target.value)}
                                    placeholder="OAB/SP 123456"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                        </div>
                    </div>
                )}
            </TabbedModal>
        </>
    );
}
