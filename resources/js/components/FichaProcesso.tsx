import { useEffect, useMemo, useState, type FormEvent, type ReactNode } from 'react';
import { csrfHeaders } from '../lib/csrf';
import TabbedModal from './TabbedModal';
import {
    deveExibirComplemento,
    identificarExplicacaoAto,
    normalizarTextoComparacao,
} from '../lib/processoExplicacoes';
import { analisarSituacaoAto } from '../lib/processoSituacao';

export interface FichaParte {
    nome: string;
    polo: string;
    origem?: 'base_publica' | 'escritorio' | 'mni' | string;
    documento?: string;
    advogados?: { nome: string; oab: string }[];
}

export interface FichaMovimentacao {
    id?: number | string;
    data_formatada: string;
    tipo: string;
    descricao: string;
    complemento?: string;
    orgao?: string;
    fonte?: string;
    link?: string;
    link_peca?: string;
}

export interface FichaPublicacao {
    id: string;
    data_formatada: string;
    tipo_comunicacao: string;
    orgao: string;
    texto: string;
    link?: string;
    link_peca?: string;
}

export interface FichaRastreabilidadeFonte {
    fonte: string;
    nome: string;
    estado: 'com_dados' | 'sem_registros' | 'indisponivel' | 'tempo_esgotado' | 'nao_consultada';
    origem: 'tempo_real' | 'cache_memoria' | 'cache_sqlite' | 'nao_aplicavel';
    coletado_em?: string;
    detalhes?: string;
}

export interface FichaRastreabilidade {
    coletado_em?: string;
    resumo_obtencao: string;
    atualizacao_agendada: boolean;
    fontes: FichaRastreabilidadeFonte[];
}

export interface FichaProcessoDados {
    numero: string;
    titulo?: string;
    tribunal?: string;
    segmento?: string;
    grau?: string;
    classe?: string;
    assunto?: string;
    orgao_julgador?: string;
    comarca?: string;
    link?: string;
    valor_causa_formatado?: string;
    data_ajuizamento_formatada?: string;
    data_ultima_movimentacao_formatada?: string;
    polos: {
        ativo: FichaParte[];
        passivo: FichaParte[];
        terceiros?: FichaParte[];
    };
    advogados?: { nome: string; oab: string }[];
    movimentacoes: FichaMovimentacao[];
    publicacoes?: FichaPublicacao[];
    fontes?: string[];
}

export interface FichaDocumentoGed {
    id: number;
    uuid: string;
    owner_user_id: number;
    owner_nome: string;
    visibilidade: 'privado' | 'escritorio' | string;
    titulo: string;
    categoria: string;
    nome_original: string;
    tamanho_bytes: number;
    created_at: string;
}

export interface FichaAcompanhamento {
    acompanhando: boolean;
    processo_id?: number;
    acompanhado_desde_em?: string;
    acompanhamento_habilitado?: boolean;
    alertas_habilitados?: boolean;
    notificar_advogado?: boolean;
    notificar_cliente?: boolean;
}

interface Props {
    processo: FichaProcessoDados;
    consultadoEm?: string;
    tempoMs?: number;
    avisos?: string[];
    rastreabilidade?: FichaRastreabilidade | null;
    documentosGed?: FichaDocumentoGed[];
    acompanhamento?: FichaAcompanhamento | null;
    permiteAcompanhamento?: boolean;
    permiteAgenda?: boolean;
    permiteGED?: boolean;
    onAgendar?: (mov: FichaMovimentacao) => void;
    onComentar?: (mov: FichaMovimentacao) => void;
    headerExtra?: ReactNode;
    timelineBefore?: ReactNode;
}

type FiltroTimeline = 'todos' | 'movimentacoes' | 'publicacoes' | 'audiencias' | 'calculos';

export function isAudienciaAto(m: Pick<FichaMovimentacao, 'tipo' | 'descricao' | 'complemento'>): boolean {
    const text = normalizarTextoComparacao(`${m.tipo} ${m.descricao} ${m.complemento ?? ''}`);
    return /(audiencia|conciliacao|instrucao|julgamento|sessao|pericia)/.test(text);
}

export function isPublicacaoAto(m: Pick<FichaMovimentacao, 'tipo' | 'fonte'>): boolean {
    const fonte = (m.fonte || '').toLowerCase();
    const tipo = (m.tipo || '').toLowerCase();
    return fonte === 'comunica' || fonte === 'djen' || tipo === 'publicacao_dje';
}

function parseChaveDia(dataStr: string): string {
    const s = (dataStr || '').trim();
    const br = s.match(/^(\d{2})\/(\d{2})\/(\d{4})/);
    if (br) return `${br[3]}-${br[2]}-${br[1]}`;
    const iso = s.match(/^(\d{4})-(\d{2})-(\d{2})/);
    if (iso) return `${iso[1]}-${iso[2]}-${iso[3]}`;
    return '0000-00-00';
}

function formatarDiaGrupo(chave: string, fallback: string): string {
    const m = chave.match(/^(\d{4})-(\d{2})-(\d{2})$/);
    if (!m || chave === '0000-00-00') return fallback || 'Data não informada';
    return `${m[3]}/${m[2]}/${m[1]}`;
}

function formatarDataHoraBR(iso?: string): string {
    if (!iso) return 'Data da coleta indisponível';
    const dt = new Date(iso);
    if (Number.isNaN(dt.getTime()) || dt.getUTCFullYear() < 2000) {
        return 'Data da coleta indisponível';
    }
    return new Intl.DateTimeFormat('pt-BR', {
        dateStyle: 'short',
        timeStyle: 'short',
    }).format(dt);
}

function labelEstadoFonte(f: FichaRastreabilidadeFonte): string {
    switch (f.estado) {
        case 'com_dados':
            return 'Consultada com dados';
        case 'sem_registros':
            return f.fonte === 'djen' ? 'Nenhuma publicação encontrada' : 'Consultada sem registros';
        case 'indisponivel':
            return f.fonte === 'djen' ? 'DJEN indisponível' : 'Indisponível';
        case 'tempo_esgotado':
            return 'Tempo esgotado';
        default:
            return 'Não consultada';
    }
}

