import { Head, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import AdminLayout from '../../layouts/AdminLayout';

interface UsoRow {
    id: number;
    momento: string;
    metodo: string;
    caminho: string;
    rota: string;
    status: number | null;
    ms: number | null;
    ip: string;
    cobrado: boolean;
    cliente?: { id: number; nome: string } | null;
}

interface Props {
    usos: UsoRow[];
    somenteCobrados: boolean;
}

export default function Usos({ usos, somenteCobrados }: Props) {
    const [search, setSearch] = useState('');
    const [metodoFilter, setMetodoFilter] = useState('');
    const [statusFilter, setStatusFilter] = useState('');

    const metodoOptions = useMemo(() => {
        const uniq = Array.from(new Set(usos.map((u) => u.metodo).filter(Boolean)));
        return uniq.map((m) => ({ value: m, label: m }));
    }, [usos]);

    const filtered = useMemo(
        () =>
            usos.filter((u) => {
                if (metodoFilter && u.metodo !== metodoFilter) return false;
                const st = u.status ?? 0;
                if (statusFilter === '2xx' && !(st >= 200 && st < 300)) return false;
                if (statusFilter === '4xx' && !(st >= 400 && st < 500)) return false;
                if (statusFilter === '5xx' && !(st >= 500)) return false;
                return matchesSearch(search, [u.cliente?.nome, u.metodo, u.caminho, u.rota, u.ip, st]);
            }),
        [usos, search, metodoFilter, statusFilter],
    );

    return (
        <>
            <Head title="Usos Globais — Painel Admin" />

            <AdminLayout title="Extrato Global de Uso da API" subtitle="Últimas 150 requisições de todos os clientes.">
                <div className="mb-4 flex gap-2">
                    <Link
                        href="/admin/usos"
                        className={`rounded-lg px-3 py-1.5 text-xs font-medium ${
                            !somenteCobrados
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700'
                        }`}
                    >
                        Todas
                    </Link>
                    <Link
                        href="/admin/usos?somente_cobrados=1"
                        className={`rounded-lg px-3 py-1.5 text-xs font-medium ${
                            somenteCobrados
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700'
                        }`}
                    >
                        Somente Cobradas
                    </Link>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar cliente, rota, método ou status..."
                        filters={[
                            {
                                key: 'metodo',
                                label: 'Método',
                                value: metodoFilter,
                                onChange: setMetodoFilter,
                                options: metodoOptions,
                            },
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: '2xx', label: '2xx Sucesso' },
                                    { value: '4xx', label: '4xx Cliente' },
                                    { value: '5xx', label: '5xx Servidor' },
                                ],
                            },
                        ]}
                        totalCount={usos.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Momento</th>
                                    <th className="px-4 py-3 font-semibold">Cliente</th>
                                    <th className="px-4 py-3 font-semibold">Rota</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 font-semibold">Latência</th>
                                    <th className="px-4 py-3 font-semibold">Cota</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={6} className="px-4 py-8 text-center text-slate-500">
                                            Nenhuma requisição encontrada para este filtro.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((u) => (
                                    <tr key={u.id}>
                                        <td className="px-4 py-2.5 whitespace-nowrap text-slate-500">
                                            {new Date(u.momento).toLocaleString('pt-BR')}
                                        </td>
                                        <td className="px-4 py-2.5 font-medium text-slate-900">
                                            {u.cliente?.nome ?? 'Interno'}
                                        </td>
                                        <td className="px-4 py-2.5 font-mono text-[11px] text-slate-700">
                                            <span className="mr-1 font-bold text-indigo-700">{u.metodo}</span>
                                            {u.caminho || u.rota}
                                        </td>
                                        <td className="px-4 py-2.5 font-semibold text-slate-800">{u.status ?? '—'}</td>
                                        <td className="px-4 py-2.5 text-slate-600">
                                            {u.ms !== null ? `${u.ms} ms` : '—'}
                                        </td>
                                        <td className="px-4 py-2.5">
                                            {u.cobrado ? (
                                                <span className="font-semibold text-emerald-700">-1</span>
                                            ) : (
                                                <span className="text-slate-400">0</span>
                                            )}
                                        </td>
                                    </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>
            </AdminLayout>
        </>
    );
}
