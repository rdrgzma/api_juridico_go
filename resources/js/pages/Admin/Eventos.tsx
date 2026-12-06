import { Head } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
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
    const [search, setSearch] = useState('');
    const [acaoFilter, setAcaoFilter] = useState('');

    const acaoOptions = useMemo(() => {
        const uniq = Array.from(new Set(eventos.map((e) => e.acao).filter(Boolean)));
        return uniq.map((a) => ({ value: a, label: a }));
    }, [eventos]);

    const filtered = useMemo(
        () =>
            eventos.filter((ev) => {
                if (acaoFilter && ev.acao !== acaoFilter) return false;
                return matchesSearch(search, [ev.user_email, ev.acao, ev.alvo, ev.detalhe, ev.ip]);
            }),
        [eventos, search, acaoFilter],
    );

    return (
        <>
            <Head title="Auditoria — Painel Admin" />

            <AdminLayout title="Trilha de Auditoria" subtitle="Histórico completo de eventos administrativos e de segurança.">
                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar usuário, ação, alvo, detalhe ou IP..."
                        filters={[
                            {
                                key: 'acao',
                                label: 'Ação',
                                value: acaoFilter,
                                onChange: setAcaoFilter,
                                options: acaoOptions,
                            },
                        ]}
                        totalCount={eventos.length}
                        filteredCount={filtered.length}
                    />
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
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={6} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum evento encontrado para este filtro.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((ev) => (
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
