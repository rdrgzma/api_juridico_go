import { Head, Link, router, useForm } from '@inertiajs/react';
import { useState, type DragEvent, type FormEvent } from 'react';
import AdminLayout from '../../layouts/AdminLayout';
import { formatBRL, formatDateBR } from '../../lib/csrf';

interface CRMEtapa {
    id: number;
    slug: string;
    nome: string;
    cor: string;
    ordem: number;
    padrao_inicial: boolean;
    eh_convertido: boolean;
}

interface CalculoLead {
    id: number;
    cliente_id: number | null;
    uuid: string;
    numero_processo: string | null;
    data_atualizacao: string;
    indexador_codigo: string;
    total_geral: string;
    payload_requisicao: string;
    lead_nome: string | null;
    lead_email: string | null;
    lead_whatsapp: string | null;
    lead_oab: string | null;
    status_lead: string;
    origem: string;
    tags: string | null;
    observacoes_crm: string | null;
    created_at: string;
}

interface PlanoOption {
    id: number;
    slug: string;
    nome: string;
    perfil_padrao: 'api' | 'web' | 'ambos';
    valor_mensal_centavos: number;
    limite_mensal: number;
}

interface CRMTokenRow {
    id: number;
    nome: string;
    prefixo: string;
    ultimo_uso: string | null;
    revogado_em: string | null;
    created_at: string;
}

interface Props {
    calculos: CalculoLead[];
    etapas?: CRMEtapa[];
    statusFiltro: string;
    origemFiltro?: string;
    busca?: string;
    contadores?: Record<string, number>;
    planos?: PlanoOption[];
    crmTokens?: CRMTokenRow[];
    baseUrl?: string;
}

const COR_STYLES: Record<string, { header: string; pill: string; border: string }> = {
    sky: {
        header: 'bg-sky-50 border-sky-200 text-sky-950',
        pill: 'bg-sky-100 text-sky-800',
        border: 'border-sky-200',
    },
    amber: {
        header: 'bg-amber-50 border-amber-200 text-amber-950',
        pill: 'bg-amber-100 text-amber-800',
        border: 'border-amber-200',
    },
    indigo: {
        header: 'bg-indigo-50 border-indigo-200 text-indigo-950',
        pill: 'bg-indigo-100 text-indigo-800',
        border: 'border-indigo-200',
    },
    emerald: {
        header: 'bg-emerald-50 border-emerald-200 text-emerald-950',
        pill: 'bg-emerald-100 text-emerald-800',
        border: 'border-emerald-200',
    },
    rose: {
        header: 'bg-rose-50 border-rose-200 text-rose-950',
        pill: 'bg-rose-100 text-rose-800',
        border: 'border-rose-200',
    },
    purple: {
        header: 'bg-purple-50 border-purple-200 text-purple-950',
        pill: 'bg-purple-100 text-purple-800',
        border: 'border-purple-200',
    },
    slate: {
        header: 'bg-slate-100 border-slate-200 text-slate-900',
        pill: 'bg-slate-200 text-slate-800',
        border: 'border-slate-200',
    },
};

const ORIGEM_BADGE: Record<string, { label: string; cls: string }> = {
    calculadora: { label: 'Calculadora', cls: 'bg-indigo-100 text-indigo-800' },
    manual: { label: 'Manual', cls: 'bg-slate-100 text-slate-700' },
    automacao: { label: 'Automação API', cls: 'bg-purple-100 text-purple-800' },
    whatsapp: { label: 'WhatsApp', cls: 'bg-emerald-100 text-emerald-800' },
    landing_page: { label: 'Landing Page', cls: 'bg-amber-100 text-amber-800' },
};

function whatsappLink(phone: string | null, nome: string | null): string | null {
    if (!phone) return null;
    const digits = phone.replace(/\D/g, '');
    if (digits.length < 10) return null;
    const normalized = digits.startsWith('55') ? digits : `55${digits}`;
    const text = encodeURIComponent(
        `Olá ${nome || ''}, somos da equipe do Robô Jurídico. Como podemos ajudar o seu escritório hoje?`,
    );
    return `https://wa.me/${normalized}?text=${text}`;
}