function labelOrigemFonte(origem: FichaRastreabilidadeFonte['origem']): string {
    switch (origem) {
        case 'tempo_real':
            return 'Em tempo real';
        case 'cache_memoria':
            return 'Cache em memória';
        case 'cache_sqlite':
            return 'Snapshot SQLite';
        default:
            return '';
    }
}

function classeEstadoFonte(estado: FichaRastreabilidadeFonte['estado']): string {
    switch (estado) {
        case 'com_dados':
            return 'border-emerald-200 bg-emerald-50 text-emerald-800';
        case 'sem_registros':
            return 'border-slate-200 bg-slate-50 text-slate-700';
        case 'indisponivel':
            return 'border-rose-200 bg-rose-50 text-rose-800';
        case 'tempo_esgotado':
            return 'border-amber-200 bg-amber-50 text-amber-900';
        default:
            return 'border-slate-200 bg-slate-50 text-slate-400';
    }
}

function limparTituloPlaceholder(titulo?: string): string {
    const t = (titulo || '').trim();
    if (!t || t === '— × —' || t === '— x —' || t === '- x -') {
        return '';
    }
    return t;
}

function isDecisaoJudicialAto(m: Pick<FichaMovimentacao, 'tipo' | 'descricao' | 'complemento'>): boolean {
    const tipo = (m.tipo || '').toLowerCase();
    const norm = normalizarTextoComparacao(`${m.descricao} ${m.complemento ?? ''}`);
    if (/(concluso|conclusos|conclusao)\s+(para|ao|a)?\s*(despacho|decisao|sentenca|juiz)/.test(norm)) {
        return false;
    }
    if (tipo === 'despacho' || tipo === 'decisao' || tipo === 'sentenca') {
        return true;
    }
    return /(despacho proferido|proferido despacho|decisao interlocutoria|proferida decisao|sentenca proferida|proferida sentenca|julgamento|mero expediente)/.test(
        norm,
    );
}

