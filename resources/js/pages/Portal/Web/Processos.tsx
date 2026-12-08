import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState, type FormEvent } from 'react';
import TabbedModal from '../../../components/TabbedModal';
import WebAreaNav from '../../../components/WebAreaNav';
import PortalLayout from '../../../layouts/PortalLayout';
import { csrfHeaders } from '../../../lib/csrf';

function Spinner({ className = 'h-3.5 w-3.5' }: { className?: string }) {
    return (
        <svg className={`animate-spin ${className}`} viewBox="0 0 24 24" fill="none">
            <circle
                className="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                strokeWidth="4"
            />
            <path
                className="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
            />
        </svg>
    );
}

interface Cota {
    usado_mes: number;
    limite_mensal: number;
    restante: number;
    reinicia_em: string;
}

interface CNJResult {
    ok: boolean;
    numero: string;
    numero_digitos: string;
    valido: boolean;
    tribunal?: string;
    segmento?: string;
    ano?: number;
    origem_codigo?: number;
    link_tribunal?: string;
}

interface ExisteResult {
    ok: boolean;
    numero: string;
    existe: boolean;
    fonte: string;
}

interface Parte {
    nome: string;
    polo: string;
    advogados?: { nome: string; oab: string }[];
}

interface Movimentacao {
    data_formatada: string;
    tipo: string;
    descricao: string;
    complemento?: string;
    orgao?: string;
    fonte?: string;
    link?: string;
}

interface Publicacao {
    id: string;
    data_formatada: string;
    tipo_comunicacao: string;
    orgao: string;
    texto: string;
    link?: string;
}

interface ProcessoDetalhado {
    numero: string;
    titulo: string;
    tribunal: string;
    segmento: string;
    grau: string;
    classe: string;
    assunto: string;
    orgao_julgador: string;
    comarca: string;
    link?: string;
    valor_causa_formatado?: string;
    data_ajuizamento_formatada?: string;
    data_ultima_movimentacao_formatada?: string;
    polos: {
        ativo: Parte[];
        passivo: Parte[];
        terceiros: Parte[];
    };
    advogados: { nome: string; oab: string }[];
    movimentacoes: Movimentacao[];
    publicacoes: Publicacao[];
    fontes: string[];
}

interface StatusTribunalItem {
    tribunal: string;
    estado: 'normal' | 'lento' | 'sobrecarregado';
    latencia_media_ms: number;
    falhas_429_recentes: number;
}

interface RastreabilidadeFonte {
    fonte: string;
    nome: string;
    estado: 'com_dados' | 'sem_registros' | 'indisponivel' | 'tempo_esgotado' | 'nao_consultada';
    origem: 'tempo_real' | 'cache_memoria' | 'cache_sqlite' | 'nao_aplicavel';
    coletado_em?: string;
    detalhes?: string;
}

