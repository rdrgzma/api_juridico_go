import { Head, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';

interface UsoRecord {
    id: number;
    chave_id: number | null;
    momento: string;
    metodo: string;
    rota: string;
    caminho: string;
    status: number | null;
    ms: number | null;
    ip: string;
    cobravel: boolean;
    cobrado: boolean;
}

interface Props {
    usos: UsoRecord[];
    somenteCobrados: boolean;
}

export default function Usos({ usos, somenteCobrados }: Props) {
    const [search, setSearch] = useState('');
    const [origemFilter, setOrigemFilter] = useState('');
    const [statusFilter, setStatusFilter] = useState('');

    const filtered = useMemo(
        () =>
            usos.filter((u) => {
                const isWeb = u.chave_id === null || u.caminho.startsWith('/portal/web');
                if (origemFilter === 'web' && !isWeb) return false;
                if (origemFilter === 'api' && isWeb) return false;
                const st = u.status ?? 0;
                if (statusFilter === '2xx' && !(st >= 200 && st < 300)) return false;
                if (statusFilter === '4xx' && !(st >= 400 && st < 500)) return false;
                if (statusFilter === '5xx' && !(st >= 500)) return false;
                return matchesSearch(search, [u.metodo, u.rota, u.caminho, u.ip, st]);
            }),
        [usos, search, origemFilter, statusFilter],
    );

    return (
        <>
            <Head title="Histórico de Uso — Portal do Cliente" />

            <PortalLayout
                title="Histórico de Requisições"
                subtitle="Últimas 100 consultas realizadas pela Área Web e pelas suas chaves de API."
            >
                <div className="mb-4 flex items-center gap-2">
                    <Link
                        href="/portal/usos"
                        className={`rounded-lg px-3 py-1.5 text-xs font-medium ${
                            !somenteCobrados
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        }`}
                    >
                        Todas as requisições
                    </Link>
                    <Link
                        href="/portal/usos?somente_cobrados=1"
                        className={`rounded-lg px-3 py-1.5 text-xs font-medium ${
                            somenteCobrados
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        }`}
                    >
                        Somente cobradas da cota
                    </Link>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar rota, método, IP ou status..."
                        filters={[
                            {
                                key: 'origem',
                                label: 'Origem',
                                value: origemFilter,
                                onChange: setOrigemFilter,
                                options: [
                                    { value: 'web', label: 'Área Web' },
                                    { value: 'api', label: 'API' },
                                ],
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
                                    <th className="px-4 py-3 font-semibold">Origem</th>
                                    <th className="px-4 py-3 font-semibold">Método / Rota</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 font-semibold">Latência</th>
                                    <th className="px-4 py-3 font-semibold">Cota</th>
                                    <th className="px-4 py-3 font-semibold">IP</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={7} className="px-4 py-8 text-center text-slate-500">
                                            Nenhuma requisição registrada neste filtro.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((u) => {
                                        const st = u.status ?? 0;
                                        const isWeb = u.chave_id === null || u.caminho.startsWith('/portal/web');
                                        const badgeColor =
                                            st >= 200 && st < 300
                                                ? 'bg-emerald-100 text-emerald-800'
                                                : st >= 400 && st < 500
                                                  ? 'bg-amber-100 text-amber-800'
                                                  : 'bg-rose-100 text-rose-800';
                                        return (
                                            <tr key={u.id}>
                                                <td className="px-4 py-2.5 whitespace-nowrap text-slate-600">
                                                    {new Date(u.momento).toLocaleString('pt-BR')}
                                                </td>
                                                <td className="px-4 py-2.5">
                                                    <span
                                                        className={`inline-flex rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                            isWeb
                                                                ? 'bg-indigo-100 text-indigo-800'
                                                                : 'bg-slate-100 text-slate-700'
                                                        }`}
                                                    >
                                                        {isWeb ? 'Web' : 'API'}
                                                    </span>
                                                </td>
                                                <td className="px-4 py-2.5 font-mono text-[11px] text-slate-900">
                                                    <span className="mr-1.5 font-bold text-indigo-700">
                                                        {u.metodo}
                                                    </span>
                                                    {u.caminho || u.rota}
                                                </td>
                                                <td className="px-4 py-2.5">
                                                    <span
                                                        className={`inline-flex rounded-full px-2 py-0.5 text-[11px] font-semibold ${badgeColor}`}
                                                    >
                                                        {st || '—'}
                                                    </span>
                                                </td>
                                                <td className="px-4 py-2.5 text-slate-600">
                                                    {u.ms !== null ? `${u.ms} ms` : '—'}
                                                </td>
                                                <td className="px-4 py-2.5">
                                                    {u.cobrado ? (
                                                        <span className="font-semibold text-emerald-700">
                                                            -1 cota
                                                        </span>
                                                    ) : (
                                                        <span className="text-slate-400">Gratuita</span>
                                                    )}
                                                </td>
                                                <td className="px-4 py-2.5 font-mono text-[11px] text-slate-500">
                                                    {u.ip || '—'}
                                                </td>
                                            </tr>
                                        );
                                    })
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>
            </PortalLayout>
        </>
    );
}
