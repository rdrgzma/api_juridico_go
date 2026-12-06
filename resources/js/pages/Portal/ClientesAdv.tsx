import { Head, Link, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';

interface ClienteAdvRow {
    id: number;
    nome: string;
    razao_social: string;
    cpf_cnpj: string;
    cpf: string;
    cnpj: string;
    tipo_pessoa: 'PF' | 'PJ' | 'AMBOS';
    email: string;
    telefone: string;
    observacoes: string;
    ativo: boolean;
    total_processos: number;
}

interface Props {
    clientesAdv: ClienteAdvRow[];
}

const TIPO_LABEL: Record<string, { label: string; cls: string }> = {
    PF: { label: 'PF', cls: 'bg-slate-100 text-slate-700' },
    PJ: { label: 'PJ', cls: 'bg-indigo-100 text-indigo-800' },
    AMBOS: { label: 'PF + PJ', cls: 'bg-emerald-100 text-emerald-800' },
};

export default function ClientesAdv({ clientesAdv }: Props) {
    const [modalOpen, setModalOpen] = useState(false);
    const [editId, setEditId] = useState<number | null>(null);
    const [search, setSearch] = useState('');
    const [tipoFilter, setTipoFilter] = useState('');

    const form = useForm({
        nome: '',
        razao_social: '',
        cpf: '',
        cnpj: '',
        cpf_cnpj: '',
        tipo_pessoa: 'PF' as 'PF' | 'PJ' | 'AMBOS',
        email: '',
        telefone: '',
        observacoes: '',
        ativo: true,
    });

    const filtered = useMemo(
        () =>
            clientesAdv.filter((c) => {
                if (tipoFilter && c.tipo_pessoa !== tipoFilter) return false;
                return matchesSearch(search, [
                    c.nome,
                    c.razao_social,
                    c.cpf,
                    c.cnpj,
                    c.cpf_cnpj,
                    c.email,
                    c.telefone,
                    c.observacoes,
                ]);
            }),
        [clientesAdv, search, tipoFilter],
    );

    function openNew() {
        setEditId(null);
        form.setData({
            nome: '',
            razao_social: '',
            cpf: '',
            cnpj: '',
            cpf_cnpj: '',
            tipo_pessoa: 'PF',
            email: '',
            telefone: '',
            observacoes: '',
            ativo: true,
        });
        setModalOpen(true);
    }

    function openEdit(c: ClienteAdvRow) {
        setEditId(c.id);
        form.setData({
            nome: c.nome,
            razao_social: c.razao_social || '',
            cpf: c.cpf || (c.tipo_pessoa === 'PF' ? c.cpf_cnpj : ''),
            cnpj: c.cnpj || (c.tipo_pessoa === 'PJ' ? c.cpf_cnpj : ''),
            cpf_cnpj: c.cpf_cnpj || '',
            tipo_pessoa: (c.tipo_pessoa || 'PF') as 'PF' | 'PJ' | 'AMBOS',
            email: c.email || '',
            telefone: c.telefone || '',
            observacoes: c.observacoes || '',
            ativo: c.ativo,
        });
        setModalOpen(true);
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        if (editId) {
            form.put(`/portal/clientes-adv/${editId}`, {
                onSuccess: () => setModalOpen(false),
            });
        } else {
            form.post('/portal/clientes-adv', {
                onSuccess: () => setModalOpen(false),
            });
        }
    }

    const showCPF = form.data.tipo_pessoa === 'PF' || form.data.tipo_pessoa === 'AMBOS';
    const showCNPJ = form.data.tipo_pessoa === 'PJ' || form.data.tipo_pessoa === 'AMBOS';

    return (
        <>
            <Head title="Meus Clientes — Portal do Cliente" />

            <PortalLayout
                title="Clientes do Escritório"
                subtitle="Cadastre clientes como Pessoa Física, Pessoa Jurídica ou ambos (PF + PJ) e vincule processos automaticamente."
            >
                <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                    <Link
                        href="/portal/processos"
                        className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        Ir para Carteira de Processos →
                    </Link>
                    <button
                        type="button"
                        onClick={openNew}
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Novo Cliente
                    </button>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar nome, razão social, CPF, CNPJ ou e-mail..."
                        filters={[
                            {
                                key: 'tipo',
                                label: 'Tipo',
                                value: tipoFilter,
                                onChange: setTipoFilter,
                                options: [
                                    { value: 'PF', label: 'Somente PF' },
                                    { value: 'PJ', label: 'Somente PJ' },
                                    { value: 'AMBOS', label: 'PF + PJ (Ambos)' },
                                ],
                            },
                        ]}
                        totalCount={clientesAdv.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Cliente / Razão Social</th>
                                    <th className="px-4 py-3 font-semibold">Documentos (CPF / CNPJ)</th>
                                    <th className="px-4 py-3 font-semibold">Contato</th>
                                    <th className="px-4 py-3 font-semibold">Processos</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum cliente cadastrado ainda.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((c) => {
                                        const tm = TIPO_LABEL[c.tipo_pessoa] ?? TIPO_LABEL.PF;
                                        return (
                                            <tr key={c.id}>
                                                <td className="px-4 py-3">
                                                    <div className="flex flex-wrap items-center gap-2">
                                                        <span className="font-semibold text-slate-900">{c.nome}</span>
                                                        <span
                                                            className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${tm.cls}`}
                                                        >
                                                            {tm.label}
                                                        </span>
                                                    </div>
                                                    {c.razao_social && c.razao_social !== c.nome && (
                                                        <p className="text-[11px] text-slate-500">
                                                            PJ: {c.razao_social}
                                                        </p>
                                                    )}
                                                </td>
                                                <td className="px-4 py-3 font-mono text-[11px] text-slate-700">
                                                    {c.cpf && <p>PF: {c.cpf}</p>}
                                                    {c.cnpj && <p>PJ: {c.cnpj}</p>}
                                                    {!c.cpf && !c.cnpj && <p>{c.cpf_cnpj || '—'}</p>}
                                                </td>
                                                <td className="px-4 py-3 text-slate-600">
                                                    <p>{c.email || '—'}</p>
                                                    {c.telefone && (
                                                        <p className="text-[11px] text-slate-400">{c.telefone}</p>
                                                    )}
                                                </td>
                                                <td className="px-4 py-3">
                                                    <span className="rounded-full bg-indigo-50 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-700">
                                                        {c.total_processos} processo(s)
                                                    </span>
                                                </td>
                                                <td className="px-4 py-3 text-right">
                                                    <div className="flex flex-wrap justify-end gap-1.5">
                                                        <button
                                                            type="button"
                                                            onClick={() => openEdit(c)}
                                                            className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Editar
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => {
                                                                if (window.confirm(`Remover "${c.nome}"?`)) {
                                                                    router.delete(`/portal/clientes-adv/${c.id}`);
                                                                }
                                                            }}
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

                {modalOpen && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <form
                            onSubmit={handleSubmit}
                            className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl bg-white p-6 shadow-xl"
                        >
                            <h2 className="text-base font-semibold text-slate-900">
                                {editId ? 'Editar Cliente do Escritório' : 'Novo Cliente do Escritório'}
                            </h2>
                            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Enquadramento (PF / PJ / Ambos)
                                    </label>
                                    <select
                                        value={form.data.tipo_pessoa}
                                        onChange={(e) =>
                                            form.setData('tipo_pessoa', e.target.value as 'PF' | 'PJ' | 'AMBOS')
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="PF">Pessoa Física (CPF)</option>
                                        <option value="PJ">Pessoa Jurídica (CNPJ)</option>
                                        <option value="AMBOS">Pessoa Física e Jurídica (PF + PJ)</option>
                                    </select>
                                </div>

                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Nome Completo / Principal *
                                    </label>
                                    <input
                                        type="text"
                                        required
                                        value={form.data.nome}
                                        onChange={(e) => form.setData('nome', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>

                                {showCNPJ && (
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs font-medium text-slate-700">
                                            Razão Social / Nome Empresarial (PJ)
                                        </label>
                                        <input
                                            type="text"
                                            value={form.data.razao_social}
                                            onChange={(e) => form.setData('razao_social', e.target.value)}
                                            placeholder="Ex: Empresa ABC Ltda"
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                        />
                                    </div>
                                )}

                                {showCPF && (
                                    <div className={showCNPJ ? '' : 'sm:col-span-2'}>
                                        <label className="block text-xs font-medium text-slate-700">CPF (PF)</label>
                                        <input
                                            type="text"
                                            value={form.data.cpf}
                                            onChange={(e) => form.setData('cpf', e.target.value)}
                                            placeholder="000.000.000-00"
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                        />
                                    </div>
                                )}

                                {showCNPJ && (
                                    <div className={showCPF ? '' : 'sm:col-span-2'}>
                                        <label className="block text-xs font-medium text-slate-700">
                                            CNPJ (PJ)
                                        </label>
                                        <input
                                            type="text"
                                            value={form.data.cnpj}
                                            onChange={(e) => form.setData('cnpj', e.target.value)}
                                            placeholder="00.000.000/0001-00"
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                        />
                                    </div>
                                )}

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">E-mail</label>
                                    <input
                                        type="email"
                                        value={form.data.email}
                                        onChange={(e) => form.setData('email', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Telefone / WhatsApp
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.telefone}
                                        onChange={(e) => form.setData('telefone', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">Observações</label>
                                    <textarea
                                        rows={2}
                                        value={form.data.observacoes}
                                        onChange={(e) => form.setData('observacoes', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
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
                                    disabled={form.processing}
                                    className="inline-flex items-center gap-2 rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                                >
                                    {form.processing && (
                                        <span className="h-3 w-3 animate-spin rounded-full border-2 border-white border-t-transparent" />
                                    )}
                                    <span>{form.processing ? 'Salvando...' : 'Salvar Cliente'}</span>
                                </button>
                            </div>
                        </form>
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
