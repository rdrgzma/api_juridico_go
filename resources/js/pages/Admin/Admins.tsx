import { Head, router, useForm } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import type { FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import AdminLayout from '../../layouts/AdminLayout';

interface AdminUser {
    id: number;
    name: string;
    email: string;
    ativo: boolean;
    ultimo_login: string | null;
}

interface Props {
    admins: AdminUser[];
}

export default function Admins({ admins }: Props) {
    const form = useForm({
        name: '',
        email: '',
        password: '',
    });

    const [editingId, setEditingId] = useState<number | null>(null);
    const [search, setSearch] = useState('');
    const [statusFilter, setStatusFilter] = useState('');

    const filtered = useMemo(
        () =>
            admins.filter((a) => {
                if (statusFilter === 'ativo' && !a.ativo) return false;
                if (statusFilter === 'inativo' && a.ativo) return false;
                return matchesSearch(search, [a.name, a.email]);
            }),
        [admins, search, statusFilter],
    );
    const editForm = useForm({
        name: '',
        email: '',
        password: '',
    });

    function handleCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/admins', {
            onSuccess: () => form.reset(),
        });
    }

    function startEdit(a: AdminUser) {
        setEditingId(a.id);
        editForm.setData({
            name: a.name,
            email: a.email,
            password: '',
        });
    }

    function handleUpdate(e: FormEvent) {
        e.preventDefault();
        if (!editingId) return;
        editForm.put(`/admin/admins/${editingId}`, {
            onSuccess: () => setEditingId(null),
        });
    }

    function handleToggle(id: number) {
        router.patch(`/admin/admins/${id}`);
    }

    return (
        <>
            <Head title="Colaboradores & Admins — Painel Admin" />

            <AdminLayout
                title="Colaboradores & Contas Administrativas"
                subtitle="Cadastre, edite e-mail/senha ou suspenda colaboradores e operadores do painel /admin."
            >
                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                    <h2 className="text-sm font-semibold text-slate-900">Novo Colaborador / Administrador</h2>
                    <form onSubmit={handleCreate} className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-12">
                        <div className="sm:col-span-4">
                            <input
                                type="text"
                                required
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                placeholder="Nome completo"
                                className="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                            />
                            {form.errors.name && <p className="mt-1 text-xs text-rose-600">{form.errors.name}</p>}
                        </div>
                        <div className="sm:col-span-4">
                            <input
                                type="email"
                                required
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                placeholder="admin@empresa.com.br"
                                className="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                            />
                            {form.errors.email && <p className="mt-1 text-xs text-rose-600">{form.errors.email}</p>}
                        </div>
                        <div className="sm:col-span-2">
                            <input
                                type="password"
                                required
                                value={form.data.password}
                                onChange={(e) => form.setData('password', e.target.value)}
                                placeholder="Senha (6+)"
                                className="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                            />
                            {form.errors.password && (
                                <p className="mt-1 text-xs text-rose-600">{form.errors.password}</p>
                            )}
                        </div>
                        <div className="sm:col-span-2">
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="w-full rounded-xl bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800"
                            >
                                Criar
                            </button>
                        </div>
                    </form>
                </div>

                <div className="mt-6 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar colaborador por nome ou e-mail..."
                        filters={[
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: 'ativo', label: 'Ativo' },
                                    { value: 'inativo', label: 'Inativo' },
                                ],
                            },
                        ]}
                        totalCount={admins.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Nome</th>
                                    <th className="px-4 py-3 font-semibold">E-mail</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 font-semibold">Último Login</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum colaborador encontrado.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((a) => (
                                    <tr key={a.id}>
                                        <td className="px-4 py-3 font-semibold text-slate-900">{a.name}</td>
                                        <td className="px-4 py-3 text-slate-700">{a.email}</td>
                                        <td className="px-4 py-3">
                                            <span
                                                className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                                                    a.ativo
                                                        ? 'bg-emerald-100 text-emerald-800'
                                                        : 'bg-rose-100 text-rose-700'
                                                }`}
                                            >
                                                {a.ativo ? 'Ativo' : 'Inativo'}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3 text-slate-500">
                                            {a.ultimo_login
                                                ? new Date(a.ultimo_login).toLocaleString('pt-BR')
                                                : 'Nunca'}
                                        </td>
                                        <td className="px-4 py-3 text-right">
                                            <div className="inline-flex items-center gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() => startEdit(a)}
                                                    className="rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-1 text-xs font-medium text-indigo-700 hover:bg-indigo-100"
                                                >
                                                    Editar
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => handleToggle(a.id)}
                                                    className="rounded-lg border border-slate-200 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                >
                                                    {a.ativo ? 'Desativar' : 'Reativar'}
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

                {editingId !== null && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/50 p-4">
                        <form
                            onSubmit={handleUpdate}
                            className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl"
                        >
                            <h3 className="text-base font-semibold text-slate-900">
                                Editar Colaborador / Admin
                            </h3>
                            <div className="mt-4 space-y-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Nome</label>
                                    <input
                                        type="text"
                                        required
                                        value={editForm.data.name}
                                        onChange={(e) => editForm.setData('name', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">E-mail</label>
                                    <input
                                        type="email"
                                        required
                                        value={editForm.data.email}
                                        onChange={(e) => editForm.setData('email', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Nova Senha (opcional)
                                    </label>
                                    <input
                                        type="password"
                                        minLength={6}
                                        value={editForm.data.password}
                                        onChange={(e) => editForm.setData('password', e.target.value)}
                                        placeholder="Deixe em branco para manter"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                                    />
                                </div>
                            </div>
                            <div className="mt-5 flex justify-end gap-2">
                                <button
                                    type="button"
                                    onClick={() => setEditingId(null)}
                                    className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    Cancelar
                                </button>
                                <button
                                    type="submit"
                                    disabled={editForm.processing}
                                    className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500"
                                >
                                    Salvar Alterações
                                </button>
                            </div>
                        </form>
                    </div>
                )}
            </AdminLayout>
        </>
    );
}
