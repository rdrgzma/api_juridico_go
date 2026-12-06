import { Head, Link } from '@inertiajs/react';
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
                                {usos.map((u) => (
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
                                ))}
                            </tbody>
                        </table>
                    </div>
                </div>
            </AdminLayout>
        </>
    );
}