export default function Leads({
    calculos,
    etapas = [],
    statusFiltro,
    origemFiltro = '',
    busca = '',
    contadores = {},
    planos = [],
    crmTokens = [],
    baseUrl = '',
}: Props) {
    const [viewMode, setViewMode] = useState<'kanban' | 'tabela'>('kanban');
    const [termo, setTermo] = useState(busca);
    const [origemSel, setOrigemSel] = useState(origemFiltro);

    // Drag & Drop Kanban
    const [draggingId, setDraggingId] = useState<number | null>(null);
    const [dragOverSlug, setDragOverSlug] = useState<string | null>(null);

    // Modais
    const [modalNovo, setModalNovo] = useState(false);
    const [editandoLead, setEditandoLead] = useState<CalculoLead | null>(null);
    const [convertendoLead, setConvertendoLead] = useState<CalculoLead | null>(null);
    const [modalAutomacao, setModalAutomacao] = useState(false);
    const [modalFluxos, setModalFluxos] = useState(false);

    // Gestão de etapas/fluxos
    const [editEtapaId, setEditEtapaId] = useState<number | null>(null);
    const etapaForm = useForm({
        nome: '',
        slug: '',
        cor: 'indigo',
        ordem: etapas.length + 1,
        padrao_inicial: false,
        eh_convertido: false,
    });

    // Conversão state
    const [convPlano, setConvPlano] = useState(planos[0]?.slug ?? 'basico');
    const [convPerfil, setConvPerfil] = useState<'api' | 'web' | 'ambos'>(
        planos[0]?.perfil_padrao ?? 'ambos',
    );
    const [converting, setConverting] = useState(false);

    // Token CRM state
    const [nomeToken, setNomeToken] = useState('');
    const [criandoToken, setCriandoToken] = useState(false);
    const [copiadoSnippet, setCopiadoSnippet] = useState(false);

    const etapaInicialSlug = etapas.find((e) => e.padrao_inicial)?.slug ?? etapas[0]?.slug ?? 'novo';

    const novoForm = useForm({
        nome: '',
        email: '',
        whatsapp: '',
        oab: '',
        numero_processo: '',
        status_lead: etapaInicialSlug,
        origem: 'manual',
        tags: '',
        valor_estimado: '',
        observacoes_crm: '',
    });

    const editForm = useForm({
        nome: '',
        email: '',
        whatsapp: '',
        oab: '',
        numero_processo: '',
        status_lead: etapaInicialSlug,
        origem: 'manual',
        tags: '',
        observacoes_crm: '',
    });

    function aplicarFiltros(novoStatus = statusFiltro, novaOrigem = origemSel, novaBusca = termo) {
        router.get(
            '/admin/leads',
            {
                status: novoStatus || undefined,
                origem: novaOrigem || undefined,
                q: novaBusca || undefined,
            },
            { preserveState: true },
        );
    }

    function handleBuscar(e: FormEvent) {
        e.preventDefault();
        aplicarFiltros(statusFiltro, origemSel, termo);
    }

    function handleMoveLead(c: CalculoLead, novoStatus: string) {
        if (c.status_lead === novoStatus) return;
        router.put(
            `/admin/leads/${c.id}`,
            {
                status_lead: novoStatus,
                observacoes_crm: c.observacoes_crm ?? '',
            },
            { preserveScroll: true },
        );
    }

    function handleDragStart(e: DragEvent, leadId: number) {
        setDraggingId(leadId);
        e.dataTransfer.setData('text/plain', String(leadId));
        e.dataTransfer.effectAllowed = 'move';
    }

    function handleDrop(e: DragEvent, etapaSlug: string) {
        e.preventDefault();
        const raw = e.dataTransfer.getData('text/plain');
        const id = Number(raw || draggingId);
        setDraggingId(null);
        setDragOverSlug(null);
        const lead = calculos.find((c) => c.id === id);
        if (lead) {
            handleMoveLead(lead, etapaSlug);
        }
    }

    function abrirNovoLead(statusPadrao?: string) {
        novoForm.setData({
            nome: '',
            email: '',
            whatsapp: '',
            oab: '',
            numero_processo: '',
            status_lead: statusPadrao || etapaInicialSlug,
            origem: 'manual',
            tags: '',
            valor_estimado: '',
            observacoes_crm: '',
        });
        setModalNovo(true);
    }

    function handleCriarLead(e: FormEvent) {
        e.preventDefault();
        novoForm.post('/admin/leads', {
            onSuccess: () => setModalNovo(false),
        });
    }

    function abrirEditarLead(c: CalculoLead) {
        setEditandoLead(c);
        editForm.setData({
            nome: c.lead_nome ?? '',
            email: c.lead_email ?? '',
            whatsapp: c.lead_whatsapp ?? '',
            oab: c.lead_oab ?? '',
            numero_processo: c.numero_processo ?? '',
            status_lead: c.status_lead,
            origem: c.origem || 'calculadora',
            tags: c.tags ?? '',
            observacoes_crm: c.observacoes_crm ?? '',
        });
    }

    function handleSalvarEdicao(e: FormEvent) {
        e.preventDefault();
        if (!editandoLead) return;
        editForm.put(`/admin/leads/${editandoLead.id}`, {
            onSuccess: () => setEditandoLead(null),
        });
    }

    function abrirConverter(c: CalculoLead) {
        setConvertendoLead(c);
        const defaultPlano = planos[0];
        setConvPlano(defaultPlano?.slug ?? 'basico');
        setConvPerfil(defaultPlano?.perfil_padrao ?? 'ambos');
    }

    function handleConfirmarConversao(e: FormEvent) {
        e.preventDefault();
        if (!convertendoLead) return;
        setConverting(true);
        router.post(
            `/admin/leads/${convertendoLead.id}/converter`,
            { plano: convPlano, perfil: convPerfil },
            {
                onFinish: () => setConverting(false),
                onSuccess: () => setConvertendoLead(null),
            },
        );
    }

    function handleExcluir(c: CalculoLead) {
        if (!window.confirm(`Excluir o lead "${c.lead_nome || c.lead_email || `#${c.id}`}" do CRM?`)) {
            return;
        }
        router.delete(`/admin/leads/${c.id}`, { preserveScroll: true });
    }

    // Fluxos / Etapas Kanban
    function resetEtapaForm() {
        setEditEtapaId(null);
        etapaForm.setData({
            nome: '',
            slug: '',
            cor: 'indigo',
            ordem: etapas.length + 1,
            padrao_inicial: false,
            eh_convertido: false,
        });
    }

    function iniciarEdicaoEtapa(et: CRMEtapa) {
        setEditEtapaId(et.id);
        etapaForm.setData({
            nome: et.nome,
            slug: et.slug,
            cor: et.cor || 'slate',
            ordem: et.ordem,
            padrao_inicial: et.padrao_inicial,
            eh_convertido: et.eh_convertido,
        });
    }

    function handleSalvarEtapa(e: FormEvent) {
        e.preventDefault();
        if (editEtapaId) {
            etapaForm.put(`/admin/leads/etapas/${editEtapaId}`, {
                preserveScroll: true,
                onSuccess: () => resetEtapaForm(),
            });
        } else {
            etapaForm.post('/admin/leads/etapas', {
                preserveScroll: true,
                onSuccess: () => resetEtapaForm(),
            });
        }
    }

    function handleExcluirEtapa(et: CRMEtapa) {
        if (
            !window.confirm(
                `Remover a etapa "${et.nome}"? Leads nesta coluna serão movidos automaticamente para outra etapa ativa.`,
            )
        ) {
            return;
        }
        router.delete(`/admin/leads/etapas/${et.id}`, { preserveScroll: true });
    }

    function handleCriarToken(e: FormEvent) {
        e.preventDefault();
        setCriandoToken(true);
        router.post(
            '/admin/leads/tokens',
            { nome: nomeToken || 'Automação n8n / Make' },
            {
                onFinish: () => setCriandoToken(false),
                onSuccess: () => setNomeToken(''),
            },
        );
    }

    function handleRevogarToken(t: CRMTokenRow) {
        if (!window.confirm(`Revogar o token "${t.nome}" (${t.prefixo}...)?`)) return;
        router.delete(`/admin/leads/tokens/${t.id}`);
    }

    const originUrl =
        baseUrl || (typeof window !== 'undefined' ? window.location.origin : 'https://apijuridicogo.test');
    const curlExample = `curl -X POST "${originUrl}/v1/crm/leads" \\
  -H "Content-Type: application/json" \\
  -H "X-CRM-Token: SEU_TOKEN_RJ_CRM" \\
  -d '{
    "nome": "Dra. Maria Silva",
    "email": "maria@advocacia.com.br",
    "whatsapp": "11999998888",
    "oab": "OAB/SP 123456",
    "status_lead": "${etapaInicialSlug}",
    "origem": "automacao",
    "tags": "n8n,instagram",
    "deduplicar_email": true
  }'`;

    async function copiarCurl() {
        await navigator.clipboard.writeText(curlExample);
        setCopiadoSnippet(true);
        setTimeout(() => setCopiadoSnippet(false), 2000);
    }

    const exportHref = `/admin/leads/exportar?status=${encodeURIComponent(statusFiltro)}&origem=${encodeURIComponent(origemSel)}&q=${encodeURIComponent(termo)}`;

    const etapaSlugs = new Set(etapas.map((e) => e.slug));

    return (
        <>
            <Head title="CRM Kanban & Leads — Painel Admin" />

            <AdminLayout
                title="CRM Kanban, Fluxos & Automações"
                subtitle="Arraste leads entre etapas do funil, personalize as colunas do Kanban e integre automações via API."
            >
                {/* Barra de filtros, visão e botões de gestão */}
                <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
                    <form onSubmit={handleBuscar} className="flex flex-wrap items-center gap-2">
                        <div className="flex rounded-xl border border-slate-200 bg-white p-1">
                            <button
                                type="button"
                                onClick={() => setViewMode('kanban')}
                                className={`rounded-lg px-3 py-1.5 text-xs font-semibold transition ${
                                    viewMode === 'kanban'
                                        ? 'bg-slate-900 text-white'
                                        : 'text-slate-600 hover:bg-slate-100'
                                }`}
                            >
                                Kanban
                            </button>
                            <button
                                type="button"
                                onClick={() => setViewMode('tabela')}
                                className={`rounded-lg px-3 py-1.5 text-xs font-semibold transition ${
                                    viewMode === 'tabela'
                                        ? 'bg-slate-900 text-white'
                                        : 'text-slate-600 hover:bg-slate-100'
                                }`}
                            >
                                Lista ({contadores.todos ?? calculos.length})
                            </button>
                        </div>

                        <input
                            type="text"
                            value={termo}
                            onChange={(e) => setTermo(e.target.value)}
                            placeholder="Buscar nome, e-mail, WhatsApp, tags..."
                            className="w-56 rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                        />
                        <select
                            value={origemSel}
                            onChange={(e) => {
                                setOrigemSel(e.target.value);
                                aplicarFiltros(statusFiltro, e.target.value, termo);
                            }}
                            className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                        >
                            <option value="">Todas origens</option>
                            <option value="calculadora">Calculadora</option>
                            <option value="manual">Manual</option>
                            <option value="automacao">Automação API</option>
                            <option value="whatsapp">WhatsApp</option>
                            <option value="landing_page">Landing Page</option>
                        </select>
                        <button
                            type="submit"
                            className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            Filtrar
                        </button>
                    </form>

                    <div className="flex flex-wrap items-center gap-2">
                        <button
                            type="button"
                            onClick={() => {
                                resetEtapaForm();
                                setModalFluxos(true);
                            }}
                            className="rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs font-semibold text-slate-800 hover:bg-slate-50"
                        >
                            Gerenciar Fluxos ({etapas.length})
                        </button>
                        <button
                            type="button"
                            onClick={() => setModalAutomacao(true)}
                            className="rounded-xl border border-indigo-200 bg-indigo-50 px-3.5 py-2 text-xs font-semibold text-indigo-800 hover:bg-indigo-100"
                        >
                            Automações API
                        </button>
                        <a
                            href={exportHref}
                            className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            CSV
                        </a>
                        <button
                            type="button"
                            onClick={() => abrirNovoLead()}
                            className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                        >
                            + Novo Lead
                        </button>
                    </div>
                </div>

                {/* VISÃO KANBAN */}
                {viewMode === 'kanban' && (
                    <div className="flex gap-4 overflow-x-auto pb-4">
                        {etapas.map((etapa, colIndex) => {
                            const style = COR_STYLES[etapa.cor] ?? COR_STYLES.slate;
                            const cards = calculos.filter((c) => {
                                if (c.status_lead === etapa.slug) return true;
                                // Fallback: leads com status legado fora das etapas atuais vão para a 1ª coluna
                                return colIndex === 0 && !etapaSlugs.has(c.status_lead);
                            });
                            const somaValor = cards.reduce(
                                (acc, item) => acc + (Number.parseFloat(item.total_geral) || 0),
                                0,
                            );
                            const prevEtapa = colIndex > 0 ? etapas[colIndex - 1] : null;
                            const nextEtapa = colIndex < etapas.length - 1 ? etapas[colIndex + 1] : null;

                            return (
                                <div
                                    key={etapa.id}
                                    onDragOver={(e) => {
                                        e.preventDefault();
                                        setDragOverSlug(etapa.slug);
                                    }}
                                    onDragLeave={() => {
                                        if (dragOverSlug === etapa.slug) setDragOverSlug(null);
                                    }}
                                    onDrop={(e) => handleDrop(e, etapa.slug)}
                                    className={`flex w-80 shrink-0 flex-col rounded-2xl border bg-slate-100/70 transition ${
                                        dragOverSlug === etapa.slug
                                            ? 'border-indigo-500 ring-2 ring-indigo-300'
                                            : 'border-slate-200'
                                    }`}
                                >
                                    {/* Cabeçalho da coluna */}
                                    <div
                                        className={`flex items-center justify-between rounded-t-2xl border-b px-3.5 py-3 ${style.header}`}
                                    >
                                        <div>
                                            <div className="flex items-center gap-2">
                                                <h2 className="text-xs font-bold">{etapa.nome}</h2>
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[10px] font-bold ${style.pill}`}
                                                >
                                                    {cards.length}
                                                </span>
                                            </div>
                                            {somaValor > 0 && (
                                                <p className="mt-0.5 text-[10px] opacity-75">
                                                    {formatBRL(somaValor)}
                                                </p>
                                            )}
                                        </div>
                                        <button
                                            type="button"
                                            title={`Adicionar lead em ${etapa.nome}`}
                                            onClick={() => abrirNovoLead(etapa.slug)}
                                            className="rounded-lg bg-white/70 px-2 py-1 text-[11px] font-bold hover:bg-white"
                                        >
                                            +
                                        </button>
                                    </div>

                                    {/* Cards */}
                                    <div className="flex min-h-[340px] flex-1 flex-col gap-2.5 p-2.5">
                                        {cards.length === 0 ? (
                                            <div className="flex flex-1 items-center justify-center rounded-xl border border-dashed border-slate-300 p-4 text-center text-[11px] text-slate-400">
                                                Arraste um lead para cá
                                            </div>
                                        ) : (
                                            cards.map((c) => {
                                                const wa = whatsappLink(c.lead_whatsapp, c.lead_nome);
                                                const orig = ORIGEM_BADGE[c.origem || 'calculadora'] ?? {
                                                    label: c.origem || 'CRM',
                                                    cls: 'bg-slate-100 text-slate-700',
                                                };
                                                const temLaudo =
                                                    Boolean(c.payload_requisicao) &&
                                                    c.payload_requisicao !== '{}' &&
                                                    c.indexador_codigo !== 'CRM';

                                                return (
                                                    <div
                                                        key={c.id}
                                                        draggable
                                                        onDragStart={(e) => handleDragStart(e, c.id)}
                                                        onDragEnd={() => {
                                                            setDraggingId(null);
                                                            setDragOverSlug(null);
                                                        }}
                                                        className={`cursor-grab rounded-xl border border-slate-200 bg-white p-3 shadow-xs transition active:cursor-grabbing ${
                                                            draggingId === c.id ? 'opacity-50' : 'hover:border-indigo-300'
                                                        }`}
                                                    >
                                                        <div className="flex items-start justify-between gap-2">
                                                            <div className="min-w-0">
                                                                <p className="truncate text-xs font-bold text-slate-900">
                                                                    {c.lead_nome || 'Sem nome'}
                                                                </p>
                                                                <p className="truncate text-[11px] text-slate-500">
                                                                    {c.lead_email || 'Sem e-mail'}
                                                                </p>
                                                            </div>
                                                            <span
                                                                className={`shrink-0 rounded-full px-2 py-0.5 text-[9px] font-semibold ${orig.cls}`}
                                                            >
                                                                {orig.label}
                                                            </span>
                                                        </div>

                                                        {(c.lead_whatsapp || c.lead_oab) && (
                                                            <p className="mt-1.5 text-[11px] text-slate-600">
                                                                {c.lead_whatsapp}
                                                                {c.lead_whatsapp && c.lead_oab ? ' · ' : ''}
                                                                {c.lead_oab}
                                                            </p>
                                                        )}

                                                        {Number(c.total_geral) > 0 && (
                                                            <p className="mt-1.5 text-xs font-bold text-emerald-700">
                                                                {formatBRL(c.total_geral)}
                                                            </p>
                                                        )}

                                                        {c.tags && (
                                                            <div className="mt-1.5 flex flex-wrap gap-1">
                                                                {c.tags.split(',').map((t, i) => (
                                                                    <span
                                                                        key={i}
                                                                        className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600"
                                                                    >
                                                                        {t.trim()}
                                                                    </span>
                                                                ))}
                                                            </div>
                                                        )}

                                                        {c.observacoes_crm && (
                                                            <p className="mt-1.5 line-clamp-2 rounded-lg bg-amber-50/70 px-2 py-1 text-[10px] text-amber-900">
                                                                {c.observacoes_crm}
                                                            </p>
                                                        )}

                                                        <div className="mt-2.5 flex flex-wrap items-center justify-between gap-1 border-t border-slate-100 pt-2">
                                                            <div className="flex items-center gap-1">
                                                                {prevEtapa && (
                                                                    <button
                                                                        type="button"
                                                                        title={`Mover para ${prevEtapa.nome}`}
                                                                        onClick={() => handleMoveLead(c, prevEtapa.slug)}
                                                                        className="rounded border border-slate-200 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 hover:bg-slate-100"
                                                                    >
                                                                        ←
                                                                    </button>
                                                                )}
                                                                {nextEtapa && (
                                                                    <button
                                                                        type="button"
                                                                        title={`Mover para ${nextEtapa.nome}`}
                                                                        onClick={() => handleMoveLead(c, nextEtapa.slug)}
                                                                        className="rounded border border-slate-200 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 hover:bg-slate-100"
                                                                    >
                                                                        →
                                                                    </button>
                                                                )}
                                                            </div>

                                                            <div className="flex flex-wrap items-center gap-1">
                                                                <button
                                                                    type="button"
                                                                    onClick={() => abrirEditarLead(c)}
                                                                    className="rounded border border-slate-200 px-1.5 py-0.5 text-[10px] font-medium text-slate-700 hover:bg-slate-50"
                                                                >
                                                                    Editar
                                                                </button>
                                                                {wa && (
                                                                    <a
                                                                        href={wa}
                                                                        target="_blank"
                                                                        rel="noreferrer"
                                                                        className="rounded bg-emerald-600 px-1.5 py-0.5 text-[10px] font-semibold text-white hover:bg-emerald-500"
                                                                    >
                                                                        WA
                                                                    </a>
                                                                )}
                                                                {!etapa.eh_convertido && c.lead_email && (
                                                                    <button
                                                                        type="button"
                                                                        onClick={() => abrirConverter(c)}
                                                                        className="rounded bg-indigo-600 px-1.5 py-0.5 text-[10px] font-semibold text-white hover:bg-indigo-500"
                                                                    >
                                                                        Converter
                                                                    </button>
                                                                )}
                                                                {temLaudo && (
                                                                    <Link
                                                                        href={`/laudo/${c.uuid}/imprimir`}
                                                                        className="rounded border border-slate-200 px-1.5 py-0.5 text-[10px] font-medium text-slate-700 hover:bg-slate-50"
                                                                    >
                                                                        Laudo
                                                                    </Link>
                                                                )}
                                                                <button
                                                                    type="button"
                                                                    onClick={() => handleExcluir(c)}
                                                                    className="rounded border border-rose-200 px-1.5 py-0.5 text-[10px] font-medium text-rose-700 hover:bg-rose-50"
                                                                >
                                                                    ✕
                                                                </button>
                                                            </div>
                                                        </div>
                                                    </div>
                                                );
                                            })
                                        )}
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                )}

                {/* VISÃO TABELA */}
                {viewMode === 'tabela' && (
                    <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                        <div className="overflow-x-auto">
                            <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                                <thead className="bg-slate-50 text-slate-600">
                                    <tr>
                                        <th className="px-4 py-3 font-semibold">Lead / Contato</th>
                                        <th className="px-4 py-3 font-semibold">Origem / Processo</th>
                                        <th className="px-4 py-3 text-right font-semibold">Valor</th>
                                        <th className="px-4 py-3 font-semibold">Etapa do Fluxo</th>
                                        <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {calculos.length === 0 ? (
                                        <tr>
                                            <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                                Nenhum lead encontrado.
                                            </td>
                                        </tr>
                                    ) : (
                                        calculos.map((c) => {
                                            const wa = whatsappLink(c.lead_whatsapp, c.lead_nome);
                                            const temLaudo =
                                                Boolean(c.payload_requisicao) &&
                                                c.payload_requisicao !== '{}' &&
                                                c.indexador_codigo !== 'CRM';
                                            return (
                                                <tr key={c.id}>
                                                    <td className="px-4 py-3">
                                                        <p className="font-semibold text-slate-900">
                                                            {c.lead_nome || 'Sem nome'}
                                                        </p>
                                                        <p className="text-[11px] text-slate-500">
                                                            {c.lead_email || '—'} {c.lead_oab ? `· ${c.lead_oab}` : ''}
                                                        </p>
                                                    </td>
                                                    <td className="px-4 py-3">
                                                        <p className="font-medium text-slate-800">
                                                            {c.numero_processo || c.origem || 'CRM'}
                                                        </p>
                                                        <p className="text-[10px] text-slate-400">
                                                            {formatDateBR(c.created_at)}
                                                        </p>
                                                    </td>
                                                    <td className="px-4 py-3 text-right font-semibold text-slate-900">
                                                        {Number(c.total_geral) > 0 ? formatBRL(c.total_geral) : '—'}
                                                    </td>
                                                    <td className="px-4 py-3">
                                                        <select
                                                            value={c.status_lead}
                                                            onChange={(e) => handleMoveLead(c, e.target.value)}
                                                            className="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs"
                                                        >
                                                            {etapas.map((et) => (
                                                                <option key={et.slug} value={et.slug}>
                                                                    {et.nome}
                                                                </option>
                                                            ))}
                                                        </select>
                                                    </td>
                                                    <td className="px-4 py-3 text-right">
                                                        <div className="flex flex-wrap justify-end gap-1.5">
                                                            <button
                                                                type="button"
                                                                onClick={() => abrirEditarLead(c)}
                                                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                            >
                                                                Editar
                                                            </button>
                                                            {wa && (
                                                                <a
                                                                    href={wa}
                                                                    target="_blank"
                                                                    rel="noreferrer"
                                                                    className="rounded-lg bg-emerald-600 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-emerald-500"
                                                                >
                                                                    WhatsApp
                                                                </a>
                                                            )}
                                                            {c.lead_email && c.status_lead !== 'convertido' && (
                                                                <button
                                                                    type="button"
                                                                    onClick={() => abrirConverter(c)}
                                                                    className="rounded-lg bg-indigo-600 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-indigo-500"
                                                                >
                                                                    Converter
                                                                </button>
                                                            )}
                                                            {temLaudo && (
                                                                <Link
                                                                    href={`/laudo/${c.uuid}/imprimir`}
                                                                    className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700"
                                                                >
                                                                    Laudo A4
                                                                </Link>
                                                            )}
                                                            <button
                                                                type="button"
                                                                onClick={() => handleExcluir(c)}
                                                                className="rounded-lg border border-rose-200 px-2.5 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                                            >
                                                                Excluir
                                                            </button>
                                                        </div>
                                                    </td>
                                                </tr>
                                            );
                                        })
                                    )}
                                </tbody>
                            </table>
                        </div>
                    </div>
                )}

                {/* Modal Gerenciar Fluxos / Etapas do Kanban */}
                {modalFluxos && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <div className="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-2xl bg-white p-6 shadow-xl">
                            <div className="flex items-center justify-between">
                                <div>
                                    <h2 className="text-base font-semibold text-slate-900">
                                        Gerenciar Fluxos & Etapas do Kanban
                                    </h2>
                                    <p className="text-xs text-slate-500">
                                        Adicione, renomeie, reordene ou remova colunas do funil CRM.
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => setModalFluxos(false)}
                                    className="text-slate-400 hover:text-slate-700"
                                >
                                    ✕
                                </button>
                            </div>

                            <form
                                onSubmit={handleSalvarEtapa}
                                className="mt-4 grid grid-cols-1 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 sm:grid-cols-12"
                            >
                                <div className="sm:col-span-5">
                                    <label className="block text-[11px] font-medium text-slate-700">
                                        Nome da Etapa *
                                    </label>
                                    <input
                                        type="text"
                                        required
                                        value={etapaForm.data.nome}
                                        onChange={(e) => etapaForm.setData('nome', e.target.value)}
                                        placeholder="Ex: Proposta Enviada"
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs"
                                    />
                                </div>
                                <div className="sm:col-span-3">
                                    <label className="block text-[11px] font-medium text-slate-700">Cor</label>
                                    <select
                                        value={etapaForm.data.cor}
                                        onChange={(e) => etapaForm.setData('cor', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                    >
                                        <option value="sky">Azul Claro</option>
                                        <option value="indigo">Índigo</option>
                                        <option value="amber">Âmbar</option>
                                        <option value="emerald">Esmeralda</option>
                                        <option value="purple">Roxo</option>
                                        <option value="rose">Vermelho</option>
                                        <option value="slate">Cinza</option>
                                    </select>
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-[11px] font-medium text-slate-700">Ordem</label>
                                    <input
                                        type="number"
                                        min={1}
                                        value={etapaForm.data.ordem}
                                        onChange={(e) => etapaForm.setData('ordem', Number(e.target.value))}
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                    />
                                </div>
                                <div className="flex items-end gap-1 sm:col-span-2">
                                    <button
                                        type="submit"
                                        disabled={etapaForm.processing}
                                        className="w-full rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
                                    >
                                        {editEtapaId ? 'Salvar' : '+ Criar'}
                                    </button>
                                </div>
                                <div className="flex flex-wrap items-center gap-4 text-[11px] text-slate-700 sm:col-span-12">
                                    <label className="flex items-center gap-1.5">
                                        <input
                                            type="checkbox"
                                            checked={etapaForm.data.padrao_inicial}
                                            onChange={(e) =>
                                                etapaForm.setData('padrao_inicial', e.target.checked)
                                            }
                                            className="rounded border-slate-300"
                                        />
                                        Etapa inicial padrão de novos leads
                                    </label>
                                    <label className="flex items-center gap-1.5">
                                        <input
                                            type="checkbox"
                                            checked={etapaForm.data.eh_convertido}
                                            onChange={(e) =>
                                                etapaForm.setData('eh_convertido', e.target.checked)
                                            }
                                            className="rounded border-slate-300"
                                        />
                                        Marca lead como convertido/ganho
                                    </label>
                                    {editEtapaId && (
                                        <button
                                            type="button"
                                            onClick={resetEtapaForm}
                                            className="text-indigo-600 hover:underline"
                                        >
                                            Cancelar edição
                                        </button>
                                    )}
                                </div>
                            </form>

                            <ul className="mt-4 divide-y divide-slate-100 rounded-xl border border-slate-200 text-xs">
                                {etapas.map((et) => {
                                    const st = COR_STYLES[et.cor] ?? COR_STYLES.slate;
                                    return (
                                        <li
                                            key={et.id}
                                            className="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5"
                                        >
                                            <div className="flex items-center gap-2">
                                                <span className="font-mono text-[11px] text-slate-400">
                                                    #{et.ordem}
                                                </span>
                                                <span className={`rounded-full px-2.5 py-0.5 font-semibold ${st.pill}`}>
                                                    {et.nome}
                                                </span>
                                                <span className="font-mono text-[10px] text-slate-400">
                                                    ({et.slug})
                                                </span>
                                                {et.padrao_inicial && (
                                                    <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600">
                                                        Inicial
                                                    </span>
                                                )}
                                                <span className="text-[11px] text-slate-500">
                                                    · {contadores[et.slug] ?? 0} lead(s)
                                                </span>
                                            </div>
                                            <div className="flex items-center gap-1.5">
                                                <button
                                                    type="button"
                                                    onClick={() => iniciarEdicaoEtapa(et)}
                                                    className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                >
                                                    Editar
                                                </button>
                                                <button
                                                    type="button"
                                                    disabled={etapas.length <= 1}
                                                    onClick={() => handleExcluirEtapa(et)}
                                                    className="rounded-lg border border-rose-200 px-2.5 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50 disabled:opacity-40"
                                                >
                                                    Remover
                                                </button>
                                            </div>
                                        </li>
                                    );
                                })}
                            </ul>
                        </div>
                    </div>
                )}

                {/* Modal + Novo Lead Manual */}
                {modalNovo && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <div className="w-full max-w-lg rounded-2xl bg-white p-6 shadow-xl">
                            <div className="flex items-center justify-between">
                                <h2 className="text-base font-semibold text-slate-900">Cadastrar Novo Lead no CRM</h2>
                                <button
                                    type="button"
                                    onClick={() => setModalNovo(false)}
                                    className="text-slate-400 hover:text-slate-700"
                                >
                                    ✕
                                </button>
                            </div>

                            <form onSubmit={handleCriarLead} className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">Nome *</label>
                                    <input
                                        type="text"
                                        required
                                        value={novoForm.data.nome}
                                        onChange={(e) => novoForm.setData('nome', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">E-mail</label>
                                    <input
                                        type="email"
                                        value={novoForm.data.email}
                                        onChange={(e) => novoForm.setData('email', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">WhatsApp</label>
                                    <input
                                        type="text"
                                        value={novoForm.data.whatsapp}
                                        onChange={(e) => novoForm.setData('whatsapp', e.target.value)}
                                        placeholder="(11) 99999-8888"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">OAB</label>
                                    <input
                                        type="text"
                                        value={novoForm.data.oab}
                                        onChange={(e) => novoForm.setData('oab', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Etapa Kanban</label>
                                    <select
                                        value={novoForm.data.status_lead}
                                        onChange={(e) => novoForm.setData('status_lead', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        {etapas.map((et) => (
                                            <option key={et.slug} value={et.slug}>
                                                {et.nome}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Origem</label>
                                    <select
                                        value={novoForm.data.origem}
                                        onChange={(e) => novoForm.setData('origem', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="manual">Manual</option>
                                        <option value="whatsapp">WhatsApp</option>
                                        <option value="landing_page">Landing Page</option>
                                        <option value="automacao">Automação</option>
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Tags</label>
                                    <input
                                        type="text"
                                        value={novoForm.data.tags}
                                        onChange={(e) => novoForm.setData('tags', e.target.value)}
                                        placeholder="indicacao, plano-web"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">Observações CRM</label>
                                    <textarea
                                        rows={3}
                                        value={novoForm.data.observacoes_crm}
                                        onChange={(e) => novoForm.setData('observacoes_crm', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div className="mt-2 flex justify-end gap-2 sm:col-span-2">
                                    <button
                                        type="button"
                                        onClick={() => setModalNovo(false)}
                                        className="rounded-xl border border-slate-300 px-4 py-2 text-xs font-medium text-slate-700"
                                    >
                                        Cancelar
                                    </button>
                                    <button
                                        type="submit"
                                        disabled={novoForm.processing}
                                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                                    >
                                        Cadastrar Lead
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                )}

                {/* Modal Editar Lead */}
                {editandoLead && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <div className="w-full max-w-lg rounded-2xl bg-white p-6 shadow-xl">
                            <div className="flex items-center justify-between">
                                <h2 className="text-base font-semibold text-slate-900">
                                    Editar Lead #{editandoLead.id}
                                </h2>
                                <button
                                    type="button"
                                    onClick={() => setEditandoLead(null)}
                                    className="text-slate-400 hover:text-slate-700"
                                >
                                    ✕
                                </button>
                            </div>

                            <form onSubmit={handleSalvarEdicao} className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">Nome</label>
                                    <input
                                        type="text"
                                        value={editForm.data.nome}
                                        onChange={(e) => editForm.setData('nome', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">E-mail</label>
                                    <input
                                        type="email"
                                        value={editForm.data.email}
                                        onChange={(e) => editForm.setData('email', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">WhatsApp</label>
                                    <input
                                        type="text"
                                        value={editForm.data.whatsapp}
                                        onChange={(e) => editForm.setData('whatsapp', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Etapa Kanban</label>
                                    <select
                                        value={editForm.data.status_lead}
                                        onChange={(e) => editForm.setData('status_lead', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        {etapas.map((et) => (
                                            <option key={et.slug} value={et.slug}>
                                                {et.nome}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Tags</label>
                                    <input
                                        type="text"
                                        value={editForm.data.tags}
                                        onChange={(e) => editForm.setData('tags', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Observações CRM
                                    </label>
                                    <textarea
                                        rows={4}
                                        value={editForm.data.observacoes_crm}
                                        onChange={(e) => editForm.setData('observacoes_crm', e.target.value)}
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div className="mt-2 flex justify-end gap-2 sm:col-span-2">
                                    <button
                                        type="button"
                                        onClick={() => setEditandoLead(null)}
                                        className="rounded-xl border border-slate-300 px-4 py-2 text-xs font-medium text-slate-700"
                                    >
                                        Cancelar
                                    </button>
                                    <button
                                        type="submit"
                                        disabled={editForm.processing}
                                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                                    >
                                        Salvar Alterações
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                )}

                {/* Modal Converter em Cliente */}
                {convertendoLead && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
                            <h2 className="text-base font-semibold text-slate-900">Converter Lead em Cliente</h2>
                            <p className="mt-1 text-xs text-slate-500">
                                <strong>{convertendoLead.lead_nome || convertendoLead.lead_email}</strong> (
                                {convertendoLead.lead_email})
                            </p>

                            <form onSubmit={handleConfirmarConversao} className="mt-4 space-y-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Plano Inicial</label>
                                    <select
                                        value={convPlano}
                                        onChange={(e) => {
                                            setConvPlano(e.target.value);
                                            const pl = planos.find((p) => p.slug === e.target.value);
                                            if (pl) setConvPerfil(pl.perfil_padrao);
                                        }}
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        {planos.map((p) => (
                                            <option key={p.slug} value={p.slug}>
                                                {p.nome} ({formatBRL(p.valor_mensal_centavos / 100)}/mês)
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Perfil de Acesso
                                    </label>
                                    <select
                                        value={convPerfil}
                                        onChange={(e) =>
                                            setConvPerfil(e.target.value as 'api' | 'web' | 'ambos')
                                        }
                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="web">Cliente Web</option>
                                        <option value="api">Somente API</option>
                                        <option value="ambos">Web + API</option>
                                    </select>
                                </div>
                                <div className="mt-4 flex justify-end gap-2">
                                    <button
                                        type="button"
                                        onClick={() => setConvertendoLead(null)}
                                        className="rounded-xl border border-slate-300 px-4 py-2 text-xs font-medium text-slate-700"
                                    >
                                        Cancelar
                                    </button>
                                    <button
                                        type="submit"
                                        disabled={converting}
                                        className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                                    >
                                        {converting ? 'Convertendo...' : 'Confirmar Conversão'}
                                    </button>
                                </div>
                            </form>
                        </div>
                    </div>
                )}

                {/* Modal Automações CRM & Tokens API */}
                {modalAutomacao && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <div className="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-2xl bg-white p-6 shadow-xl">
                            <div className="flex items-center justify-between">
                                <div>
                                    <h2 className="text-base font-semibold text-slate-900">
                                        API de Automações do CRM (n8n / Make / Zapier)
                                    </h2>
                                    <p className="text-xs text-slate-500">
                                        Envie o token <code>rj_crm_*</code> no cabeçalho <code>X-CRM-Token</code>.
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => setModalAutomacao(false)}
                                    className="text-slate-400 hover:text-slate-700"
                                >
                                    ✕
                                </button>
                            </div>

                            <form onSubmit={handleCriarToken} className="mt-4 flex flex-wrap gap-2">
                                <input
                                    type="text"
                                    value={nomeToken}
                                    onChange={(e) => setNomeToken(e.target.value)}
                                    placeholder="Nome da integração (ex: n8n WhatsApp)"
                                    className="flex-1 rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                                <button
                                    type="submit"
                                    disabled={criandoToken}
                                    className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500"
                                >
                                    {criandoToken ? 'Gerando...' : '+ Gerar Token CRM'}
                                </button>
                            </form>

                            <div className="mt-4 rounded-xl border border-slate-200">
                                <div className="border-b border-slate-100 bg-slate-50 px-3 py-2 text-[11px] font-semibold text-slate-600">
                                    Tokens de Automação ({crmTokens.length})
                                </div>
                                {crmTokens.length === 0 ? (
                                    <p className="p-3 text-xs text-slate-500">Nenhum token emitido ainda.</p>
                                ) : (
                                    <ul className="divide-y divide-slate-100 text-xs">
                                        {crmTokens.map((t) => (
                                            <li key={t.id} className="flex items-center justify-between gap-2 px-3 py-2">
                                                <div>
                                                    <span className="font-semibold text-slate-900">{t.nome}</span>
                                                    <span className="ml-2 font-mono text-[11px] text-slate-500">
                                                        {t.prefixo}...
                                                    </span>
                                                    {t.revogado_em && (
                                                        <span className="ml-2 rounded-full bg-rose-100 px-2 py-0.5 text-[10px] font-semibold text-rose-700">
                                                            Revogado
                                                        </span>
                                                    )}
                                                </div>
                                                {!t.revogado_em && (
                                                    <button
                                                        type="button"
                                                        onClick={() => handleRevogarToken(t)}
                                                        className="rounded-lg border border-rose-200 px-2.5 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                                    >
                                                        Revogar
                                                    </button>
                                                )}
                                            </li>
                                        ))}
                                    </ul>
                                )}
                            </div>

                            <div className="mt-4 space-y-1.5 font-mono text-[11px] text-slate-700">
                                <div className="rounded-lg bg-slate-50 px-3 py-1.5">
                                    <strong className="text-emerald-700">POST</strong> {originUrl}/v1/crm/leads
                                </div>
                                <div className="rounded-lg bg-slate-50 px-3 py-1.5">
                                    <strong className="text-sky-700">GET</strong> {originUrl}/v1/crm/leads ·{' '}
                                    {originUrl}/v1/crm/etapas · {originUrl}/v1/crm/planos
                                </div>
                                <div className="rounded-lg bg-slate-50 px-3 py-1.5">
                                    <strong className="text-amber-700">PATCH</strong> {originUrl}/v1/crm/leads/{'{id}'}
                                </div>
                                <div className="rounded-lg bg-slate-50 px-3 py-1.5">
                                    <strong className="text-indigo-700">POST</strong> {originUrl}/v1/crm/leads/{'{id}'}/converter
                                </div>
                            </div>

                            <div className="mt-4">
                                <div className="flex items-center justify-between">
                                    <p className="text-xs font-semibold text-slate-900">Exemplo cURL</p>
                                    <button
                                        type="button"
                                        onClick={copiarCurl}
                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700"
                                    >
                                        {copiadoSnippet ? 'Copiado!' : 'Copiar cURL'}
                                    </button>
                                </div>
                                <pre className="mt-2 overflow-x-auto rounded-xl bg-slate-950 p-3 font-mono text-[11px] text-emerald-300">
                                    {curlExample}
                                </pre>
                            </div>
                        </div>
                    </div>
                )}
            </AdminLayout>
        </>
    );
}