interface RastreabilidadeConsulta {
    coletado_em?: string;
    resumo_obtencao: string;
    atualizacao_agendada: boolean;
    fontes: RastreabilidadeFonte[];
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

function labelEstadoFonte(f: RastreabilidadeFonte): string {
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

function labelOrigemFonte(origem: RastreabilidadeFonte['origem']): string {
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

function classeEstadoFonte(estado: RastreabilidadeFonte['estado']): string {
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

interface Props {
    cota: Cota;
    statusTribunais?: StatusTribunalItem[];
}

export default function Processos({ cota: cotaInicial, statusTribunais: statusIniciais = [] }: Props) {
    const [cota, setCota] = useState<Cota>(cotaInicial);
    const [statusTribunais, setStatusTribunais] = useState<StatusTribunalItem[]>(statusIniciais);
    const [numero, setNumero] = useState('');
    const [modo, setModo] = useState<'completo' | 'rapido'>('completo');
    const [comPublicacoes, setComPublicacoes] = useState(true);
    const [loading, setLoading] = useState<'cnj' | 'existe' | 'consultar' | null>(null);
    const [erro, setErro] = useState<string | null>(null);
    const [erroTribunal, setErroTribunal] = useState<{ tribunal?: string; link?: string } | null>(null);
    const page = usePage<{
        auth?: { user?: { role?: string } | null };
        portalCliente?: { permite_agenda?: boolean; permite_mni?: boolean } | null;
    }>();
    const permiteMNI =
        page.props.portalCliente?.permite_mni ?? page.props.auth?.user?.role === 'admin';
    const permiteAgenda =
        page.props.portalCliente?.permite_agenda ?? page.props.auth?.user?.role === 'admin';

    const [agendaModal, setAgendaModal] = useState<{
        titulo: string;
        tipo: string;
        numero_processo: string;
        tribunal: string;
        local_ou_link: string;
        descricao: string;
        inicio_em: string;
    } | null>(null);

    function isAudienciaMov(m: Movimentacao): boolean {
        const text = `${m.tipo} ${m.descricao} ${m.complemento ?? ''}`
            .normalize('NFD')
            .replace(/[\u0300-\u036f]/g, '')
            .toLowerCase();
        return /(audiencia|conciliacao|instrucao|julgamento|sessao|pericia)/.test(text);
    }

    function extractDateTimeFromMov(m: Movimentacao): string {
        const full = `${m.complemento ?? ''} ${m.descricao} ${m.data_formatada}`;
        const dateMatch = full.match(/(\d{2})\/(\d{2})\/(\d{4})/);
        const timeMatch = full.match(/(\d{2}):(\d{2})/);
        const now = new Date();
        const pad = (n: number) => String(n).padStart(2, '0');
        const yyyy = dateMatch ? dateMatch[3] : String(now.getFullYear());
        const mm = dateMatch ? dateMatch[2] : pad(now.getMonth() + 1);
        const dd = dateMatch ? dateMatch[1] : pad(now.getDate());
        const hh = timeMatch ? timeMatch[1] : '09';
        const min = timeMatch ? timeMatch[2] : '00';
        return `${yyyy}-${mm}-${dd}T${hh}:${min}`;
    }

    function openAgendaFromMov(m: Movimentacao) {
        if (!proc) return;
        const ehAudiencia = isAudienciaMov(m);
        setAgendaModal({
            titulo: ehAudiencia
                ? `Audiência — ${proc.numero}`
                : `${m.descricao.slice(0, 80)} — ${proc.numero}`,
            tipo: ehAudiencia ? 'audiencia' : 'prazo',
            numero_processo: proc.numero,
            tribunal: proc.tribunal || '',
            local_ou_link: m.orgao || proc.orgao_julgador || '',
            descricao: [m.data_formatada, m.descricao, m.complemento].filter(Boolean).join('\n'),
            inicio_em: extractDateTimeFromMov(m),
        });
    }

    function handleSaveAgendaMov(e: FormEvent) {
        e.preventDefault();
        if (!agendaModal) return;
        router.post(
            '/portal/agenda',
            { ...agendaModal, origem: 'movimentacao' },
            {
                onSuccess: () => setAgendaModal(null),
            },
        );
    }

    const [cnjResp, setCnjResp] = useState<CNJResult | null>(null);
    const [existeResp, setExisteResp] = useState<ExisteResult | null>(null);
    const [procResp, setProcResp] = useState<{
        consultado_em: string;
        tempo_ms: number;
        avisos?: string[];
        rastreabilidade?: RastreabilidadeConsulta;
        carteira_sincronizada?: { processo_id: number; novas_movimentacoes: number };
        processo: ProcessoDetalhado;
    } | null>(null);
    const [elapsedMs, setElapsedMs] = useState(0);

    useEffect(() => {
        if (!loading) {
            setElapsedMs(0);
            return;
        }
        const started = Date.now();
        setElapsedMs(0);
        const timer = window.setInterval(() => {
            setElapsedMs(Date.now() - started);
        }, 100);
        return () => window.clearInterval(timer);
    }, [loading]);

    function syncCota(res: Response) {
        const lim = Number(res.headers.get('X-Cota-Limite'));
        const usada = Number(res.headers.get('X-Cota-Usada'));
        const rest = Number(res.headers.get('X-Cota-Restante'));
        if (!Number.isNaN(lim) && lim > 0 && !Number.isNaN(usada) && !Number.isNaN(rest)) {
            setCota((prev) => ({ ...prev, limite_mensal: lim, usado_mes: usada, restante: rest }));
        }
    }

    async function handleValidarCNJ() {
        setErro(null);
        setErroTribunal(null);
        setLoading('cnj');
        try {
            const res = await fetch('/portal/web/processos/validar-cnj', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero }),
            });
            syncCota(res);
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Falha ao validar CNJ.');
                return;
            }
            setCnjResp(data);
        } catch {
            setErro('Erro de comunicação ao validar CNJ.');
        } finally {
            setLoading(null);
        }
    }

