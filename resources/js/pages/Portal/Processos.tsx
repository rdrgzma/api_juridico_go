import { Head, Link, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';
import { formatBRL } from '../../lib/csrf';

interface ProcessoRow {
    id: number;
    cliente_advogado_id: number | null;
    cliente_adv_nome: string;
    cliente_adv_doc: string;
    cpf_cnpj_vinculado: string;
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
    cpf_cnpj: string;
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

export default function Processos({ processos, clientesOpts }: Props) {
    const [modalOpen, setModalOpen] = useState(false);
    const [search, setSearch] = useState('');
    const [faseFilter, setFaseFilter] = useState('');
    const [clienteFilter, setClienteFilter] = useState('');

    const form = useForm({
        numero_cnj: '',
        tribunal: '',
        titulo: '',
        fase: 'conhecimento',
        cliente_advogado_id: '' as string | number,
        cpf_cnpj_vinculado: '',
        valor_causa_centavos: 0,
        observacoes: '',
        sincronizar_agora: true,
    });

    const filtered = useMemo(
        () =>
            processos.filter((p) => {
                if (faseFilter && p.fase !== faseFilter) return false;
                if (clienteFilter && String(p.cliente_advogado_id ?? '') !== clienteFilter) return false;
                return matchesSearch(search, [
                    p.numero_cnj,
                    p.tribunal,
                    p.titulo,
                    p.cliente_adv_nome,
                    p.cliente_adv_doc,
                    p.cpf_cnpj_vinculado,
                ]);
            }),
        [processos, search, faseFilter, clienteFilter],
    );

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        router.post(
            '/portal/processos',
            {
                ...form.data,
                cliente_advogado_id: form.data.cliente_advogado_id
                    ? Number(form.data.cliente_advogado_id)
                    : null,
            },
            {
                onSuccess: () => {
                    setModalOpen(false);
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
                subtitle="Cadastre processos, vincule a clientes pelo CPF/CNPJ, acompanhe movimentações e comentários."
            >
                <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                    <Link
                        href="/portal/clientes-adv"
                        className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        Gerenciar Clientes (CPF/CNPJ) →
                    </Link>
                    <button
                        type="button"
                        onClick={() => setModalOpen(true)}
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Cadastrar Processo
                    </button>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar CNJ, tribunal, título, cliente ou CPF/CNPJ..."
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
                                    <th className="px-4 py-3 font-semibold">Cliente Vinculado</th>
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
                                                        <p className="font-semibold text-slate-900">
                                                            {p.cliente_adv_nome}
                                                        </p>
                                                        <p className="font-mono text-[10px] text-slate-500">
                                                            {p.cliente_adv_doc || p.cpf_cnpj_vinculado}
                                                        </p>
                                                    </>
                                                ) : p.cpf_cnpj_vinculado ? (
                                                    <span className="font-mono text-[11px] text-amber-700">
                                                        CPF/CNPJ: {p.cpf_cnpj_vinculado} (aguardando cadastro)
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
                            className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl bg-white p-6 shadow-xl"
                        >
                            <h2 className="text-base font-semibold text-slate-900">Cadastrar Novo Processo</h2>
                            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Número CNJ *
                                    </label>
                                    <input
                                        type="text"
                                        required
                                        value={form.data.numero_cnj}
                                        onChange={(e) => form.setData('numero_cnj', e.target.value)}
                                        placeholder="5058629-59.2026.4.04.7100"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Cliente (Seleção Direta)
                                    </label>
                                    <select
                                        value={form.data.cliente_advogado_id}
                                        onChange={(e) => form.setData('cliente_advogado_id', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="">Vincular via CPF/CNPJ abaixo...</option>
                                        {clientesOpts.map((c) => (
                                            <option key={c.id} value={c.id}>
                                                {c.nome} {c.cpf_cnpj ? `(${c.cpf_cnpj})` : ''}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Ou Vincular por CPF/CNPJ
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.cpf_cnpj_vinculado}
                                        onChange={(e) => form.setData('cpf_cnpj_vinculado', e.target.value)}
                                        placeholder="CPF ou CNPJ do cliente"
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
                                        Tribunal (opcional)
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
                                        Título / Ação (opcional)
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.titulo}
                                        onChange={(e) => form.setData('titulo', e.target.value)}
                                        placeholder="Ex: Ação de Cobrança"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="flex items-center gap-2 rounded-xl border border-indigo-200 bg-indigo-50/70 p-3 text-xs font-medium text-indigo-900">
                                        <input
                                            type="checkbox"
                                            checked={form.data.sincronizar_agora}
                                            onChange={(e) => form.setData('sincronizar_agora', e.target.checked)}
                                            className="rounded border-indigo-300"
                                        />
                                        Sincronizar movimentações automaticamente (DataJud + DJEN) após salvar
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
                                    className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                                >
                                    Salvar Processo
                                </button>
                            </div>
                        </form>
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
