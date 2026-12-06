import { Head, Link, router, useForm } from '@inertiajs/react';
import { useEffect, useMemo, useState, type FormEvent } from 'react';
import TabbedModal from '../../components/TabbedModal';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';
import { formatBRL, formatDateBR } from '../../lib/csrf';

interface ProcessoDetalheData {
    id: number;
    cliente_advogado_id: number | null;
    cpf_cnpj_vinculado: string;
    vinculo_tipo: string;
    polo_cliente: string;
    numero_cnj: string;
    tribunal: string;
    titulo: string;
    fase: string;
    observacoes: string;
    ultimo_sincronizado_em: string | null;
}

interface ClienteVinculado {
    id: number;
    nome: string;
    razao_social?: string;
    cpf_cnpj: string;
    cpf?: string;
    cnpj?: string;
    tipo_pessoa?: string;
    email: string;
    telefone: string;
}

interface ParteDetectada {
    nome: string;
    polo: string;
    tipo_sugerido: string;
    documento?: string;
    cliente_existente_id?: number;
    cliente_existente_nome?: string;
}

interface MovimentacaoRow {
    id: number;
    data_formatada: string;
    tipo: string;
    descricao: string;
    complemento: string;
    orgao: string;
    fonte: string;
}

interface ComentarioRow {
    id: number;
    movimentacao_id: number | null;
    autor_nome: string;
    autor_email: string;
    comentario: string;
    created_at: string;
}

interface ClienteOpt {
    id: number;
    nome: string;
    razao_social?: string;
    cpf_cnpj: string;
    cpf?: string;
    cnpj?: string;
    tipo_pessoa?: string;
}

interface GedDocMini {
    id: number;
    uuid: string;
    owner_user_id: number;
    owner_nome: string;
    visibilidade: 'privado' | 'escritorio';
    titulo: string;
    categoria: string;
    nome_original: string;
    tamanho_bytes: number;
    created_at: string;
}

interface CalculoVinculadoItem {
    id: number;
    uuid: string;
    processo_juridico_id: number | null;
    numero_processo: string;
    indexador_codigo: string;
    data_inicio: string;
    data_atualizacao: string;
    valor_original: number;
    principal_corrigido: number;
    juros: number;
    multa: number;
    honorarios: number;
    total_geral: number;
    hash_validacao: string;
    criado_em_formatado?: string;
}

interface Props {
    processo: ProcessoDetalheData;
    clienteVinculado: ClienteVinculado | null;
    partes: ParteDetectada[];
    movimentacoes: MovimentacaoRow[];
    comentarios: ComentarioRow[];
    clientesOpts: ClienteOpt[];
    permiteAgenda: boolean;
    permiteGED?: boolean;
    documentosGed?: GedDocMini[];
    calculosVinculados?: CalculoVinculadoItem[];
    permiteCalculadora?: boolean;
    permiteRelatorios?: boolean;
}

function isAudiencia(m: MovimentacaoRow): boolean {
    const text = `${m.tipo} ${m.descricao} ${m.complemento}`
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
    return /(audiencia|conciliacao|instrucao|julgamento|sessao|pericia)/.test(text);
}