    async function handleExiste() {
        setErro(null);
        setErroTribunal(null);
        setLoading('existe');
        try {
            const res = await fetch('/portal/web/processos/existe', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero }),
            });
            syncCota(res);
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Falha ao verificar existência.');
                return;
            }
            setExisteResp(data);
        } catch {
            setErro('Erro de comunicação ao verificar existência.');
        } finally {
            setLoading(null);
        }
    }

    async function handleConsultar(e: FormEvent) {
        e.preventDefault();
        setErro(null);
        setErroTribunal(null);
        setLoading('consultar');
        try {
            const res = await fetch('/portal/web/processos/consultar', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero, modo, publicacoes: comPublicacoes }),
            });
            syncCota(res);
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Não foi possível consultar o processo.');
                if (data?.erro?.link_tribunal) {
                    setErroTribunal({
                        tribunal: data?.erro?.tribunal,
                        link: data?.erro?.link_tribunal,
                    });
                }
                setProcResp(null);
                return;
            }
            setProcResp(data);
            if (Array.isArray(data?.status_tribunais)) {
                setStatusTribunais(data.status_tribunais);
            }
        } catch {
            setErro('Erro de comunicação ao consultar processo.');
        } finally {
            setLoading(null);
        }
    }

    const proc = procResp?.processo;

    return (
        <>
            <Head title="Processos & CNJ — Área Web" />

            <PortalLayout
                title="Consulta de Processos & Validador CNJ"
                subtitle={`Pesquisa unificada no DataJud (CNJ) e DJEN · Cota restante: ${cota.restante.toLocaleString('pt-BR')} / ${cota.limite_mensal.toLocaleString('pt-BR')}`}
            >
                <WebAreaNav />

                {statusTribunais.some((t) => t.estado !== 'normal') && (
                    <div className="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-amber-200 bg-amber-50 px-4 py-2.5 text-xs text-amber-950">
                        <span>
                            <strong>Monitor DataJud/CNJ:</strong> fila elevada detectada em{' '}
                            {statusTribunais
                                .filter((t) => t.estado !== 'normal')
                                .map((t) => `${t.tribunal} (${t.estado === 'sobrecarregado' ? 'fila 429' : 'lento'})`)
                                .join(', ')}
                            . Processos já consultados são entregues via Cache Persistente L2 e pendências entram na fila automática.
                        </span>
                    </div>
                )}

                <form
                    onSubmit={handleConsultar}
                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                >
                    <div className="grid grid-cols-1 gap-4 md:grid-cols-12">
                        <div className="md:col-span-6">
                            <label className="block text-xs font-medium text-slate-700">
                                Número do Processo (padrão CNJ)
                            </label>
                            <input
                                type="text"
                                required
                                value={numero}
                                onChange={(e) => setNumero(e.target.value)}
                                placeholder="0000001-23.2024.8.26.0100"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 font-mono text-sm"
                            />
                        </div>

                        <div className="md:col-span-3">
                            <label className="block text-xs font-medium text-slate-700">Modo de Consulta</label>
                            <select
                                value={modo}
                                onChange={(e) => setModo(e.target.value as 'completo' | 'rapido')}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2.5 text-sm"
                            >
                                <option value="completo">Completo (DataJud + DJEN)</option>
                                <option value="rapido">Rápido (capa e andamentos)</option>
                            </select>
                        </div>

                        <div className="flex items-end md:col-span-3">
                            <label className="flex items-center gap-2 pb-2.5 text-xs text-slate-700">
                                <input
                                    type="checkbox"
                                    checked={comPublicacoes}
                                    onChange={(e) => setComPublicacoes(e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Incluir publicações do DJEN
                            </label>
                        </div>
                    </div>

                    <div className="mt-4 flex flex-wrap items-center gap-2">
                        <button
                            type="submit"
                            disabled={loading !== null || !numero.trim()}
                            className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                        >
                            {loading === 'consultar' && <Spinner />}
                            <span>
                                {loading === 'consultar'
                                    ? `Consultando... (${(elapsedMs / 1000).toFixed(1)}s)`
                                    : 'Consultar Processo (-1 cota)'}
                            </span>
                        </button>
                        <button
                            type="button"
                            onClick={handleValidarCNJ}
                            disabled={loading !== null || !numero.trim()}
                            className="inline-flex items-center gap-2 rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                        >
                            {loading === 'cnj' && <Spinner />}
                            <span>{loading === 'cnj' ? 'Validando...' : 'Validar CNJ (Grátis)'}</span>
                        </button>
                        <button
                            type="button"
                            onClick={handleExiste}
                            disabled={loading !== null || !numero.trim()}
                            className="inline-flex items-center gap-2 rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                        >
                            {loading === 'existe' && <Spinner />}
                            <span>
                                {loading === 'existe'
                                    ? `Verificando... (${(elapsedMs / 1000).toFixed(1)}s)`
                                    : 'Verificar Existência (Grátis)'}
                            </span>
                        </button>
                    </div>
                </form>

                {loading !== null && (
                    <div
                        role="status"
                        className="mt-4 space-y-4 rounded-2xl border border-indigo-200 bg-indigo-50/60 p-5 shadow-xs"
                    >
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <div className="flex items-center gap-3">
                                <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-600 text-white">
                                    <Spinner className="h-4 w-4" />
                                </div>
                                <div>
                                    <p className="text-xs font-semibold text-indigo-950">
                                        {loading === 'consultar'
                                            ? elapsedMs < 500
                                                ? 'Validando CNJ e iniciando busca paralela no DataJud e DJEN...'
                                                : elapsedMs < 1800
                                                  ? 'Consultando publicações (DJEN) e andamentos do tribunal (DataJud)...'
                                                  : 'Consolidando movimentações, partes e publicações do processo...'
                                            : loading === 'existe'
                                              ? 'Verificando existência do processo nas bases públicas...'
                                              : 'Validando estrutura e dígito verificador CNJ...'}
                                    </p>
                                    <p className="mt-0.5 text-[11px] text-indigo-700">
                                        Processo <span className="font-mono font-semibold">{numero}</span> ·{' '}
                                        {(elapsedMs / 1000).toFixed(1)}s decorridos
                                    </p>
                                </div>
                            </div>
                            <span className="rounded-full bg-white px-3 py-1 text-[11px] font-semibold text-indigo-700 ring-1 ring-indigo-200">
                                {modo === 'rapido' ? 'Modo Rápido' : 'DataJud + DJEN'}
                            </span>
                        </div>

                        {loading === 'consultar' && (
                            <>
                                <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                                    <div className="flex items-center gap-2 rounded-xl bg-white/80 px-3 py-2 text-[11px] font-medium text-slate-700">
                                        <span className="h-2 w-2 rounded-full bg-emerald-500" />
                                        <span>1. Estrutura CNJ validada</span>
                                    </div>
                                    <div className="flex items-center gap-2 rounded-xl bg-white/80 px-3 py-2 text-[11px] font-medium text-slate-700">
                                        <Spinner className="h-3 w-3 text-indigo-600" />
                                        <span>2. Publicações DJEN / PJe</span>
                                    </div>
                                    <div className="flex items-center gap-2 rounded-xl bg-white/80 px-3 py-2 text-[11px] font-medium text-slate-700">
                                        <Spinner className="h-3 w-3 text-indigo-600" />
                                        <span>
                                            3. {modo === 'completo' ? 'Histórico DataJud (CNJ)' : 'Modo rápido ativo'}
                                        </span>
                                    </div>
                                </div>

                                <div className="animate-pulse space-y-2.5 rounded-xl bg-white/70 p-4">
                                    <div className="h-3 w-1/3 rounded bg-slate-200" />
                                    <div className="h-3 w-2/3 rounded bg-slate-200" />
                                    <div className="h-3 w-1/2 rounded bg-slate-200" />
                                </div>
                            </>
                        )}
                    </div>
                )}

                {erro && (
                    <div
                        role="alert"
                        className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-900"
                    >
                        <span>{erro}</span>
                        <div className="flex flex-wrap items-center gap-2">
                            {permiteMNI && (
                                <Link
                                    href="/portal/credenciais-tribunais"
                                    className="inline-flex shrink-0 items-center gap-1 rounded-lg border border-indigo-200 bg-white px-3 py-1.5 font-semibold text-indigo-700 shadow-2xs transition hover:bg-indigo-50"
                                >
                                    Configurar MNI / Certificado A1
                                </Link>
                            )}
                            {erroTribunal?.link && (
                                <a
                                    href={erroTribunal.link}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="inline-flex shrink-0 items-center gap-1 rounded-lg border border-rose-300 bg-white px-3 py-1.5 font-semibold text-rose-900 shadow-2xs transition hover:bg-rose-100"
                                >
                                    Consultar direto no {erroTribunal.tribunal || 'Tribunal'} ↗
                                </a>
                            )}
                        </div>
                    </div>
                )}

                {/* Resultado Validação CNJ */}
                {cnjResp && (
                    <div className="mt-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="text-sm font-semibold text-slate-900">Validação Estrutural CNJ</h2>
                            <div className="flex items-center gap-2">
                                {cnjResp.link_tribunal && (
                                    <a
                                        href={cnjResp.link_tribunal}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="text-xs font-semibold text-indigo-600 hover:underline"
                                    >
                                        Abrir no {cnjResp.tribunal || 'tribunal'} ↗
                                    </a>
                                )}
                                <span
                                    className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                                        cnjResp.valido
                                            ? 'bg-emerald-100 text-emerald-800'
                                            : 'bg-rose-100 text-rose-800'
                                    }`}
                                >
                                    {cnjResp.valido ? 'CNJ Válido' : 'Dígito / Formato Inválido'}
                                </span>
                            </div>
                        </div>
                        <div className="mt-3 grid grid-cols-2 gap-3 text-xs sm:grid-cols-5">
                            <div>
                                <p className="text-slate-400">Formatado</p>
                                <p className="font-mono font-semibold text-slate-900">{cnjResp.numero || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Tribunal</p>
                                <p className="font-semibold text-slate-900">{cnjResp.tribunal || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Segmento</p>
                                <p className="font-semibold text-slate-900">{cnjResp.segmento || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Ano</p>
                                <p className="font-semibold text-slate-900">{cnjResp.ano || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Código Origem</p>
                                <p className="font-semibold text-slate-900">{cnjResp.origem_codigo ?? '—'}</p>
                            </div>
                        </div>
                    </div>
                )}

                {/* Resultado Existência */}
                {existeResp && (
                    <div className="mt-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <div className="flex items-center justify-between text-xs">
                            <div>
                                <p className="font-semibold text-slate-900">
                                    Existência de <span className="font-mono">{existeResp.numero}</span>
                                </p>
                                <p className="text-slate-500">Fonte consultada: {existeResp.fonte || 'CNJ'}</p>
                            </div>
                            <span
                                className={`rounded-full px-3 py-1 font-semibold ${
                                    existeResp.existe
                                        ? 'bg-emerald-100 text-emerald-800'
                                        : 'bg-amber-100 text-amber-800'
                                }`}
                            >
                                {existeResp.existe ? 'Encontrado nas bases públicas' : 'Não encontrado'}
                            </span>
                        </div>
                    </div>
                )}

                {/* Resultado Processo Detalhado */}
                {proc && (
                    <div className="mt-6 space-y-5">
                        {(procResp?.avisos?.length ?? 0) > 0 && (
                            <div
                                role="status"
                                className="rounded-2xl border border-amber-200 bg-amber-50 px-5 py-3.5 text-xs text-amber-950"
                            >
                                <p className="font-semibold">Avisos desta consulta</p>
                                <ul className="mt-1 list-disc space-y-0.5 pl-4">
                                    {procResp?.avisos?.map((aviso, i) => (
                                        <li key={i}>{aviso}</li>
                                    ))}
                                </ul>
                            </div>
                        )}

                        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                            <div className="flex flex-wrap items-start justify-between gap-4">
                                <div>
                                    <div className="flex flex-wrap items-center gap-2">
                                        <span className="rounded-full bg-indigo-100 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-800">
                                            {proc.tribunal} {proc.grau ? `· ${proc.grau}` : ''}
                                        </span>
                                        {proc.fontes?.map((f) => (
                                            <span
                                                key={f}
                                                className="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-medium text-slate-600 uppercase"
                                            >
                                                {f}
                                            </span>
                                        ))}
                                        {procResp?.rastreabilidade?.atualizacao_agendada && (
                                            <span className="rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 text-[10px] font-semibold text-indigo-800">
                                                Atualização agendada
                                            </span>
                                        )}
                                        {procResp?.carteira_sincronizada && (
                                            <Link
                                                href={`/portal/processos/${procResp.carteira_sincronizada.processo_id}`}
                                                className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-[10px] font-semibold text-emerald-800 hover:bg-emerald-200"
                                            >
                                                ✓ Carteira atualizada (+{procResp.carteira_sincronizada.novas_movimentacoes} mov.)
                                            </Link>
                                        )}
                                    </div>
                                    <h2 className="mt-2 font-mono text-lg font-bold text-slate-900">
                                        {proc.numero}
                                    </h2>
                                    {proc.titulo && <p className="text-sm text-slate-600">{proc.titulo}</p>}
                                </div>
                                <div className="text-right text-xs text-slate-500">
                                    <div className="flex flex-wrap items-center justify-end gap-1.5">
                                        <span className="font-medium text-slate-700">
                                            Tempo: {procResp?.tempo_ms} ms
                                        </span>
                                        {(procResp?.tempo_ms ?? 9999) < 150 && (
                                            <span className="rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-semibold text-emerald-800">
                                                Cache rápido
                                            </span>
                                        )}
                                    </div>
                                    {proc.link && (
                                        <a
                                            href={proc.link}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="mt-1 inline-block font-semibold text-indigo-600 hover:underline"
                                        >
                                            Abrir no tribunal ↗
                                        </a>
                                    )}
                                </div>
                            </div>

                            {/* Rastreabilidade do cabeçalho: Último andamento, Coleta e Fontes */}
                            <div className="mt-4 rounded-xl border border-slate-200 bg-slate-50/70 p-4 text-xs">
                                <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                                    <div>
                                        <p className="text-[11px] font-medium text-slate-500">Último movimento</p>
                                        <p className="mt-0.5 font-semibold text-slate-900">
                                            {proc.data_ultima_movimentacao_formatada ||
                                                proc.movimentacoes?.[0]?.data_formatada ||
                                                'Não informado'}
                                        </p>
                                        {proc.movimentacoes?.[0]?.descricao && (
                                            <p className="mt-0.5 truncate text-[11px] text-slate-600">
                                                {proc.movimentacoes[0].descricao}
                                            </p>
                                        )}
                                    </div>
                                    <div>
                                        <p className="text-[11px] font-medium text-slate-500">
                                            Última coleta bem-sucedida
                                        </p>
                                        <p className="mt-0.5 font-semibold text-slate-900">
                                            {formatarDataHoraBR(procResp?.rastreabilidade?.coletado_em)}
                                        </p>
                                    </div>
                                    <div>
                                        <p className="text-[11px] font-medium text-slate-500">
                                            Horário desta consulta
                                        </p>
                                        <p className="mt-0.5 font-semibold text-slate-900">
                                            {formatarDataHoraBR(procResp?.consultado_em)}
                                        </p>
                                    </div>
                                </div>

                                {procResp?.rastreabilidade && (
                                    <div className="mt-3 border-t border-slate-200/80 pt-3">
                                        <p className="text-[11px] font-medium text-slate-700">
                                            Origem: {procResp.rastreabilidade.resumo_obtencao}
                                        </p>
                                        <div className="mt-2 flex flex-wrap gap-2">
                                            {procResp.rastreabilidade.fontes.map((f) => {
                                                const origemTxt = labelOrigemFonte(f.origem);
                                                return (
                                                    <span
                                                        key={f.fonte}
                                                        title={f.detalhes || undefined}
                                                        className={`inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-[11px] font-medium ${classeEstadoFonte(f.estado)}`}
                                                    >
                                                        <strong className="font-semibold">{f.nome}:</strong>
                                                        <span>{labelEstadoFonte(f)}</span>
                                                        {origemTxt && (
                                                            <span className="opacity-75">· {origemTxt}</span>
                                                        )}
                                                    </span>
                                                );
                                            })}
                                        </div>
                                    </div>
                                )}
                            </div>

                            <div className="mt-4 grid grid-cols-2 gap-4 border-t border-slate-100 pt-4 text-xs sm:grid-cols-4">
                                <div>
                                    <p className="text-slate-400">Classe</p>
                                    <p className="font-medium text-slate-900">{proc.classe || '—'}</p>
                                </div>
                                <div>
                                    <p className="text-slate-400">Assunto</p>
                                    <p className="font-medium text-slate-900">{proc.assunto || '—'}</p>
                                </div>
                                <div>
                                    <p className="text-slate-400">Órgão Julgador / Comarca</p>
                                    <p className="font-medium text-slate-900">
                                        {proc.orgao_julgador || '—'} {proc.comarca ? `(${proc.comarca})` : ''}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-slate-400">Valor da Causa / Ajuizamento</p>
                                    <p className="font-medium text-slate-900">
                                        {proc.valor_causa_formatado || '—'} ·{' '}
                                        {proc.data_ajuizamento_formatada || '—'}
                                    </p>
                                </div>
                            </div>
                        </div>

                        {/* Polos e Advogados */}
                        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
                                    Polo Ativo ({proc.polos?.ativo?.length ?? 0})
                                </h3>
                                <ul className="mt-3 space-y-2 text-xs">
                                    {(proc.polos?.ativo ?? []).length === 0 ? (
                                        <li className="text-slate-400">Não informado nas bases públicas.</li>
                                    ) : (
                                        proc.polos.ativo.map((p, idx) => (
                                            <li key={idx} className="rounded-lg bg-slate-50 p-2.5">
                                                <p className="font-semibold text-slate-900">{p.nome}</p>
                                            </li>
                                        ))
                                    )}
                                </ul>
                            </div>
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
                                    Polo Passivo ({proc.polos?.passivo?.length ?? 0})
                                </h3>
                                <ul className="mt-3 space-y-2 text-xs">
                                    {(proc.polos?.passivo ?? []).length === 0 ? (
                                        <li className="text-slate-400">Não informado nas bases públicas.</li>
                                    ) : (
                                        proc.polos.passivo.map((p, idx) => (
                                            <li key={idx} className="rounded-lg bg-slate-50 p-2.5">
                                                <p className="font-semibold text-slate-900">{p.nome}</p>
                                            </li>
                                        ))
                                    )}
                                </ul>
                            </div>
                        </div>

                        {/* Movimentações */}
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <h3 className="text-sm font-semibold text-slate-900">
                                Movimentações ({proc.movimentacoes?.length ?? 0})
                            </h3>
                            <div className="mt-3 max-h-96 space-y-2 overflow-y-auto pr-1">
                                {(proc.movimentacoes ?? []).map((m, idx) => {
                                    const ehAudiencia = isAudienciaMov(m);
                                    return (
                                        <div
                                            key={idx}
                                            className={`rounded-xl border p-3 text-xs ${
                                                ehAudiencia
                                                    ? 'border-rose-200 bg-rose-50/50'
                                                    : 'border-slate-100 bg-slate-50'
                                            }`}
                                        >
                                            <div className="flex flex-wrap items-center justify-between gap-2">
                                                <span className="font-semibold text-slate-900">
                                                    {m.data_formatada} · {m.descricao}
                                                </span>
                                                <div className="flex flex-wrap items-center gap-1.5">
                                                    <span className="rounded-full bg-white px-2 py-0.5 text-[10px] font-medium text-slate-600 uppercase">
                                                        {m.tipo} {m.fonte ? `(${m.fonte})` : ''}
                                                    </span>
                                                    {permiteAgenda && (
                                                        <button
                                                            type="button"
                                                            onClick={() => openAgendaFromMov(m)}
                                                            className={`rounded-lg px-2.5 py-1 text-[11px] font-semibold transition ${
                                                                ehAudiencia
                                                                    ? 'bg-rose-600 text-white hover:bg-rose-500'
                                                                    : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-100'
                                                            }`}
                                                        >
                                                            {ehAudiencia ? 'Enviar Audiência p/ Agenda' : 'Agendar'}
                                                        </button>
                                                    )}
                                                </div>
                                            </div>
                                            {m.complemento && (
                                                <p className="mt-1 whitespace-pre-wrap text-slate-600">
                                                    {m.complemento}
                                                </p>
                                            )}
                                        </div>
                                    );
                                })}
                            </div>
                        </div>

                        {/* Publicações DJEN */}
                        {(proc.publicacoes?.length ?? 0) > 0 && (
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-sm font-semibold text-slate-900">
                                    Publicações no DJEN ({proc.publicacoes.length})
                                </h3>
                                <div className="mt-3 space-y-3">
                                    {proc.publicacoes.map((pub, idx) => (
                                        <div
                                            key={pub.id || idx}
                                            className="rounded-xl border border-indigo-100 bg-indigo-50/40 p-4 text-xs"
                                        >
                                            <div className="flex flex-wrap items-center justify-between gap-2 font-semibold text-slate-900">
                                                <span>
                                                    {pub.data_formatada} · {pub.tipo_comunicacao}
                                                </span>
                                                <span className="text-slate-500">{pub.orgao}</span>
                                            </div>
                                            <p className="mt-2 whitespace-pre-wrap leading-relaxed text-slate-700">
                                                {pub.texto}
                                            </p>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        )}
                    </div>
                )}

                <TabbedModal
                    open={Boolean(agendaModal)}
                    onClose={() => setAgendaModal(null)}
                    title="Enviar Movimentação para a Agenda"
                    subtitle="Crie um compromisso vinculado diretamente a esta movimentação."
                    maxWidthClass="max-w-lg"
                    onSubmit={handleSaveAgendaMov}
                    submitLabel="Confirmar na Agenda"
                >
                    {agendaModal && (
                        <div className="space-y-3">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Título *</label>
                                <input
                                    type="text"
                                    required
                                    value={agendaModal.titulo}
                                    onChange={(e) =>
                                        setAgendaModal({ ...agendaModal, titulo: e.target.value })
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Tipo</label>
                                    <select
                                        value={agendaModal.tipo}
                                        onChange={(e) =>
                                            setAgendaModal({ ...agendaModal, tipo: e.target.value })
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                    >
                                        <option value="audiencia">Audiência</option>
                                        <option value="prazo">Prazo</option>
                                        <option value="reuniao">Reunião</option>
                                        <option value="diligencia">Diligência</option>
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Data e Hora *
                                    </label>
                                    <input
                                        type="datetime-local"
                                        required
                                        value={agendaModal.inicio_em}
                                        onChange={(e) =>
                                            setAgendaModal({ ...agendaModal, inicio_em: e.target.value })
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Local / Vara / Link
                                </label>
                                <input
                                    type="text"
                                    value={agendaModal.local_ou_link}
                                    onChange={(e) =>
                                        setAgendaModal({ ...agendaModal, local_ou_link: e.target.value })
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Descrição</label>
                                <textarea
                                    rows={3}
                                    value={agendaModal.descricao}
                                    onChange={(e) =>
                                        setAgendaModal({ ...agendaModal, descricao: e.target.value })
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                        </div>
                    )}
                </TabbedModal>
            </PortalLayout>
        </>
    );
}
