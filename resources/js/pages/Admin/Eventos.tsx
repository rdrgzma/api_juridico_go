import { Head } from '@inertiajs/react';
import AdminLayout from '../../layouts/AdminLayout';

interface EventoRow {
    id: number;
    momento: string;
    user_email: string;
    acao: string;
    alvo: string;
    detalhe: string;
    ip: string;
}

interface Props {
    eventos: EventoRow[];
}

export default function Eventos({ eventos }: Props) {
    return (
        <>
            <Head title="Auditoria — Painel Admin" />

            <AdminLayout title="Trilha de Auditoria" subtitle="Histórico completo de eventos administrativos e de segurança.">
                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Momento</th>
                                    <th className="px-4 py-3 font-semibold">Usuário</th>
                                    <th className="px-4 py-3 font-semibold">Ação</th>
                                    <th className="px-4 py-3 font-semibold">Alvo</th>
                                    <th className="px-4 py-3 font-semibold">Detalhe</th>
                                    <th className="px-4 py-3 font-semibold">IP</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {eventos.map((ev) => (
                                    <tr key={ev.id}>
                                        <td className="px-4 py-2.5 whitespace-nowrap text-slate-500">
                                            {new Date(ev.momento).toLocaleString('pt-BR')}
                                        </td>
                                        <td className="px-4 py-2.5 font-medium text-slate-800">
                                            {ev.user_email || 'sistema'}
                                        </td>
                                        <td className="px-4 py-2.5 font-mono text-[11px] font-semibold text-indigo-700">
                                            {ev.acao}
                                        </td>
                                        <td className="px-4 py-2.5 font-mono text-[11px] text-slate-500">
                                            {ev.alvo || '—'}
                                        </td>
                                        <td className="px-4 py-2.5 text-slate-700">{ev.detalhe}</td>
                                        <td className="px-4 py-2.5 font-mono text-[11px] text-slate-400">
                                            {ev.ip || '—'}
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
