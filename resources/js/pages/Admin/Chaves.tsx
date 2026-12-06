import { Head, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import AdminLayout from '../../layouts/AdminLayout';

interface Chave {
    id: number;
    cliente_id: number;
    nome: string;
    prefixo: string;
    revogada_em: string | null;
    ultimo_uso: string | null;
    cliente?: { id: number; nome: string; email: string } | null;
}

interface ClienteOption {
    id: number;
    nome: string;
    email: string;
}

interface Props {
    chaves: Chave[];
    clientes: ClienteOption[];
}

export default function Chaves({ chaves, clientes }: Props) {
    const [search, setSearch] = useState('');
    const [statusFilter, setStatusFilter] = useState('');

    const filtered = useMemo(
        () =>
            chaves.filter((k) => {
                const ativa = k.revogada_em === null;
                if (statusFilter === 'ativa' && !ativa) return false;
                if (statusFilter === 'revogada' && ativa) return false;
                return matchesSearch(search, [k.nome, k.prefixo, k.cliente?.nome, k.cliente?.email]);
            }),
        [chaves, search, statusFilter],
    );

    const form = useForm({
        cliente_id: clientes[0]?.id ?? 0,
        nome: '',
    });

    function handleCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/chaves', {
            onSuccess: () => form.setData('nome', ''),
        });
    }

    function handleRevoke(id: number, nome: string) {
        if (!window.confirm(`Revogar a chave "${nome}"?`)) {
            return;
        }
        router.delete(`/admin/chaves/${id}`);
    }

    return (
        <>
            <Head title="Chaves API — Painel Admin" />

            <AdminLayout title="Chaves de API Globais" subtitle="Emita ou revogue chaves rj_live_... de qualquer cliente.">
                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                    <h2 className="text-sm font-semibold text-slate-900">Emitir Chave para Cliente</h2>
                    <form onSubmit={handleCreate} className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-12">
                        <div className="sm:col-span-5">
                            <select
                                value={form.data.cliente_id}
                                onChange={(e) => form.setData('cliente_id', Number(e.target.value))}
                                className="w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                {clientes.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.nome} ({c.email})
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="sm:col-span-5">
                            <input
                                type="text"
                                required
                                value={form.data.nome}
                                onChange={(e) => form.setData('nome', e.target.value)}
                                placeholder="Nome da chave (ex: Produção CRM)"
                                className="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                            />
                        </div>
                        <div className="sm:col-span-2">
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="w-full rounded-xl bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800"
                            >
                                Emitir
                            </button>
                        </div>
                    </form>
                </div>

                <div className="mt-6 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar cliente, nome ou prefixo..."
                        filters={[
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: 'ativa', label: 'Ativa' },
                                    { value: 'revogada', label: 'Revogada' },
                                ],
                            },
                        ]}
                        totalCount={chaves.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Cliente</th>
                                    <th className="px-4 py-3 font-semibold">Nome</th>
                                    <th className="px-4 py-3 font-semibold">Prefixo</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 font-semibold">Último Uso</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={6} className="px-4 py-8 text-center text-slate-500">
                                            Nenhuma chave encontrada.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((k) => {
                                    const ativa = k.revogada_em === null;
                                    return (
                                        <tr key={k.id}>
                                            <td className="px-4 py-3 font-medium text-slate-900">
                                                {k.cliente?.nome ?? `Cliente #${k.cliente_id}`}
                                            </td>
                                            <td className="px-4 py-3 text-slate-700">{k.nome}</td>
                                            <td className="px-4 py-3 font-mono text-slate-600">{k.prefixo}...</td>
                                            <td className="px-4 py-3">
                                                <span
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                                                        ativa
                                                            ? 'bg-emerald-100 text-emerald-800'
                                                            : 'bg-rose-100 text-rose-700'
                                                    }`}
                                                >
                                                    {ativa ? 'Ativa' : 'Revogada'}
                                                </span>
                                            </td>
                                            <td className="px-4 py-3 text-slate-500">
                                                {k.ultimo_uso
                                                    ? new Date(k.ultimo_uso).toLocaleString('pt-BR')
                                                    : 'Nunca usada'}
                                            </td>
                                            <td className="px-4 py-3 text-right">
                                                {ativa ? (
                                                    <button
                                                        type="button"
                                                        onClick={() => handleRevoke(k.id, k.nome)}
                                                        className="rounded-lg border border-rose-200 px-2.5 py-1 text-xs font-medium text-rose-700 hover:bg-rose-50"
                                                    >
                                                        Revogar
                                                    </button>
                                                ) : (
                                                    <span className="text-slate-400">—</span>
                                                )}
                                            </td>
                                        </tr>
                                    );
                                    })
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>
            </AdminLayout>
        </>
    );
}