export default function FichaProcesso({
    processo,
    consultadoEm,
    tempoMs,
    avisos = [],
    rastreabilidade,
    documentosGed = [],
    acompanhamento: acompanhamentoInicial = null,
    permiteAcompanhamento,
    permiteAgenda = false,
    permiteGED = false,
    onAgendar,
    onComentar,
    headerExtra,
    timelineBefore,
}: Props) {
    const [filtro, setFiltro] = useState<FiltroTimeline>('todos');
    const [busca, setBusca] = useState('');
    const [explicacoesAbertas, setExplicacoesAbertas] = useState<Record<string, boolean>>({});
    const [acomp, setAcomp] = useState<FichaAcompanhamento | null>(acompanhamentoInicial);
    const [acompLoading, setAcompLoading] = useState(false);
    const [acompErro, setAcompErro] = useState<string | null>(null);
    const [gedLocais, setGedLocais] = useState<FichaDocumentoGed[]>(documentosGed);
    const [gedSalvosPorUrl, setGedSalvosPorUrl] = useState<Record<string, { uuid: string; processoId?: number | null }>>({});
    const [gedImportModal, setGedImportModal] = useState<{
        url: string;
        titulo: string;
        categoria: string;
        visibilidade: 'escritorio' | 'privado';
        descricao: string;
    } | null>(null);
    const [gedImportLoading, setGedImportLoading] = useState(false);
    const [gedImportErro, setGedImportErro] = useState<string | null>(null);

    useEffect(() => {
        setAcomp(acompanhamentoInicial);
    }, [acompanhamentoInicial]);

    useEffect(() => {
        setGedLocais(documentosGed);
    }, [documentosGed]);

    async function handleConfirmarImportarGED(e: FormEvent) {
        e.preventDefault();
        if (!gedImportModal) return;
        setGedImportErro(null);
        setGedImportLoading(true);
        try {
            const res = await fetch('/portal/ged/importar-url', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({
                    ...gedImportModal,
                    numero_cnj: processo.numero,
                    processo_juridico_id: acomp?.processo_id ?? undefined,
                }),
            });
            const data = await res.json();
            if (!res.ok || !data?.ok) {
                setGedImportErro(data?.erro?.mensagem || 'Não foi possível enviar este documento para o GED.');
                return;
            }
            if (data?.documento) {
                setGedLocais((prev) => [data.documento, ...prev]);
                setGedSalvosPorUrl((prev) => ({
                    ...prev,
                    [gedImportModal.url]: {
                        uuid: data.documento.uuid,
                        processoId: data.processo_id ?? data.documento.processo_juridico_id ?? null,
                    },
                }));
            }
            setGedImportModal(null);
        } catch {
            setGedImportErro('Erro de comunicação ao enviar o documento para o GED.');
        } finally {
            setGedImportLoading(false);
        }
    }

    async function handleToggleAcompanhamento() {
        setAcompErro(null);
        setAcompLoading(true);
        const parar = Boolean(acomp?.acompanhando);
        const url = parar
            ? '/portal/web/processos/parar-acompanhar'
            : '/portal/web/processos/acompanhar';
        try {
            const res = await fetch(url, {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero: processo.numero }),
            });
            const data = await res.json();
            if (!res.ok) {
                setAcompErro(data?.erro?.mensagem || 'Não foi possível atualizar o acompanhamento.');
                return;
            }
            if (data?.acompanhamento) {
                setAcomp(data.acompanhamento);
            }
        } catch {
            setAcompErro('Erro de comunicação ao atualizar acompanhamento.');
        } finally {
            setAcompLoading(false);
        }
    }

    const tituloVisivel = limparTituloPlaceholder(processo.titulo);

    const itensTimeline = useMemo<FichaMovimentacao[]>(() => {
        const base = [...(processo.movimentacoes || [])];
        const pubs = processo.publicacoes || [];
        if (pubs.length > 0) {
            const chavesExistentes = new Set(
                base.map(
                    (m) =>
                        `${parseChaveDia(m.data_formatada)}|${normalizarTextoComparacao(m.complemento || m.descricao).slice(0, 80)}`,
                ),
            );
            for (const pub of pubs) {
                const chave = `${parseChaveDia(pub.data_formatada)}|${normalizarTextoComparacao(pub.texto || pub.tipo_comunicacao).slice(0, 80)}`;
                if (!chavesExistentes.has(chave)) {
                    chavesExistentes.add(chave);
                    base.push({
                        id: `pub-${pub.id}`,
                        data_formatada: pub.data_formatada,
                        tipo: 'publicacao_dje',
                        descricao: pub.tipo_comunicacao || 'Publicação no DJEN',
                        complemento: pub.texto,
                        orgao: pub.orgao,
                        fonte: 'comunica',
                        link: pub.link,
                        link_peca: pub.link_peca,
                    });
                }
            }
        }
        return base;
    }, [processo.movimentacoes, processo.publicacoes]);

    const contagens = useMemo(() => {
        let movs = 0;
        let pubs = 0;
        let auds = 0;
        let calcs = 0;
        for (const m of itensTimeline) {
            if (isPublicacaoAto(m)) pubs++;
            else movs++;
            if (isAudienciaAto(m)) auds++;
            if ((m.tipo || '').toLowerCase() === 'calculo') calcs++;
        }
        return { total: itensTimeline.length, movs, pubs, auds, calcs };
    }, [itensTimeline]);

    const itensFiltrados = useMemo(() => {
        const q = normalizarTextoComparacao(busca);
        return itensTimeline.filter((m) => {
            if (filtro === 'movimentacoes' && isPublicacaoAto(m)) return false;
            if (filtro === 'publicacoes' && !isPublicacaoAto(m)) return false;
            if (filtro === 'audiencias' && !isAudienciaAto(m)) return false;
            if (filtro === 'calculos' && (m.tipo || '').toLowerCase() !== 'calculo') return false;
            if (!q) return true;
            const hay = normalizarTextoComparacao(
                `${m.data_formatada} ${m.tipo} ${m.descricao} ${m.complemento ?? ''} ${m.orgao ?? ''} ${m.fonte ?? ''}`,
            );
            return hay.includes(q);
        });
    }, [itensTimeline, filtro, busca]);

    const gruposPorDia = useMemo(() => {
        const mapa = new Map<string, { chave: string; label: string; itens: FichaMovimentacao[] }>();
        for (const item of itensFiltrados) {
            const chave = parseChaveDia(item.data_formatada);
            let grupo = mapa.get(chave);
            if (!grupo) {
                grupo = {
                    chave,
                    label: formatarDiaGrupo(chave, item.data_formatada),
                    itens: [],
                };
                mapa.set(chave, grupo);
            }
            grupo.itens.push(item);
        }
        return Array.from(mapa.values()).sort((a, b) => b.chave.localeCompare(a.chave));
    }, [itensFiltrados]);

    const primeiroEvento = useMemo(() => {
        if (gruposPorDia.length === 0 || gruposPorDia[0].itens.length === 0) return null;
        const g = gruposPorDia[0];
        const m = g.itens[0];
        return {
            chave: `ato-${g.chave}-${m.id ?? 0}`,
            mov: m,
        };
    }, [gruposPorDia]);

    const situacao = useMemo(() => {
        const refMov = primeiroEvento?.mov ?? itensTimeline[0];
        return analisarSituacaoAto(refMov?.descricao, refMov?.complemento, refMov?.data_formatada);
    }, [primeiroEvento, itensTimeline]);

    const providenciasAdvogado = useMemo(
        () => itensTimeline.filter((m) => (m.fonte || '').toLowerCase() === 'manual').slice(0, 3),
        [itensTimeline],
    );

    const urlCalculadorPrazo = useMemo(() => {
        if (!situacao.prazoDetectado || situacao.prazoDetectado.tipo !== 'prazo_processual') {
            return '';
        }
        const qs = new URLSearchParams();
        if (situacao.prazoDetectado.dataISO) qs.set('data', situacao.prazoDetectado.dataISO);
        if (situacao.prazoDetectado.dias) qs.set('dias', String(situacao.prazoDetectado.dias));
        if (processo.tribunal) qs.set('tribunal', processo.tribunal);
        if (processo.numero) qs.set('cnj', processo.numero);
        if (primeiroEvento?.mov?.descricao) qs.set('descricao', primeiroEvento.mov.descricao.slice(0, 80));
        return `/portal/web/prazos?${qs.toString()}`;
    }, [situacao.prazoDetectado, processo.tribunal, processo.numero, primeiroEvento]);

    const ultimoMovData =
        processo.data_ultima_movimentacao_formatada || itensTimeline[0]?.data_formatada || 'Não informado';
    const ultimoMovDesc = itensTimeline[0]?.descricao || '';

    const temPolosIdentificados =
        (processo.polos?.ativo?.length ?? 0) > 0 ||
        (processo.polos?.passivo?.length ?? 0) > 0 ||
        (processo.polos?.terceiros?.length ?? 0) > 0;

    // Decisões do processo (despachos, decisões, sentenças efetivamente proferidos)
    const decisoesProcesso = useMemo(() => {
        const vistos = new Set<string>();
        const lista: {
            chave: string;
            data: string;
            descricao: string;
            fonte: string;
            linkDocumento?: string;
            linkPublicacao?: string;
        }[] = [];

        for (let i = 0; i < itensTimeline.length; i++) {
            const m = itensTimeline[i];
            if (!isDecisaoJudicialAto(m)) continue;
            const linkDoc = m.link_peca?.trim() || undefined;
            const linkPub =
                isPublicacaoAto(m) && m.link && m.link !== processo.link && m.link !== linkDoc
                    ? m.link
                    : undefined;
            const chaveUnica = linkDoc
                ? `doc:${linkDoc}`
                : `ato:${parseChaveDia(m.data_formatada)}:${normalizarTextoComparacao(m.descricao).slice(0, 60)}`;
            if (vistos.has(chaveUnica)) continue;
            vistos.add(chaveUnica);
            lista.push({
                chave: `${chaveUnica}-${i}`,
                data: m.data_formatada || '—',
                descricao: m.descricao,
                fonte: m.fonte || 'manual',
                linkDocumento: linkDoc,
                linkPublicacao: linkPub,
            });
        }
        return lista;
    }, [itensTimeline, processo.link]);

    // Outros documentos únicos (GED autorizado + peças não-decisórias deduplicadas)
    const outrosDocumentos = useMemo(() => {
        const vistos = new Set<string>();
        for (const d of decisoesProcesso) {
            if (d.linkDocumento) vistos.add(d.linkDocumento);
        }

        const lista: {
            chave: string;
            titulo: string;
            subtitulo: string;
            fonte: string;
            visibilidade?: string;
            urlAbrir: string;
        }[] = [];

        for (const ged of gedLocais) {
            const url = `/portal/ged/${ged.uuid}/download?inline=1`;
            if (vistos.has(url)) continue;
            vistos.add(url);
            lista.push({
                chave: `ged-${ged.uuid}`,
                titulo: ged.titulo || ged.nome_original,
                subtitulo: `${ged.categoria || 'documento'} · ${ged.nome_original}`,
                fonte: 'GED',
                visibilidade: ged.visibilidade,
                urlAbrir: url,
            });
        }

        for (let i = 0; i < itensTimeline.length; i++) {
            const m = itensTimeline[i];
            const linkDoc = m.link_peca?.trim();
            if (!linkDoc || vistos.has(linkDoc)) continue;
            vistos.add(linkDoc);
            lista.push({
                chave: `peca-${i}-${linkDoc}`,
                titulo: m.descricao,
                subtitulo: `${m.data_formatada || '—'}${m.orgao ? ` · ${m.orgao}` : ''}`,
                fonte: m.fonte || 'tribunal',
                urlAbrir: linkDoc,
            });
        }

        return lista;
    }, [decisoesProcesso, gedLocais, itensTimeline]);

    function toggleExplicacao(chaveItem: string) {
        setExplicacoesAbertas((prev) => ({ ...prev, [chaveItem]: !prev[chaveItem] }));
    }

    return (
        <div className="space-y-5">
            {avisos.length > 0 && (
                <div
                    role="status"
                    className="rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3.5 text-xs text-amber-950 sm:px-5"
                >
                    <p className="font-semibold">Avisos desta consulta</p>
                    <ul className="mt-1 list-disc space-y-0.5 pl-4">
                        {avisos.map((aviso, i) => (
                            <li key={i}>{aviso}</li>
                        ))}
                    </ul>
                </div>
            )}

            {/* Cabeçalho da Ficha do Processo */}
            <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                            {processo.tribunal && (
                                <span className="rounded-full bg-indigo-100 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-800">
                                    {processo.tribunal} {processo.grau ? `· ${processo.grau}` : ''}
                                </span>
                            )}
                            {processo.fontes?.map((f) => (
                                <span
                                    key={f}
                                    className="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-medium text-slate-600 uppercase"
                                >
                                    {f}
                                </span>
                            ))}
                            {rastreabilidade?.atualizacao_agendada && (
                                <span className="rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 text-[10px] font-semibold text-indigo-800">
                                    Atualização agendada
                                </span>
                            )}
                            {headerExtra}
                        </div>
                        <h2 className="mt-2 break-all font-mono text-base font-bold text-slate-900 sm:text-lg">
                            {processo.numero}
                        </h2>
                        {tituloVisivel && <p className="mt-0.5 text-sm text-slate-600">{tituloVisivel}</p>}
                    </div>
                    <div className="text-left text-xs text-slate-500 sm:text-right">
                        {typeof tempoMs === 'number' && (
                            <div className="flex flex-wrap items-center gap-1.5 sm:justify-end">
                                <span className="font-medium text-slate-700">Tempo: {tempoMs} ms</span>
                                {tempoMs < 150 && (
                                    <span className="rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-semibold text-emerald-800">
                                        Cache rápido
                                    </span>
                                )}
                            </div>
                        )}
                        {processo.link && (
                            <a
                                href={processo.link}
                                target="_blank"
                                rel="noreferrer"
                                className="mt-1 inline-block font-semibold text-indigo-600 hover:underline"
                            >
                                Abrir processo no tribunal ↗
                            </a>
                        )}
                        <div className="mt-2 flex flex-wrap items-center gap-2 sm:justify-end">
                            {(permiteAcompanhamento ?? acomp?.acompanhamento_habilitado ?? true) || acomp?.acompanhando ? (
                                <button
                                    type="button"
                                    disabled={acompLoading}
                                    onClick={handleToggleAcompanhamento}
                                    className={`rounded-xl px-3 py-1.5 text-[11px] font-semibold transition disabled:opacity-50 ${
                                        acomp?.acompanhando
                                            ? 'border border-rose-200 bg-rose-50 text-rose-800 hover:bg-rose-100'
                                            : 'bg-emerald-600 text-white hover:bg-emerald-500'
                                    }`}
                                >
                                    {acompLoading
                                        ? 'Salvando...'
                                        : acomp?.acompanhando
                                          ? 'Parar de acompanhar'
                                          : 'Acompanhar processo'}
                                </button>
                            ) : (
                                <span
                                    title="Acompanhamento contínuo não habilitado no plano atual"
                                    className="rounded-xl border border-slate-200 bg-slate-100 px-3 py-1.5 text-[11px] font-medium text-slate-500"
                                >
                                    Acompanhamento indisponível no plano
                                </span>
                            )}
                        </div>
                        {acomp?.acompanhando && (
                            <p className="mt-1 text-[10px] text-emerald-700">
                                Alertas por e-mail ativos
                                {acomp.acompanhado_desde_em
                                    ? ` desde ${formatarDataHoraBR(acomp.acompanhado_desde_em)}`
                                    : ''}
                                {!acomp.alertas_habilitados ? ' (ative o envio em /portal/alertas)' : ''}
                            </p>
                        )}
                        {acompErro && <p className="mt-1 text-[10px] text-rose-700">{acompErro}</p>}
                    </div>
                </div>

                {/* Rastreabilidade: Último andamento, Coleta e Fontes */}
                <div className="mt-4 rounded-xl border border-slate-200 bg-slate-50/70 p-3.5 text-xs sm:p-4">
                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                        <div>
                            <p className="text-[11px] font-medium text-slate-500">Último movimento</p>
                            <p className="mt-0.5 font-semibold text-slate-900">{ultimoMovData}</p>
                            {ultimoMovDesc && (
                                <p className="mt-0.5 truncate text-[11px] text-slate-600">{ultimoMovDesc}</p>
                            )}
                        </div>
                        <div>
                            <p className="text-[11px] font-medium text-slate-500">
                                Última coleta bem-sucedida
                            </p>
                            <p className="mt-0.5 font-semibold text-slate-900">
                                {formatarDataHoraBR(rastreabilidade?.coletado_em)}
                            </p>
                        </div>
                        {consultadoEm && (
                            <div>
                                <p className="text-[11px] font-medium text-slate-500">Horário desta consulta</p>
                                <p className="mt-0.5 font-semibold text-slate-900">
                                    {formatarDataHoraBR(consultadoEm)}
                                </p>
                            </div>
                        )}
                    </div>

                    {rastreabilidade && (
                        <div className="mt-3 border-t border-slate-200/80 pt-3">
                            <p className="text-[11px] font-medium text-slate-700">
                                Origem: {rastreabilidade.resumo_obtencao}
                            </p>
                            <div className="mt-2 flex flex-wrap gap-2">
                                {rastreabilidade.fontes.map((f) => {
                                    const origemTxt = labelOrigemFonte(f.origem);
                                    return (
                                        <span
                                            key={f.fonte}
                                            title={f.detalhes || undefined}
                                            className={`inline-flex flex-wrap items-center gap-1 rounded-lg border px-2.5 py-1 text-[11px] font-medium ${classeEstadoFonte(f.estado)}`}
                                        >
                                            <strong className="font-semibold">{f.nome}:</strong>
                                            <span>{labelEstadoFonte(f)}</span>
                                            {origemTxt && <span className="opacity-75">· {origemTxt}</span>}
                                        </span>
                                    );
                                })}
                            </div>
                        </div>
                    )}
                </div>

                {/* Metadados processuais */}
                <div className="mt-4 grid grid-cols-1 gap-3 border-t border-slate-100 pt-4 text-xs sm:grid-cols-2 lg:grid-cols-4">
                    <div>
                        <p className="text-slate-400">Classe</p>
                        <p className="font-medium text-slate-900">{processo.classe || '—'}</p>
                    </div>
                    <div>
                        <p className="text-slate-400">Assunto</p>
                        <p className="font-medium text-slate-900">{processo.assunto || '—'}</p>
                    </div>
                    <div>
                        <p className="text-slate-400">Órgão Julgador / Comarca</p>
                        <p className="font-medium text-slate-900">
                            {processo.orgao_julgador || '—'}{' '}
                            {processo.comarca ? `(${processo.comarca})` : ''}
                        </p>
                    </div>
                    <div>
                        <p className="text-slate-400">Valor da Causa / Ajuizamento</p>
                        <p className="font-medium text-slate-900">
                            {processo.valor_causa_formatado || '—'} ·{' '}
                            {processo.data_ajuizamento_formatada || '—'}
                        </p>
                    </div>
                </div>
            </div>

            {/* Partes e Polos */}
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5">
                    <h3 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
                        Polo Ativo ({processo.polos?.ativo?.length ?? 0})
                    </h3>
                    <ul className="mt-3 space-y-2 text-xs">
                        {(processo.polos?.ativo ?? []).length === 0 ? (
                            <li className="text-slate-500">Identificação indisponível</li>
                        ) : (
                            processo.polos.ativo.map((p, idx) => (
                                <li key={idx} className="rounded-lg bg-slate-50 p-2.5">
                                    <div className="flex flex-wrap items-center justify-between gap-1.5">
                                        <p className="font-semibold text-slate-900">{p.nome}</p>
                                        {p.origem === 'escritorio' && (
                                            <span className="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800">
                                                Cadastrado pelo escritório
                                            </span>
                                        )}
                                    </div>
                                    {p.documento && (
                                        <p className="mt-0.5 font-mono text-[11px] text-slate-500">
                                            {p.documento}
                                        </p>
                                    )}
                                </li>
                            ))
                        )}
                    </ul>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5">
                    <h3 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
                        Polo Passivo ({processo.polos?.passivo?.length ?? 0})
                    </h3>
                    <ul className="mt-3 space-y-2 text-xs">
                        {(processo.polos?.passivo ?? []).length === 0 ? (
                            <li className="text-slate-500">Identificação indisponível</li>
                        ) : (
                            processo.polos.passivo.map((p, idx) => (
                                <li key={idx} className="rounded-lg bg-slate-50 p-2.5">
                                    <div className="flex flex-wrap items-center justify-between gap-1.5">
                                        <p className="font-semibold text-slate-900">{p.nome}</p>
                                        {p.origem === 'escritorio' && (
                                            <span className="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800">
                                                Cadastrado pelo escritório
                                            </span>
                                        )}
                                    </div>
                                    {p.documento && (
                                        <p className="mt-0.5 font-mono text-[11px] text-slate-500">
                                            {p.documento}
                                        </p>
                                    )}
                                </li>
                            ))
                        )}
                    </ul>
                </div>

                {((processo.polos?.terceiros?.length ?? 0) > 0 || !temPolosIdentificados) &&
                    (processo.polos?.terceiros?.length ?? 0) > 0 && (
                        <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5 md:col-span-2">
                            <h3 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
                                Terceiros / Interessados ({processo.polos?.terceiros?.length ?? 0})
                            </h3>
                            <ul className="mt-3 grid grid-cols-1 gap-2 text-xs sm:grid-cols-2">
                                {processo.polos.terceiros!.map((p, idx) => (
                                    <li key={idx} className="rounded-lg bg-slate-50 p-2.5">
                                        <div className="flex flex-wrap items-center justify-between gap-1.5">
                                            <p className="font-semibold text-slate-900">{p.nome}</p>
                                            {p.origem === 'escritorio' && (
                                                <span className="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800">
                                                    Cadastrado pelo escritório
                                                </span>
                                            )}
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
            </div>

            {/* Situação do processo: resumo ligado ao evento, providências do advogado vs sugestões do sistema */}
            <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5">
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
                    <div>
                        <h3 className="text-sm font-semibold text-slate-900">Situação do processo</h3>
                        <p className="mt-0.5 text-xs text-slate-700">{situacao.resumoCurto}</p>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        {primeiroEvento && (
                            <a
                                href={`#${primeiroEvento.chave}`}
                                className="rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1 text-[11px] font-semibold text-slate-700 hover:bg-slate-100"
                            >
                                Ver evento que sustenta ↓
                            </a>
                        )}
                        {urlCalculadorPrazo && (
                            <a
                                href={urlCalculadorPrazo}
                                className="rounded-lg bg-indigo-600 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-indigo-500"
                            >
                                Abrir calculador de prazos ({situacao.prazoDetectado?.dias}d) ↗
                            </a>
                        )}
                    </div>
                </div>

                <div className="mt-3 grid grid-cols-1 gap-3 text-xs md:grid-cols-2">
                    <div className="rounded-xl border border-indigo-100 bg-indigo-50/50 p-3">
                        <p className="text-[11px] font-semibold text-indigo-900">
                            Sugestão do sistema (regra revisável)
                        </p>
                        <p className="mt-1 text-indigo-950">{situacao.sugestaoSistema}</p>
                        {situacao.prazoDetectado && (
                            <p className="mt-1.5 inline-block rounded-md bg-white px-2 py-0.5 text-[10px] font-semibold text-slate-700">
                                {situacao.prazoDetectado.rotulo}
                            </p>
                        )}
                    </div>

                    <div className="rounded-xl border border-slate-200 bg-slate-50/70 p-3">
                        <p className="text-[11px] font-semibold text-slate-800">
                            Providências cadastradas pelo advogado ({providenciasAdvogado.length})
                        </p>
                        {providenciasAdvogado.length === 0 ? (
                            <p className="mt-1 text-slate-500">
                                Nenhuma providência manual registrada pelo escritório neste processo.
                            </p>
                        ) : (
                            <ul className="mt-1 space-y-1">
                                {providenciasAdvogado.map((p, idx) => (
                                    <li key={idx} className="text-slate-700">
                                        <span className="font-medium">{p.data_formatada}</span> · {p.descricao}
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                </div>
            </div>

            {timelineBefore}

            {/* Seções Documentais: Decisões do processo e Outros documentos */}
            <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5">
                    <div className="flex items-center justify-between gap-2">
                        <h3 className="text-sm font-semibold text-slate-900">
                            Decisões do processo ({decisoesProcesso.length})
                        </h3>
                        <span className="text-[11px] text-slate-500">
                            Despachos, decisões e sentenças
                        </span>
                    </div>
                    <div className="mt-3 max-h-72 space-y-2 overflow-y-auto pr-1 text-xs">
                        {decisoesProcesso.length === 0 ? (
                            <p className="py-4 text-center text-slate-500">
                                Nenhum despacho, decisão ou sentença identificado até o momento.
                            </p>
                        ) : (
                            decisoesProcesso.map((d) => (
                                <div
                                    key={d.chave}
                                    className="rounded-xl border border-slate-200 bg-slate-50/70 p-3"
                                >
                                    <div className="flex flex-wrap items-start justify-between gap-2">
                                        <div className="min-w-0 flex-1">
                                            <p className="font-semibold text-slate-900 break-words">
                                                {d.data} · {d.descricao}
                                            </p>
                                            <p className="mt-0.5 text-[11px] text-slate-500">
                                                Fonte: <span className="uppercase">{d.fonte}</span>
                                            </p>
                                        </div>
                                        <div className="flex flex-wrap items-center gap-1.5 shrink-0">
                                            {d.linkDocumento ? (
                                                <>
                                                    <a
                                                        href={d.linkDocumento}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                        className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-100"
                                                    >
                                                        Abrir documento ↗
                                                    </a>
                                                    {permiteGED &&
                                                        d.linkDocumento.startsWith('http') &&
                                                        (gedSalvosPorUrl[d.linkDocumento] ? (
                                                            <a
                                                                href="/portal/ged"
                                                                className="rounded-lg border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-[11px] font-semibold text-emerald-800 hover:bg-emerald-100"
                                                            >
                                                                Salvo no GED ✓
                                                            </a>
                                                        ) : (
                                                            <button
                                                                type="button"
                                                                onClick={() => {
                                                                    setGedImportErro(null);
                                                                    setGedImportModal({
                                                                        url: d.linkDocumento!,
                                                                        titulo: `${d.descricao} (${d.data})`.slice(0, 120),
                                                                        categoria: 'decisao',
                                                                        visibilidade: 'escritorio',
                                                                        descricao: `Decisão importada de ${d.fonte.toUpperCase()} (${processo.numero})`,
                                                                    });
                                                                }}
                                                                className="rounded-lg border border-emerald-300 bg-white px-2.5 py-1 text-[11px] font-semibold text-emerald-800 hover:bg-emerald-50"
                                                            >
                                                                Enviar para o GED
                                                            </button>
                                                        ))}
                                                </>
                                            ) : (
                                                <span className="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-500">
                                                    Inteiro teor indisponível
                                                </span>
                                            )}
                                            {d.linkPublicacao && (
                                                <a
                                                    href={d.linkPublicacao}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100"
                                                >
                                                    Ver publicação ↗
                                                </a>
                                            )}
                                        </div>
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5">
                    <div className="flex items-center justify-between gap-2">
                        <h3 className="text-sm font-semibold text-slate-900">
                            Outros documentos ({outrosDocumentos.length})
                        </h3>
                        <span className="text-[11px] text-slate-500">GED e peças anexas</span>
                    </div>
                    <div className="mt-3 max-h-72 space-y-2 overflow-y-auto pr-1 text-xs">
                        {outrosDocumentos.length === 0 ? (
                            <p className="py-4 text-center text-slate-500">
                                Nenhum outro documento ou peça disponível para este processo.
                            </p>
                        ) : (
                            outrosDocumentos.map((doc) => (
                                <div
                                    key={doc.chave}
                                    className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 bg-slate-50/70 p-3"
                                >
                                    <div className="min-w-0 flex-1">
                                        <div className="flex flex-wrap items-center gap-1.5">
                                            <p className="font-semibold text-slate-900 break-words">
                                                {doc.titulo}
                                            </p>
                                            {doc.visibilidade && (
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                        doc.visibilidade === 'privado'
                                                            ? 'bg-amber-100 text-amber-800'
                                                            : 'bg-slate-200 text-slate-700'
                                                    }`}
                                                >
                                                    {doc.visibilidade === 'privado'
                                                        ? 'Privado'
                                                        : 'Escritório'}
                                                </span>
                                            )}
                                        </div>
                                        <p className="mt-0.5 text-[11px] text-slate-500">
                                            {doc.subtitulo} · <span className="uppercase">{doc.fonte}</span>
                                        </p>
                                    </div>
                                    <div className="flex flex-wrap items-center gap-1.5 shrink-0">
                                        <a
                                            href={doc.urlAbrir}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-100"
                                        >
                                            Abrir documento ↗
                                        </a>
                                        {permiteGED &&
                                            doc.fonte !== 'GED' &&
                                            doc.urlAbrir.startsWith('http') &&
                                            (gedSalvosPorUrl[doc.urlAbrir] ? (
                                                <a
                                                    href="/portal/ged"
                                                    className="rounded-lg border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-[11px] font-semibold text-emerald-800 hover:bg-emerald-100"
                                                >
                                                    Salvo no GED ✓
                                                </a>
                                            ) : (
                                                <button
                                                    type="button"
                                                    onClick={() => {
                                                        setGedImportErro(null);
                                                        setGedImportModal({
                                                            url: doc.urlAbrir,
                                                            titulo: doc.titulo.slice(0, 120),
                                                            categoria: 'intimacao',
                                                            visibilidade: 'escritorio',
                                                            descricao: `Peça importada da consulta (${processo.numero})`,
                                                        });
                                                    }}
                                                    className="rounded-lg border border-emerald-300 bg-white px-2.5 py-1 text-[11px] font-semibold text-emerald-800 hover:bg-emerald-50"
                                                >
                                                    Enviar para o GED
                                                </button>
                                            ))}
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </div>
            </div>

            {/* Linha do tempo agrupada por dia com filtros locais e "Mostrar explicação" */}
            <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:p-5">
                <div className="flex flex-col gap-3 border-b border-slate-100 pb-4 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h3 className="text-sm font-semibold text-slate-900">
                            Linha do Tempo ({itensFiltrados.length}
                            {itensFiltrados.length !== contagens.total ? ` de ${contagens.total}` : ''})
                        </h3>
                        <p className="text-[11px] text-slate-500">
                            Atos agrupados por dia em ordem decrescente; filtros e explicações funcionam localmente.
                        </p>
                    </div>
                    <input
                        type="search"
                        value={busca}
                        onChange={(e) => setBusca(e.target.value)}
                        placeholder="Filtrar atos, órgãos ou texto..."
                        className="w-full rounded-xl border border-slate-300 px-3 py-1.5 text-xs sm:w-64"
                    />
                </div>

                {/* Filtros conforme os dados existentes */}
                <div className="mt-3 flex flex-wrap gap-2">
                    <button
                        type="button"
                        onClick={() => setFiltro('todos')}
                        className={`rounded-full px-3 py-1 text-xs font-semibold transition ${
                            filtro === 'todos'
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100'
                        }`}
                    >
                        Todos ({contagens.total})
                    </button>
                    {contagens.movs > 0 && (
                        <button
                            type="button"
                            onClick={() => setFiltro('movimentacoes')}
                            className={`rounded-full px-3 py-1 text-xs font-semibold transition ${
                                filtro === 'movimentacoes'
                                    ? 'bg-slate-900 text-white'
                                    : 'border border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100'
                            }`}
                        >
                            Movimentações ({contagens.movs})
                        </button>
                    )}
                    {contagens.pubs > 0 && (
                        <button
                            type="button"
                            onClick={() => setFiltro('publicacoes')}
                            className={`rounded-full px-3 py-1 text-xs font-semibold transition ${
                                filtro === 'publicacoes'
                                    ? 'bg-indigo-600 text-white'
                                    : 'border border-indigo-200 bg-indigo-50 text-indigo-800 hover:bg-indigo-100'
                            }`}
                        >
                            Publicações ({contagens.pubs})
                        </button>
                    )}
                    {contagens.auds > 0 && (
                        <button
                            type="button"
                            onClick={() => setFiltro('audiencias')}
                            className={`rounded-full px-3 py-1 text-xs font-semibold transition ${
                                filtro === 'audiencias'
                                    ? 'bg-rose-600 text-white'
                                    : 'border border-rose-200 bg-rose-50 text-rose-800 hover:bg-rose-100'
                            }`}
                        >
                            Audiências ({contagens.auds})
                        </button>
                    )}
                    {contagens.calcs > 0 && (
                        <button
                            type="button"
                            onClick={() => setFiltro('calculos')}
                            className={`rounded-full px-3 py-1 text-xs font-semibold transition ${
                                filtro === 'calculos'
                                    ? 'bg-emerald-600 text-white'
                                    : 'border border-emerald-200 bg-emerald-50 text-emerald-800 hover:bg-emerald-100'
                            }`}
                        >
                            Cálculos ({contagens.calcs})
                        </button>
                    )}
                </div>

                {/* Grupos por dia */}
                <div className="mt-4 max-h-[640px] space-y-5 overflow-y-auto pr-1">
                    {gruposPorDia.length === 0 ? (
                        <p className="py-8 text-center text-xs text-slate-500">
                            Nenhum ato encontrado para o filtro selecionado.
                        </p>
                    ) : (
                        gruposPorDia.map((grupo) => (
                            <div key={grupo.chave} className="space-y-2.5">
                                <div className="sticky top-0 z-10 flex items-center justify-between rounded-lg bg-slate-100/95 px-3 py-1.5 text-xs font-semibold text-slate-800 backdrop-blur-xs">
                                    <span>{grupo.label}</span>
                                    <span className="text-[11px] font-medium text-slate-500">
                                        {grupo.itens.length} {grupo.itens.length === 1 ? 'ato' : 'atos'}
                                    </span>
                                </div>

                                <div className="space-y-2.5 pl-1 sm:pl-2">
                                    {grupo.itens.map((m, idx) => {
                                        const chaveItem = `${grupo.chave}-${m.id ?? idx}`;
                                        const ehAud = isAudienciaAto(m);
                                        const mostrarComp = deveExibirComplemento(m.descricao, m.complemento);
                                        const explicacao = identificarExplicacaoAto(m.descricao, m.complemento);
                                        const aberta = Boolean(explicacoesAbertas[chaveItem]);

                                        return (
                                            <div
                                                key={chaveItem}
                                                id={`ato-${chaveItem}`}
                                                className={`rounded-xl border p-3 text-xs ${
                                                    ehAud
                                                        ? 'border-rose-200 bg-rose-50/50'
                                                        : 'border-slate-200 bg-slate-50/70'
                                                }`}
                                            >
                                                <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                                                    <div className="min-w-0 flex-1">
                                                        <p className="font-semibold text-slate-900 break-words">
                                                            {m.descricao}
                                                        </p>
                                                        {m.orgao && (
                                                            <p className="mt-0.5 text-[11px] text-slate-500">
                                                                {m.orgao}
                                                            </p>
                                                        )}
                                                    </div>

                                                    <div className="flex flex-wrap items-center gap-1.5 shrink-0">
                                                        <span className="rounded-full border border-slate-200 bg-white px-2 py-0.5 text-[10px] font-medium text-slate-600 uppercase">
                                                            {m.fonte || 'manual'}
                                                        </span>
                                                        {m.link_peca && (
                                                            <a
                                                                href={m.link_peca}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg border border-indigo-200 bg-white px-2 py-1 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-50"
                                                            >
                                                                Abrir documento ↗
                                                            </a>
                                                        )}
                                                        {m.link && m.link !== processo.link && m.link !== m.link_peca && (
                                                            <a
                                                                href={m.link}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100"
                                                            >
                                                                {isPublicacaoAto(m)
                                                                    ? 'Ver publicação ↗'
                                                                    : 'Referência oficial ↗'}
                                                            </a>
                                                        )}
                                                        {explicacao && (
                                                            <button
                                                                type="button"
                                                                onClick={() => toggleExplicacao(chaveItem)}
                                                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-800 hover:bg-slate-100"
                                                            >
                                                                {aberta
                                                                    ? 'Ocultar explicação'
                                                                    : 'Mostrar explicação'}
                                                            </button>
                                                        )}
                                                        {onComentar && (
                                                            <button
                                                                type="button"
                                                                onClick={() => onComentar(m)}
                                                                className="rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100"
                                                            >
                                                                Comentar
                                                            </button>
                                                        )}
                                                        {permiteAgenda && onAgendar && (
                                                            <button
                                                                type="button"
                                                                onClick={() => onAgendar(m)}
                                                                className={`rounded-lg px-2.5 py-1 text-[11px] font-semibold transition ${
                                                                    ehAud
                                                                        ? 'bg-rose-600 text-white hover:bg-rose-500'
                                                                        : 'border border-indigo-200 bg-indigo-50 text-indigo-700 hover:bg-indigo-100'
                                                                }`}
                                                            >
                                                                {ehAud ? 'Enviar Audiência p/ Agenda' : 'Agendar'}
                                                            </button>
                                                        )}
                                                    </div>
                                                </div>

                                                {mostrarComp && (
                                                    <p className="mt-2 whitespace-pre-wrap break-words text-slate-700">
                                                        {m.complemento}
                                                    </p>
                                                )}

                                                {explicacao && aberta && (
                                                    <div className="mt-2.5 rounded-lg border border-indigo-200 bg-indigo-50/70 p-3 text-[11px] text-indigo-950">
                                                        <p className="font-semibold">{explicacao.rotulo}</p>
                                                        <p className="mt-1">{explicacao.resumo}</p>
                                                        <p className="mt-1 font-medium text-indigo-800">
                                                            Próximo passo: {explicacao.orientacao}
                                                        </p>
                                                    </div>
                                                )}
                                            </div>
                                        );
                                    })}
                                </div>
                            </div>
                        ))
                    )}
                </div>
            </div>

            <TabbedModal
                open={Boolean(gedImportModal)}
                onClose={() => setGedImportModal(null)}
                title="Enviar Documento para o GED e Carteira"
                subtitle="Salva uma cópia verificada (SHA-256) no GED do escritório e vincula ao processo na carteira."
                maxWidthClass="max-w-lg"
                submitLabel={gedImportLoading ? 'Baixando e salvando...' : 'Salvar no GED'}
                processing={gedImportLoading}
                onSubmit={handleConfirmarImportarGED}
            >
                {gedImportModal && (
                    <div className="space-y-3 text-xs">
                        {gedImportErro && (
                            <div
                                role="alert"
                                className="rounded-xl border border-rose-200 bg-rose-50 px-3 py-2 text-rose-900"
                            >
                                {gedImportErro}
                            </div>
                        )}
                        <div>
                            <label className="block font-medium text-slate-700">Título no GED *</label>
                            <input
                                type="text"
                                required
                                value={gedImportModal.titulo}
                                onChange={(e) =>
                                    setGedImportModal({ ...gedImportModal, titulo: e.target.value })
                                }
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2"
                            />
                        </div>
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                            <div>
                                <label className="block font-medium text-slate-700">Categoria</label>
                                <select
                                    value={gedImportModal.categoria}
                                    onChange={(e) =>
                                        setGedImportModal({ ...gedImportModal, categoria: e.target.value })
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2"
                                >
                                    <option value="decisao">Decisão / Sentença</option>
                                    <option value="intimacao">Intimação / Certidão DJEN</option>
                                    <option value="peticao">Petição</option>
                                    <option value="procuracao">Procuração</option>
                                    <option value="outros">Outros</option>
                                </select>
                            </div>
                            <div>
                                <label className="block font-medium text-slate-700">Visibilidade</label>
                                <select
                                    value={gedImportModal.visibilidade}
                                    onChange={(e) =>
                                        setGedImportModal({
                                            ...gedImportModal,
                                            visibilidade: e.target.value as 'escritorio' | 'privado',
                                        })
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2"
                                >
                                    <option value="escritorio">Escritório (equipe)</option>
                                    <option value="privado">Privado (somente eu)</option>
                                </select>
                            </div>
                        </div>
                        <div>
                            <label className="block font-medium text-slate-700">Observações</label>
                            <textarea
                                rows={2}
                                value={gedImportModal.descricao}
                                onChange={(e) =>
                                    setGedImportModal({ ...gedImportModal, descricao: e.target.value })
                                }
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2"
                            />
                        </div>
                    </div>
                )}
            </TabbedModal>
        </div>
    );
}
