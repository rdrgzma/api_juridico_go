import { Head, router, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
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

    function handleCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/admins', {
            onSuccess: () => form.reset(),
        });
    }

    function handleToggle(id: number) {
        router.patch(`/admin/admins/${id}`);
    }

    return (
        <>
            <Head title="Administradores — Painel Admin" />

            <AdminLayout title="Contas Administrativas" subtitle="Cadastre ou suspenda operadores do painel /admin.">
                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                    <h2 className="text-sm font-semibold text-slate-900">Novo Administrador</h2>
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
                                {admins.map((a) => (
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
                                            <button
                                                type="button"
                                                onClick={() => handleToggle(a.id)}
                                                className="rounded-lg border border-slate-200 px-3 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                            >
                                                {a.ativo ? 'Desativar' : 'Reativar'}
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </div>
            </AdminLayout>
        </>
    );
}
