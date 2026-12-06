import { Head, Link, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';
import { csrfHeaders, formatBRL } from '../../lib/csrf';

interface ProcessoRow {
    id: number;
    cliente_advogado_id: number | null;
    cliente_adv_nome: string;
    cliente_adv_doc: string;
    cliente_adv_tipo: string;
    cpf_cnpj_vinculado: string;
    vinculo_tipo: string;
    polo_cliente: string;
    numero_cnj: string;
    tribunal: string;
    titulo: string;
    fase: string;
    valor_causa_centavos: number;
    observacoes: string;
    ultimo_sincronizado_em: string | null;
    total_movimentacoes: number;
    total_comentarios: number;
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

interface PartePreview {
    nome: string;
    polo: 'ATIVO' | 'PASSIVO' | 'TERCEIRO';
    tipo_sugerido: 'PF' | 'PJ';
    documento?: string;
    cliente_existente_id?: number;
    cliente_existente_nome?: string;
}

interface Props {
    processos: ProcessoRow[];
    clientesOpts: ClienteOpt[];
}

const FASE_LABEL: Record<string, string> = {
    conhecimento: 'Conhecimento',
    recursal: 'Recursal',
    execucao: 'Execução',
    arquivado: 'Arquivado',
    outro: 'Outro',
};

const POLO_BADGE: Record<string, string> = {
    ATIVO: 'bg-emerald-100 text-emerald-800',
    PASSIVO: 'bg-rose-100 text-rose-800',
    TERCEIRO: 'bg-amber-100 text-amber-800',
};

export default function Processos({ processos, clientesOpts }: Props) {
    const [modalOpen, setModalOpen] = useState(false);
    const [search, setSearch] = useState('');
    const [faseFilter, setFaseFilter] = useState('');
    const [poloFilter, setPoloFilter] = useState('');
    const [clienteFilter, setClienteFilter] = useState('');

    const [prevLoading, setPrevLoading] = useState(false);
    const [prevMsg, setPrevMsg] = useState<string | null>(null);
    const [partesPreview, setPartesPreview] = useState<PartePreview[]>([]);
    const [saving, setSaving] = useState(false);

    const form = useForm({
        numero_cnj: '',
        tribunal: '',
        titulo: '',
        fase: 'conhecimento',
        cliente_advogado_id: '' as string | number,
        cpf_cnpj_vinculado: '',
        vinculo_tipo: 'PF' as 'PF' | 'PJ',
        polo_cliente: '',
        parte_nome_auto: '',
        gerar_cliente_auto: true,
        valor_causa_centavos: 0,
        observacoes: '',
        sincronizar_agora: true,
    });

    const filtered = useMemo(
        () =>
            processos.filter((p) => {
                if (faseFilter && p.fase !== faseFilter) return false;
                if (poloFilter && p.polo_cliente !== poloFilter) return false;
                if (clienteFilter && String(p.cliente_advogado_id ?? '') !== clienteFilter) return false;
                return matchesSearch(search, [
                    p.numero_cnj,
                    p.tribunal,
                    p.titulo,
                    p.cliente_adv_nome,
                    p.cliente_adv_doc,
                    p.cpf_cnpj_vinculado,
                    p.polo_cliente,
                    p.vinculo_tipo,
                ]);
            }),
        [processos, search, faseFilter, poloFilter, clienteFilter],
    );

    async function handlePreverCNJ() {
        if (!form.data.numero_cnj.trim()) return;
        setPrevLoading(true);
        setPrevMsg(null);
        try {
            const res = await fetch('/portal/processos/prever-cnj', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero: form.data.numero_cnj }),
            });
            const data = await res.json();
            if (!data.ok) {
                setPrevMsg(data.erro || 'Não foi possível prever os dados.');
                return;
            }
            const nextPartes: PartePreview[] = data.partes || [];
            setPartesPreview(nextPartes);
            form.setData((prev) => ({
                ...prev,
                numero_cnj: data.numero_cnj || prev.numero_cnj,
                tribunal: data.tribunal || prev.tribunal,
                titulo: prev.titulo || data.titulo || '',
                valor_causa_centavos: prev.valor_causa_centavos || data.valor_causa_centavos || 0,
            }));

            const matched = nextPartes.find((p) => p.cliente_existente_id);
            if (matched?.cliente_existente_id) {
                selecionarPartePreview(matched);
                setPrevMsg(
                    `Encontrado em ${data.tempo_ms} ms · ${nextPartes.length} parte(s) · Cliente já cadastrado detectado: ${matched.cliente_existente_nome} (${matched.polo}).`,
                );
            } else if (data.encontrado) {
                setPrevMsg(
                    `Encontrado em ${data.tempo_ms} ms · ${nextPartes.length} parte(s) e ${data.total_movimentacoes ?? 0} movimentação(ões). Clique em uma parte para vincular ou gerar cliente.`,
                );
            } else {
                setPrevMsg(
                    `CNJ válido (${data.tribunal || 'CNJ'}), sem retorno prévio em ${data.tempo_ms} ms. Você pode preencher manualmente.`,
                );
            }
        } catch {
            setPrevMsg('Falha de comunicação ao buscar partes do processo.');
        } finally {
            setPrevLoading(false);
        }
    }

    function selecionarPartePreview(pt: PartePreview) {
        form.setData((prev) => ({
            ...prev,
            cliente_advogado_id: pt.cliente_existente_id ? String(pt.cliente_existente_id) : '',
            parte_nome_auto: pt.cliente_existente_id ? '' : pt.nome,
            cpf_cnpj_vinculado: pt.documento || prev.cpf_cnpj_vinculado,
            vinculo_tipo: pt.tipo_sugerido || 'PF',
            polo_cliente: pt.polo,
            gerar_cliente_auto: true,
        }));
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        setSaving(true);
        router.post(
            '/portal/processos',
            {
                ...form.data,
                cliente_advogado_id: form.data.cliente_advogado_id
                    ? Number(form.data.cliente_advogado_id)
                    : null,
            },
            {
                onFinish: () => setSaving(false),
                onSuccess: () => {
                    setModalOpen(false);
                    setPartesPreview([]);
                    setPrevMsg(null);
                    form.reset();
                },
            },
        );
    }

    return (
        <>
            <Head title="Carteira de Processos — Portal do Cliente" />

            <PortalLayout
                title="Carteira de Processos"
                subtitle="Cadastre processos pelo CNJ com detecção e vínculo automático (PF/PJ em qualquer polo), histórico e comentários."
            >
                <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                    <Link
                        href="/portal/clientes-adv"
                        className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        Gerenciar Clientes (PF / PJ) →
                    </Link>
                    <button
                        type="button"
                        onClick={() => {
                            setPartesPreview([]);
                            setPrevMsg(null);
                            setModalOpen(true);
                        }}
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Cadastrar Processo
                    </button>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar CNJ, tribunal, cliente, polo ou CPF/CNPJ..."
                        filters={[
                            {
                                key: 'fase',
                                label: 'Fase',
                                value: faseFilter,
                                onChange: setFaseFilter,
                                options: Object.entries(FASE_LABEL).map(([value, label]) => ({
                                    value,
                                    label,
                                })),
                            },
                            {
                                key: 'polo',
                                label: 'Polo',
                                value: poloFilter,
                                onChange: setPoloFilter,
                                options: [
                                    { value: 'ATIVO', label: 'Polo Ativo' },
                                    { value: 'PASSIVO', label: 'Polo Passivo' },
                                    { value: 'TERCEIRO', label: 'Terceiro' },
                                ],
                            },
                            ...(clientesOpts.length > 0
                                ? [
                                      {
                                          key: 'cliente',
                                          label: 'Cliente',
                                          value: clienteFilter,
                                          onChange: setClienteFilter,
                                          options: clientesOpts.map((c) => ({
                                              value: String(c.id),
                                              label: c.nome,
                                          })),
                                      },
                                  ]
                                : []),
                        ]}
                        totalCount={processos.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Processo CNJ / Título</th>
                                    <th className="px-4 py-3 font-semibold">Cliente &amp; Polo</th>
                                    <th className="px-4 py-3 font-semibold">Fase / Valor</th>
                                    <th className="px-4 py-3 font-semibold">Movimentações</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum processo cadastrado nesta carteira.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((p) => (
                                        <tr key={p.id}>
                                            <td className="px-4 py-3">
                                                <Link
                                                    href={`/portal/processos/${p.id}`}
                                                    className="font-mono font-semibold text-indigo-700 hover:underline"
                                                >
                                                    {p.numero_cnj}
                                                </Link>
                                                <p className="text-[11px] text-slate-600">
                                                    {p.tribunal ? `${p.tribunal} · ` : ''}
                                                    {p.titulo || 'Sem título'}
                                                </p>
                                            </td>
                                            <td className="px-4 py-3">
                                                {p.cliente_adv_nome ? (
                                                    <>
                                                        <div className="flex flex-wrap items-center gap-1.5">
                                                            <span className="font-semibold text-slate-900">
                                                                {p.cliente_adv_nome}
                                                            </span>
                                                            <span className="rounded bg-indigo-50 px-1.5 py-0.5 text-[10px] font-semibold text-indigo-700">
                                                                {p.vinculo_tipo || 'PF'}
                                                            </span>
                                                            {p.polo_cliente && (
                                                                <span
                                                                    className={`rounded-full px-1.5 py-0.5 text-[10px] font-semibold ${POLO_BADGE[p.polo_cliente] ?? 'bg-slate-100 text-slate-700'}`}
                                                                >
                                                                    {p.polo_cliente}
                                                                </span>
                                                            )}
                                                        </div>
                                                        <p className="font-mono text-[10px] text-slate-500">
                                                            {p.cpf_cnpj_vinculado || p.cliente_adv_doc}
                                                        </p>
                                                    </>
                                                ) : p.cpf_cnpj_vinculado ? (
                                                    <span className="font-mono text-[11px] text-amber-700">
                                                        CPF/CNPJ: {p.cpf_cnpj_vinculado}
                                                    </span>
                                                ) : (
                                                    <span className="text-slate-400">Não vinculado</span>
                                                )}
                                            </td>
                                            <td className="px-4 py-3">
                                                <span className="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-semibold text-slate-700">
                                                    {FASE_LABEL[p.fase] ?? p.fase}
                                                </span>
                                                {p.valor_causa_centavos > 0 && (
                                                    <p className="mt-0.5 text-[11px] text-slate-500">
                                                        {formatBRL(p.valor_causa_centavos / 100)}
                                                    </p>
                                                )}
                                            </td>
                                            <td className="px-4 py-3 text-slate-600">
                                                <span className="font-semibold text-slate-900">
                                                    {p.total_movimentacoes}
                                                </span>{' '}
                                                mov ·{' '}
                                                <span className="font-semibold text-slate-900">
                                                    {p.total_comentarios}
                                                </span>{' '}
                                                coment.
                                            </td>
                                            <td className="px-4 py-3 text-right">
                                                <div className="flex flex-wrap justify-end gap-1.5">
                                                    <Link
                                                        href={`/portal/processos/${p.id}`}
                                                        className="rounded-lg bg-slate-900 px-3 py-1 text-[11px] font-semibold text-white hover:bg-slate-800"
                                                    >
                                                        Abrir / Histórico
                                                    </Link>
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            if (window.confirm(`Excluir processo ${p.numero_cnj}?`)) {
                                                                router.delete(`/portal/processos/${p.id}`);
                                                            }
                                                        }}
                                                        className="rounded-lg border border-rose-200 px-2.5 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                                    >
                                                        Excluir
                                                    </button>
                                                </div>
                                            </td>
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>

                {modalOpen && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <form
                            onSubmit={handleSubmit}
                            className="max-h-[92vh] w-full max-w-2xl overflow-y-auto rounded-2xl bg-white p-6 shadow-xl"
                        >
                            <h2 className="text-base font-semibold text-slate-900">Cadastrar Novo Processo</h2>
                            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Número CNJ *
                                    </label>
                                    <div className="mt-1 flex gap-2">
                                        <input
                                            type="text"
                                            required
                                            value={form.data.numero_cnj}
                                            onChange={(e) => form.setData('numero_cnj', e.target.value)}
                                            placeholder="5058629-59.2026.4.04.7100"
                                            className="flex-1 rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                        />
                                        <button
                                            type="button"
                                            disabled={prevLoading || !form.data.numero_cnj.trim()}
                                            onClick={handlePreverCNJ}
                                            className="inline-flex shrink-0 items-center gap-1.5 rounded-xl bg-indigo-600 px-3 py-2 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                                        >
                                            {prevLoading && (
                                                <span className="h-3 w-3 animate-spin rounded-full border-2 border-white border-t-transparent" />
                                            )}
                                            <span>{prevLoading ? 'Buscando...' : 'Buscar Partes'}</span>
                                        </button>
                                    </div>
                                    {prevMsg && (
                                        <p className="mt-1.5 rounded-lg bg-indigo-50 px-3 py-1.5 text-[11px] text-indigo-800">
                                            {prevMsg}
                                        </p>
                                    )}
                                </div>

                                {partesPreview.length > 0 && (
                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3 sm:col-span-2">
                                        <p className="text-[11px] font-semibold text-slate-800">
                                            Partes Detectadas — clique em quem é seu cliente:
                                        </p>
                                        <div className="mt-2 flex flex-wrap gap-1.5">
                                            {partesPreview.map((pt, idx) => {
                                                const active =
                                                    (pt.cliente_existente_id &&
                                                        String(form.data.cliente_advogado_id) ===
                                                            String(pt.cliente_existente_id)) ||
                                                    form.data.parte_nome_auto === pt.nome;
                                                return (
                                                    <button
                                                        key={idx}
                                                        type="button"
                                                        onClick={() => selecionarPartePreview(pt)}
                                                        className={`rounded-lg border px-2.5 py-1.5 text-left text-[11px] transition ${
                                                            active
                                                                ? 'border-indigo-500 bg-indigo-600 text-white'
                                                                : 'border-slate-200 bg-white text-slate-700 hover:border-indigo-300'
                                                        }`}
                                                    >
                                                        <span className="font-semibold">{pt.polo}:</span>{' '}
                                                        {pt.nome}{' '}
                                                        <span className="opacity-75">({pt.tipo_sugerido})</span>
                                                        {pt.cliente_existente_id && ' ✓ Já cadastrado'}
                                                    </button>
                                                );
                                            })}
                                        </div>
                                    </div>
                                )}

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Cliente Cadastrado
                                    </label>
                                    <select
                                        value={form.data.cliente_advogado_id}
                                        onChange={(e) => {
                                            const idStr = e.target.value;
                                            const opt = clientesOpts.find((c) => String(c.id) === idStr);
                                            form.setData((prev) => ({
                                                ...prev,
                                                cliente_advogado_id: idStr,
                                                parte_nome_auto: idStr ? '' : prev.parte_nome_auto,
                                                vinculo_tipo:
                                                    opt?.tipo_pessoa === 'PJ' ? 'PJ' : prev.vinculo_tipo,
                                            }));
                                        }}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="">Automático pelo CNJ ou CPF/CNPJ...</option>
                                        {clientesOpts.map((c) => (
                                            <option key={c.id} value={c.id}>
                                                {c.nome} ({c.tipo_pessoa || 'PF'})
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Vincular como (PF ou PJ)
                                    </label>
                                    <select
                                        value={form.data.vinculo_tipo}
                                        onChange={(e) =>
                                            form.setData('vinculo_tipo', e.target.value as 'PF' | 'PJ')
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="PF">Pessoa Física (CPF)</option>
                                        <option value="PJ">Pessoa Jurídica (CNPJ)</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Polo do Cliente no Processo
                                    </label>
                                    <select
                                        value={form.data.polo_cliente}
                                        onChange={(e) => form.setData('polo_cliente', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="">Detectar automaticamente</option>
                                        <option value="ATIVO">Polo Ativo (Autor / Exequente)</option>
                                        <option value="PASSIVO">Polo Passivo (Réu / Executado)</option>
                                        <option value="TERCEIRO">Terceiro / Interessado</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        CPF ou CNPJ para Vínculo
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.cpf_cnpj_vinculado}
                                        onChange={(e) => form.setData('cpf_cnpj_vinculado', e.target.value)}
                                        placeholder="Opcional — vincula automaticamente"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Fase</label>
                                    <select
                                        value={form.data.fase}
                                        onChange={(e) => form.setData('fase', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        {Object.entries(FASE_LABEL).map(([v, l]) => (
                                            <option key={v} value={v}>
                                                {l}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Tribunal (editável)
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.tribunal}
                                        onChange={(e) => form.setData('tribunal', e.target.value)}
                                        placeholder="Auto pelo CNJ"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>

                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Título / Ação (editável)
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.titulo}
                                        onChange={(e) => form.setData('titulo', e.target.value)}
                                        placeholder="Ex: Ação de Cobrança"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>

                                <div className="space-y-2 rounded-xl border border-indigo-200 bg-indigo-50/70 p-3 sm:col-span-2">
                                    <label className="flex items-center gap-2 text-xs font-medium text-indigo-900">
                                        <input
                                            type="checkbox"
                                            checked={form.data.sincronizar_agora}
                                            onChange={(e) => form.setData('sincronizar_agora', e.target.checked)}
                                            className="rounded border-indigo-300"
                                        />
                                        Sincronizar movimentações e partes (DataJud + DJEN) ao salvar
                                    </label>
                                    <label className="flex items-center gap-2 text-xs text-indigo-800">
                                        <input
                                            type="checkbox"
                                            checked={form.data.gerar_cliente_auto}
                                            onChange={(e) => form.setData('gerar_cliente_auto', e.target.checked)}
                                            className="rounded border-indigo-300"
                                        />
                                        Vincular a cliente existente ou gerar novo cliente com o nome da parte automaticamente
                                    </label>
                                </div>
                            </div>
                            <div className="mt-5 flex justify-end gap-2">
                                <button
                                    type="button"
                                    onClick={() => setModalOpen(false)}
                                    className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    Cancelar
                                </button>
                                <button
                                    type="submit"
                                    disabled={saving}
                                    className="inline-flex items-center gap-2 rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                                >
                                    {saving && (
                                        <span className="h-3 w-3 animate-spin rounded-full border-2 border-white border-t-transparent" />
                                    )}
                                    <span>{saving ? 'Salvando e sincronizando...' : 'Salvar Processo'}</span>
                                </button>
                            </div>
                        </form>
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