function extractDateTime(m: MovimentacaoRow): string {
    const full = `${m.complemento} ${m.descricao} ${m.data_formatada}`;
    const d = full.match(/(\d{2})\/(\d{2})\/(\d{4})/);
    const t = full.match(/(\d{2}):(\d{2})/);
    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d ? d[3] : now.getFullYear()}-${d ? d[2] : pad(now.getMonth() + 1)}-${d ? d[1] : pad(now.getDate())}T${t ? t[1] : '09'}:${t ? t[2] : '00'}`;
}

const POLO_BADGE: Record<string, string> = {
    ATIVO: 'bg-emerald-100 text-emerald-800',
    PASSIVO: 'bg-rose-100 text-rose-800',
    TERCEIRO: 'bg-amber-100 text-amber-800',
};

export default function ProcessoDetalhe({
    processo,
    clienteVinculado,
    partes,
    movimentacoes,
    comentarios,
    clientesOpts,
    permiteAgenda,
    permiteGED = false,
    documentosGed = [],
    calculosVinculados = [],
    permiteCalculadora = false,
    permiteRelatorios = false,
}: Props) {
    const gedForm = useForm({
        arquivo: null as File | null,
        titulo: '',
        categoria: 'peticao',
        visibilidade: 'escritorio' as 'escritorio' | 'privado',
        cliente_advogado_id: processo.cliente_advogado_id ? String(processo.cliente_advogado_id) : '',
        processo_juridico_id: String(processo.id),
    });

    function handleUploadGed(e: FormEvent) {
        e.preventDefault();
        gedForm.post('/portal/ged', {
            forceFormData: true,
            onSuccess: () => gedForm.reset('arquivo', 'titulo'),
        });
    }
    const [syncing, setSyncing] = useState(false);
    const [syncModo, setSyncModo] = useState<'completo' | 'rapido'>('completo');
    const [syncElapsed, setSyncElapsed] = useState(0);
    const [updatingCalcId, setUpdatingCalcId] = useState<number | null>(null);
    const [searchMov, setSearchMov] = useState('');
    const [onlyAudiencias, setOnlyAudiencias] = useState('');
    const [agendaModal, setAgendaModal] = useState<{
        titulo: string;
        tipo: string;
        numero_processo: string;
        tribunal: string;
        local_ou_link: string;
        descricao: string;
        inicio_em: string;
    } | null>(null);

    useEffect(() => {
        if (!syncing) {
            setSyncElapsed(0);
            return;
        }
        const start = Date.now();
        const id = window.setInterval(() => setSyncElapsed(Date.now() - start), 100);
        return () => window.clearInterval(id);
    }, [syncing]);

    const vincForm = useForm({
        numero_cnj: processo.numero_cnj,
        tribunal: processo.tribunal,
        titulo: processo.titulo,
        fase: processo.fase,
        cliente_advogado_id: processo.cliente_advogado_id ? String(processo.cliente_advogado_id) : '',
        cpf_cnpj_vinculado: processo.cpf_cnpj_vinculado || '',
        vinculo_tipo: processo.vinculo_tipo || 'PF',
        polo_cliente: processo.polo_cliente || '',
        observacoes: processo.observacoes || '',
    });

    const movForm = useForm({
        data_formatada: new Date().toISOString().slice(0, 10),
        tipo: 'andamento',
        descricao: '',
        complemento: '',
        orgao: '',
    });

    const comForm = useForm({
        movimentacao_id: null as number | null,
        comentario: '',
    });

    const filteredMovs = useMemo(
        () =>
            movimentacoes.filter((m) => {
                if (onlyAudiencias === '1' && !isAudiencia(m)) return false;
                if (onlyAudiencias === 'calculo' && m.tipo !== 'calculo') return false;
                return matchesSearch(searchMov, [
                    m.data_formatada,
                    m.tipo,
                    m.descricao,
                    m.complemento,
                    m.orgao,
                ]);
            }),
        [movimentacoes, searchMov, onlyAudiencias],
    );

    function handleSync(modo: 'completo' | 'rapido' = 'completo') {
        setSyncModo(modo);
        setSyncing(true);
        router.post(
            `/portal/processos/${processo.id}/sincronizar?modo=${modo}`,
            {},
            {
                onFinish: () => setSyncing(false),
            },
        );
    }

    function handleAtualizarCalculoHoje(calcId: number) {
        setUpdatingCalcId(calcId);
        router.post(
            `/portal/calculos/${calcId}/atualizar?processo_id=${processo.id}`,
            {},
            {
                onFinish: () => setUpdatingCalcId(null),
            },
        );
    }

    function handleVincSave(e: FormEvent) {
        e.preventDefault();
        router.put(`/portal/processos/${processo.id}`, {
            ...vincForm.data,
            cliente_advogado_id: vincForm.data.cliente_advogado_id
                ? Number(vincForm.data.cliente_advogado_id)
                : null,
        });
    }

    function handleVincularParte(pt: ParteDetectada) {
        router.post(`/portal/processos/${processo.id}/vincular-parte`, {
            nome: pt.nome,
            polo: pt.polo,
            documento: pt.documento || '',
            tipo_sugerido: pt.tipo_sugerido || 'PF',
        });
    }

    function handleAddMov(e: FormEvent) {
        e.preventDefault();
        movForm.post(`/portal/processos/${processo.id}/movimentacoes`, {
            onSuccess: () => movForm.reset('descricao', 'complemento', 'orgao'),
        });
    }

    function handleAddComentario(e: FormEvent) {
        e.preventDefault();
        comForm.post(`/portal/processos/${processo.id}/comentarios`, {
            onSuccess: () => comForm.setData({ movimentacao_id: null, comentario: '' }),
        });
    }

    function handleSaveAgenda(e: FormEvent) {
        e.preventDefault();
        if (!agendaModal) return;
        router.post(
            '/portal/agenda',
            { ...agendaModal, origem: 'movimentacao' },
            { onSuccess: () => setAgendaModal(null) },
        );
    }

    return (
        <>
            <Head title={`${processo.numero_cnj} — Carteira de Processos`} />

            <PortalLayout
                title={`Processo ${processo.numero_cnj}`}
                subtitle={`${processo.tribunal || 'CNJ'} · ${processo.titulo || 'Histórico de movimentações, comentários e agendamento direto.'}`}
            >
                <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                    <Link
                        href="/portal/processos"
                        className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        ← Voltar à Carteira
                    </Link>
                    <div className="flex flex-wrap items-center gap-2">
                        {permiteCalculadora && (
                            <Link
                                href={`/portal/calculadora?processo_id=${processo.id}`}
                                className="rounded-xl bg-emerald-600 px-3.5 py-2 text-xs font-semibold text-white hover:bg-emerald-500"
                            >
                                + Calcular neste Processo
                            </Link>
                        )}
                        {permiteRelatorios && (
                            <Link
                                href={`/portal/relatorios?cnj=${encodeURIComponent(processo.numero_cnj)}`}
                                className="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                            >
                                Gerar Relatório (com Cálculos)
                            </Link>
                        )}
                        <button
                            type="button"
                            disabled={syncing}
                            onClick={() => handleSync('rapido')}
                            className="inline-flex items-center gap-2 rounded-xl border border-indigo-200 bg-indigo-50 px-3.5 py-2 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-60"
                        >
                            {syncing && syncModo === 'rapido' && (
                                <span className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-indigo-600 border-t-transparent" />
                            )}
                            <span>
                                {syncing && syncModo === 'rapido'
                                    ? `Consultando DataJud... (${(syncElapsed / 1000).toFixed(1)}s)`
                                    : 'Atualizar via Consulta Rápida (DataJud)'}
                            </span>
                        </button>
                        <button
                            type="button"
                            disabled={syncing}
                            onClick={() => handleSync('completo')}
                            className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-60"
                        >
                            {syncing && syncModo === 'completo' && (
                                <span className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent" />
                            )}
                            <span>
                                {syncing && syncModo === 'completo'
                                    ? `Sincronizando DataJud + DJEN... (${(syncElapsed / 1000).toFixed(1)}s)`
                                    : 'Sincronizar Completo (DataJud + DJEN)'}
                            </span>
                        </button>
                    </div>
                </div>

                {/* Card Edição Completa e Vínculo PF/PJ + Polo */}
                <form
                    onSubmit={handleVincSave}
                    className="mb-6 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex flex-wrap items-center gap-2">
                            <h2 className="text-sm font-semibold text-slate-900">
                                Dados &amp; Vínculo do Cliente {clienteVinculado ? `— ${clienteVinculado.nome}` : ''}
                            </h2>
                            {processo.polo_cliente && (
                                <span
                                    className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${POLO_BADGE[processo.polo_cliente] ?? 'bg-slate-100 text-slate-700'}`}
                                >
                                    Polo {processo.polo_cliente}
                                </span>
                            )}
                            {processo.vinculo_tipo && (
                                <span className="rounded bg-indigo-50 px-2 py-0.5 text-[10px] font-semibold text-indigo-700">
                                    Vínculo {processo.vinculo_tipo}
                                </span>
                            )}
                        </div>
                        {processo.ultimo_sincronizado_em && (
                            <span className="text-[11px] text-slate-400">
                                Última sincronização:{' '}
                                {new Date(processo.ultimo_sincronizado_em).toLocaleString('pt-BR')}
                            </span>
                        )}
                    </div>

                    <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-12">
                        <div className="sm:col-span-4">
                            <label className="block text-[11px] font-medium text-slate-600">Título / Ação</label>
                            <input
                                type="text"
                                value={vincForm.data.titulo}
                                onChange={(e) => vincForm.setData('titulo', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                        <div className="sm:col-span-2">
                            <label className="block text-[11px] font-medium text-slate-600">Tribunal</label>
                            <input
                                type="text"
                                value={vincForm.data.tribunal}
                                onChange={(e) => vincForm.setData('tribunal', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-[11px] font-medium text-slate-600">Cliente</label>
                            <select
                                value={vincForm.data.cliente_advogado_id}
                                onChange={(e) => vincForm.setData('cliente_advogado_id', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            >
                                <option value="">Sem vínculo / Automático via doc</option>
                                {clientesOpts.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.nome} ({c.tipo_pessoa || 'PF'})
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-[11px] font-medium text-slate-600">
                                Vínculo PF / PJ
                            </label>
                            <select
                                value={vincForm.data.vinculo_tipo}
                                onChange={(e) => vincForm.setData('vinculo_tipo', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            >
                                <option value="PF">Pessoa Física (PF)</option>
                                <option value="PJ">Pessoa Jurídica (PJ)</option>
                            </select>
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-[11px] font-medium text-slate-600">
                                Polo do Cliente
                            </label>
                            <select
                                value={vincForm.data.polo_cliente}
                                onChange={(e) => vincForm.setData('polo_cliente', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            >
                                <option value="">Não definido</option>
                                <option value="ATIVO">Polo Ativo</option>
                                <option value="PASSIVO">Polo Passivo</option>
                                <option value="TERCEIRO">Terceiro / Interessado</option>
                            </select>
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-[11px] font-medium text-slate-600">
                                CPF / CNPJ Vinculado
                            </label>
                            <input
                                type="text"
                                value={vincForm.data.cpf_cnpj_vinculado}
                                onChange={(e) => vincForm.setData('cpf_cnpj_vinculado', e.target.value)}
                                placeholder="000.000.000-00"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                            />
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-[11px] font-medium text-slate-600">Fase</label>
                            <select
                                value={vincForm.data.fase}
                                onChange={(e) => vincForm.setData('fase', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            >
                                <option value="conhecimento">Conhecimento</option>
                                <option value="recursal">Recursal</option>
                                <option value="execucao">Execução</option>
                                <option value="arquivado">Arquivado</option>
                                <option value="outro">Outro</option>
                            </select>
                        </div>
                        <div className="flex items-end sm:col-span-3">
                            <button
                                type="submit"
                                className="w-full rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                            >
                                Salvar Alterações
                            </button>
                        </div>
                    </div>

                    {partes.length > 0 && (
                        <div className="mt-4 border-t border-slate-100 pt-3">
                            <p className="text-[11px] font-semibold text-slate-700">
                                Partes Detectadas no Processo (clique para vincular ou gerar cliente automaticamente):
                            </p>
                            <div className="mt-2 flex flex-wrap gap-2">
                                {partes.map((pt, idx) => {
                                    const isCurrent =
                                        clienteVinculado &&
                                        pt.cliente_existente_id === clienteVinculado.id &&
                                        processo.polo_cliente === pt.polo;
                                    return (
                                        <button
                                            key={idx}
                                            type="button"
                                            onClick={() => handleVincularParte(pt)}
                                            className={`rounded-xl border px-3 py-1.5 text-left text-[11px] transition ${
                                                isCurrent
                                                    ? 'border-indigo-500 bg-indigo-600 text-white'
                                                    : 'border-slate-200 bg-slate-50 text-slate-700 hover:border-indigo-300 hover:bg-indigo-50'
                                            }`}
                                        >
                                            <span className="font-semibold">{pt.polo}:</span> {pt.nome}{' '}
                                            <span className="opacity-75">({pt.tipo_sugerido})</span>
                                            {isCurrent
                                                ? ' · Vinculado'
                                                : pt.cliente_existente_id
                                                  ? ' · Vincular existente'
                                                  : ' · Gerar cliente'}
                                        </button>
                                    );
                                })}
                            </div>
                        </div>
                    )}
                </form>

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                    {/* Histórico de Movimentações */}
                    <div className="space-y-4 lg:col-span-7">
                        <form
                            onSubmit={handleAddMov}
                            className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs"
                        >
                            <h3 className="text-xs font-semibold text-slate-900">
                                Registrar Movimentação Manual
                            </h3>
                            <div className="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-3">
                                <input
                                    type="date"
                                    value={movForm.data.data_formatada}
                                    onChange={(e) => movForm.setData('data_formatada', e.target.value)}
                                    className="rounded-xl border border-slate-300 px-3 py-1.5 text-xs"
                                />
                                <input
                                    type="text"
                                    required
                                    value={movForm.data.descricao}
                                    onChange={(e) => movForm.setData('descricao', e.target.value)}
                                    placeholder="Ex: Audiência de Conciliação designada"
                                    className="rounded-xl border border-slate-300 px-3 py-1.5 text-xs sm:col-span-2"
                                />
                            </div>
                            <div className="mt-2 flex gap-2">
                                <input
                                    type="text"
                                    value={movForm.data.complemento}
                                    onChange={(e) => movForm.setData('complemento', e.target.value)}
                                    placeholder="Detalhes / observações da movimentação (opcional)"
                                    className="flex-1 rounded-xl border border-slate-300 px-3 py-1.5 text-xs"
                                />
                                <button
                                    type="submit"
                                    disabled={movForm.processing}
                                    className="rounded-xl bg-slate-900 px-4 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
                                >
                                    Adicionar
                                </button>
                            </div>
                        </form>

                        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                            <TableToolbar
                                search={searchMov}
                                onSearchChange={setSearchMov}
                                placeholder="Filtrar movimentações..."
                                filters={[
                                    {
                                        key: 'aud',
                                        label: 'Exibir',
                                        value: onlyAudiencias,
                                        onChange: setOnlyAudiencias,
                                        options: [
                                            { value: '1', label: 'Somente Audiências' },
                                            { value: 'calculo', label: 'Cálculos / Laudos' },
                                        ],
                                    },
                                ]}
                                totalCount={movimentacoes.length}
                                filteredCount={filteredMovs.length}
                            />
                            <div className="max-h-[600px] space-y-2.5 overflow-y-auto p-4">
                                {filteredMovs.length === 0 ? (
                                    <p className="py-6 text-center text-xs text-slate-500">
                                        Nenhuma movimentação registrada ainda. Clique em &ldquo;Sincronizar Movimentações&rdquo; acima.
                                    </p>
                                ) : (
                                    filteredMovs.map((m) => {
                                        const ehAud = isAudiencia(m);
                                        return (
                                            <div
                                                key={m.id}
                                                className={`rounded-xl border p-3 text-xs ${
                                                    ehAud
                                                        ? 'border-rose-200 bg-rose-50/50'
                                                        : 'border-slate-200 bg-slate-50/60'
                                                }`}
                                            >
                                                <div className="flex flex-wrap items-center justify-between gap-2">
                                                    <span className="font-semibold text-slate-900">
                                                        {m.data_formatada} · {m.descricao}
                                                    </span>
                                                    <div className="flex flex-wrap items-center gap-1.5">
                                                        <span className="rounded-full bg-white px-2 py-0.5 text-[10px] font-medium uppercase text-slate-600">
                                                            {m.fonte || 'manual'}
                                                        </span>
                                                        <button
                                                            type="button"
                                                            onClick={() =>
                                                                comForm.setData('movimentacao_id', m.id)
                                                            }
                                                            className="rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100"
                                                        >
                                                            Comentar
                                                        </button>
                                                        {permiteAgenda && (
                                                            <button
                                                                type="button"
                                                                onClick={() =>
                                                                    setAgendaModal({
                                                                        titulo: ehAud
                                                                            ? `Audiência — ${processo.numero_cnj}`
                                                                            : `${m.descricao.slice(0, 70)} — ${processo.numero_cnj}`,
                                                                        tipo: ehAud ? 'audiencia' : 'prazo',
                                                                        numero_processo: processo.numero_cnj,
                                                                        tribunal: processo.tribunal,
                                                                        local_ou_link: m.orgao || '',
                                                                        descricao: [
                                                                            m.data_formatada,
                                                                            m.descricao,
                                                                            m.complemento,
                                                                        ]
                                                                            .filter(Boolean)
                                                                            .join('\n'),
                                                                        inicio_em: extractDateTime(m),
                                                                    })
                                                                }
                                                                className={`rounded-lg px-2.5 py-1 text-[11px] font-semibold ${
                                                                    ehAud
                                                                        ? 'bg-rose-600 text-white hover:bg-rose-500'
                                                                        : 'border border-indigo-200 bg-indigo-50 text-indigo-700 hover:bg-indigo-100'
                                                                }`}
                                                            >
                                                                {ehAud ? 'Agendar Audiência' : 'Agendar'}
                                                            </button>
                                                        )}
                                                    </div>
                                                </div>
                                                {m.complemento && (
                                                    <p className="mt-1.5 whitespace-pre-wrap text-slate-600">
                                                        {m.complemento}
                                                    </p>
                                                )}
                                            </div>
                                        );
                                    })
                                )}
                            </div>
                        </div>
                    </div>

                    {/* Comentários dos Advogados */}
                    <div className="space-y-4 lg:col-span-5">
                        <form
                            onSubmit={handleAddComentario}
                            className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                        >
                            <h3 className="text-sm font-semibold text-slate-900">
                                Comentários dos Advogados ({comentarios.length})
                            </h3>
                            {comForm.data.movimentacao_id && (
                                <div className="mt-2 flex items-center justify-between rounded-lg bg-indigo-50 px-3 py-1.5 text-[11px] text-indigo-800">
                                    <span>Referenciando movimentação #{comForm.data.movimentacao_id}</span>
                                    <button
                                        type="button"
                                        onClick={() => comForm.setData('movimentacao_id', null)}
                                        className="font-semibold hover:underline"
                                    >
                                        Limpar
                                    </button>
                                </div>
                            )}
                            <textarea
                                rows={3}
                                required
                                value={comForm.data.comentario}
                                onChange={(e) => comForm.setData('comentario', e.target.value)}
                                placeholder="Registre análises, teses, providências ou recados para a equipe..."
                                className="mt-3 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                            <button
                                type="submit"
                                disabled={comForm.processing}
                                className="mt-2 w-full rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                            >
                                {comForm.processing ? 'Salvando...' : 'Publicar Comentário'}
                            </button>
                        </form>

                        <div className="space-y-2.5">
                            {comentarios.length === 0 ? (
                                <div className="rounded-2xl border border-slate-200 bg-white p-6 text-center text-xs text-slate-500">
                                    Nenhum comentário registrado neste processo.
                                </div>
                            ) : (
                                comentarios.map((c) => (
                                    <div
                                        key={c.id}
                                        className="rounded-2xl border border-slate-200 bg-white p-4 text-xs shadow-xs"
                                    >
                                        <div className="flex items-start justify-between gap-2">
                                            <div>
                                                <p className="font-semibold text-slate-900">{c.autor_nome}</p>
                                                <p className="text-[10px] text-slate-400">
                                                    {c.autor_email} ·{' '}
                                                    {new Date(c.created_at).toLocaleString('pt-BR')}
                                                </p>
                                            </div>
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    if (window.confirm('Excluir comentário?')) {
                                                        router.delete(`/portal/processos/comentarios/${c.id}`);
                                                    }
                                                }}
                                                className="text-[11px] font-medium text-rose-600 hover:underline"
                                            >
                                                Excluir
                                            </button>
                                        </div>
                                        {c.movimentacao_id && (
                                            <span className="mt-1.5 inline-block rounded bg-slate-100 px-2 py-0.5 text-[10px] font-medium text-slate-600">
                                                Movimentação #{c.movimentacao_id}
                                            </span>
                                        )}
                                        <p className="mt-2 whitespace-pre-wrap leading-relaxed text-slate-700">
                                            {c.comentario}
                                        </p>
                                    </div>
                                ))
                            )}
                        </div>

                        {(permiteCalculadora || calculosVinculados.length > 0) && (
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <div>
                                        <h3 className="text-sm font-semibold text-slate-900">
                                            Cálculos &amp; Laudos Vinculados ({calculosVinculados.length})
                                        </h3>
                                        <p className="text-[11px] text-slate-500">
                                            Histórico de liquidações incluídas nos relatórios PDF/JSON deste processo.
                                        </p>
                                    </div>
                                    <div className="flex flex-wrap items-center gap-2">
                                        {permiteRelatorios && calculosVinculados.length > 0 && (
                                            <Link
                                                href={`/portal/relatorios?cnj=${encodeURIComponent(processo.numero_cnj)}`}
                                                className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-100"
                                            >
                                                Incluir no Relatório →
                                            </Link>
                                        )}
                                        {permiteCalculadora && (
                                            <Link
                                                href={`/portal/calculadora?processo_id=${processo.id}`}
                                                className="rounded-lg bg-emerald-600 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-emerald-500"
                                            >
                                                + Novo Cálculo
                                            </Link>
                                        )}
                                    </div>
                                </div>

                                {calculosVinculados.length === 0 ? (
                                    <p className="mt-3 text-xs text-slate-500">
                                        Nenhum cálculo vinculado ainda. Clique em &ldquo;+ Novo Cálculo&rdquo; para gerar um laudo já atrelado a este processo.
                                    </p>
                                ) : (
                                    <div className="mt-3 space-y-2.5">
                                        {calculosVinculados.map((calc) => (
                                            <div
                                                key={calc.id}
                                                className="rounded-xl border border-emerald-200/80 bg-emerald-50/40 p-3 text-xs"
                                            >
                                                <div className="flex flex-wrap items-center justify-between gap-2">
                                                    <div>
                                                        <p className="font-semibold text-slate-900">
                                                            {formatBRL(calc.total_geral)} ·{' '}
                                                            <span className="text-emerald-700">
                                                                {calc.indexador_codigo}
                                                            </span>
                                                        </p>
                                                        <p className="text-[10px] text-slate-500">
                                                            Original: {formatBRL(calc.valor_original)} · Corrigido:{' '}
                                                            {formatBRL(calc.principal_corrigido)} · Juros:{' '}
                                                            {formatBRL(calc.juros)}
                                                        </p>
                                                        <p className="mt-0.5 text-[10px] text-slate-400">
                                                            Data-base {formatDateBR(calc.data_atualizacao)}
                                                            {calc.criado_em_formatado
                                                                ? ` · Emitido em ${calc.criado_em_formatado}`
                                                                : ''}
                                                        </p>
                                                    </div>
                                                    <div className="flex flex-wrap gap-1">
                                                        {permiteCalculadora && (
                                                            <button
                                                                type="button"
                                                                disabled={updatingCalcId === calc.id}
                                                                onClick={() => handleAtualizarCalculoHoje(calc.id)}
                                                                className="rounded-lg bg-emerald-600 px-2 py-1 text-[10px] font-semibold text-white hover:bg-emerald-500 disabled:opacity-50"
                                                            >
                                                                {updatingCalcId === calc.id
                                                                    ? 'Atualizando...'
                                                                    : 'Atualizar p/ Hoje'}
                                                            </button>
                                                        )}
                                                        <Link
                                                            href={`/laudo/${calc.uuid}/imprimir`}
                                                            className="rounded-lg border border-slate-200 bg-white px-2 py-1 text-[10px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Laudo A4
                                                        </Link>
                                                        <a
                                                            href={`/laudo/${calc.uuid}/exportar?formato=xlsx`}
                                                            className="rounded-lg border border-slate-200 bg-white px-2 py-1 text-[10px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Excel
                                                        </a>
                                                    </div>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </div>
                        )}

                        {permiteGED && (
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <div className="flex items-center justify-between">
                                    <h3 className="text-sm font-semibold text-slate-900">
                                        GED do Processo ({documentosGed.length})
                                    </h3>
                                    <Link
                                        href="/portal/ged"
                                        className="text-[11px] font-medium text-indigo-600 hover:underline"
                                    >
                                        Abrir GED completo →
                                    </Link>
                                </div>

                                <form onSubmit={handleUploadGed} className="mt-3 space-y-2 border-b border-slate-100 pb-3">
                                    <input
                                        type="file"
                                        required
                                        onChange={(e) =>
                                            gedForm.setData('arquivo', e.target.files?.[0] ?? null)
                                        }
                                        className="block w-full text-[11px] text-slate-600 file:mr-2 file:rounded-lg file:border-0 file:bg-indigo-50 file:px-2.5 file:py-1 file:text-[11px] file:font-semibold file:text-indigo-700"
                                    />
                                    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                                        <input
                                            type="text"
                                            value={gedForm.data.titulo}
                                            onChange={(e) => gedForm.setData('titulo', e.target.value)}
                                            placeholder="Título do anexo (opcional)"
                                            className="rounded-xl border border-slate-300 px-3 py-1.5 text-xs"
                                        />
                                        <select
                                            value={gedForm.data.visibilidade}
                                            onChange={(e) =>
                                                gedForm.setData(
                                                    'visibilidade',
                                                    e.target.value as 'escritorio' | 'privado',
                                                )
                                            }
                                            className="rounded-xl border border-slate-300 px-3 py-1.5 text-xs"
                                        >
                                            <option value="escritorio">Global do Escritório</option>
                                            <option value="privado">Privado (Somente eu)</option>
                                        </select>
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={gedForm.processing}
                                        className="w-full rounded-xl bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                                    >
                                        {gedForm.processing ? 'Enviando anexo...' : '+ Anexar ao Processo'}
                                    </button>
                                </form>

                                <div className="mt-3 space-y-2">
                                    {documentosGed.length === 0 ? (
                                        <p className="text-center text-[11px] text-slate-400">
                                            Nenhum documento anexado a este processo.
                                        </p>
                                    ) : (
                                        documentosGed.map((gd) => (
                                            <div
                                                key={gd.uuid}
                                                className="flex items-center justify-between gap-2 rounded-xl border border-slate-100 bg-slate-50 px-3 py-2 text-xs"
                                            >
                                                <div className="min-w-0">
                                                    <p className="truncate font-semibold text-slate-900">
                                                        {gd.titulo}
                                                    </p>
                                                    <p className="truncate text-[10px] text-slate-500">
                                                        {gd.visibilidade === 'privado' ? 'Privado' : 'Escritório'} ·{' '}
                                                        {gd.owner_nome}
                                                    </p>
                                                </div>
                                                <div className="flex shrink-0 gap-1">
                                                    <a
                                                        href={`/portal/ged/${gd.uuid}/download`}
                                                        className="rounded-lg border border-slate-200 bg-white px-2 py-1 text-[10px] font-medium text-slate-700 hover:bg-slate-100"
                                                    >
                                                        Baixar
                                                    </a>
                                                </div>
                                            </div>
                                        ))
                                    )}
                                </div>
                            </div>
                        )}
                    </div>
                </div>

                <TabbedModal
                    open={Boolean(agendaModal)}
                    onClose={() => setAgendaModal(null)}
                    title="Agendar Compromisso da Movimentação"
                    subtitle={`Processo ${processo.numero_cnj}`}
                    maxWidthClass="max-w-lg"
                    onSubmit={handleSaveAgenda}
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
