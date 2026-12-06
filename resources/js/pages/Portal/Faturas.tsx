import { Head } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';
import { formatBRL } from '../../lib/csrf';

interface Fatura {
    id: number;
    plano_slug: string;
    provider: string;
    invoice_url: string;
    boleto_url: string;
    pix_copia_cola: string;
    valor_centavos: number;
    status: string;
    competencia: string;
    descricao: string;
    vencimento_em: string | null;
    pago_em: string | null;
}

interface Props {
    faturas: Fatura[];
    resumo: {
        plano: string;
        valor_mensal_centavos: number;
        billing_status: string;
        total_pago_centavos: number;
        total_aberto_centavos: number;
    };
}

const STATUS_BADGE: Record<string, { label: string; cls: string }> = {
    pendente: { label: 'Em Aberto', cls: 'bg-amber-100 text-amber-800' },
    pago: { label: 'Pago', cls: 'bg-emerald-100 text-emerald-800' },
    vencida: { label: 'Vencida', cls: 'bg-rose-100 text-rose-800' },
    cancelada: { label: 'Cancelada', cls: 'bg-slate-100 text-slate-500' },
};

export default function Faturas({ faturas, resumo }: Props) {
    const [search, setSearch] = useState('');
    const [statusFilter, setStatusFilter] = useState('');
    const [copiedId, setCopiedId] = useState<number | null>(null);

    const filtered = useMemo(
        () =>
            faturas.filter((f) => {
                if (statusFilter && f.status !== statusFilter) return false;
                return matchesSearch(search, [f.competencia, f.descricao, f.plano_slug, f.provider]);
            }),
        [faturas, search, statusFilter],
    );

    async function handleCopyPix(f: Fatura) {
        await navigator.clipboard.writeText(f.pix_copia_cola);
        setCopiedId(f.id);
        setTimeout(() => setCopiedId(null), 2000);
    }

    return (
        <>
            <Head title="Minhas Faturas — Portal do Cliente" />

            <PortalLayout
                title="Minhas Faturas"
                subtitle="Consulte seu histórico financeiro, boletos, links de pagamento e comprovantes."
            >
                <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">Plano Atual</p>
                        <p className="mt-1 text-xl font-bold uppercase text-slate-900">
                            {resumo?.plano || '—'}
                        </p>
                        <p className="mt-0.5 text-xs text-slate-500">
                            {formatBRL((resumo?.valor_mensal_centavos ?? 0) / 100)}/mês
                        </p>
                    </div>
                    <div className="rounded-2xl border border-amber-200 bg-amber-50/50 p-5 shadow-xs">
                        <p className="text-xs font-medium text-amber-700">Total em Aberto</p>
                        <p className="mt-1 text-2xl font-bold text-amber-800">
                            {formatBRL((resumo?.total_aberto_centavos ?? 0) / 100)}
                        </p>
                    </div>
                    <div className="rounded-2xl border border-emerald-200 bg-emerald-50/50 p-5 shadow-xs">
                        <p className="text-xs font-medium text-emerald-700">Total Pago</p>
                        <p className="mt-1 text-2xl font-bold text-emerald-800">
                            {formatBRL((resumo?.total_pago_centavos ?? 0) / 100)}
                        </p>
                    </div>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar competência, descrição ou plano..."
                        filters={[
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: 'pendente', label: 'Em Aberto' },
                                    { value: 'pago', label: 'Pago' },
                                    { value: 'vencida', label: 'Vencida' },
                                    { value: 'cancelada', label: 'Cancelada' },
                                ],
                            },
                        ]}
                        totalCount={faturas.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Competência / Descrição</th>
                                    <th className="px-4 py-3 font-semibold">Valor</th>
                                    <th className="px-4 py-3 font-semibold">Vencimento</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 text-right font-semibold">Pagamento</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            Nenhuma fatura encontrada para sua conta.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((f) => {
                                        const st = STATUS_BADGE[f.status] ?? STATUS_BADGE.pendente;
                                        return (
                                            <tr key={f.id}>
                                                <td className="px-4 py-3">
                                                    <p className="font-semibold text-slate-900">
                                                        {f.competencia || `Fatura #${f.id}`}
                                                    </p>
                                                    <p className="text-[11px] text-slate-500">{f.descricao}</p>
                                                </td>
                                                <td className="px-4 py-3 font-semibold text-slate-900">
                                                    {formatBRL(f.valor_centavos / 100)}
                                                </td>
                                                <td className="px-4 py-3 whitespace-nowrap text-slate-600">
                                                    {f.vencimento_em
                                                        ? new Date(f.vencimento_em).toLocaleDateString('pt-BR')
                                                        : '—'}
                                                </td>
                                                <td className="px-4 py-3">
                                                    <span
                                                        className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${st.cls}`}
                                                    >
                                                        {st.label}
                                                    </span>
                                                    {f.pago_em && (
                                                        <p className="mt-0.5 text-[10px] text-slate-400">
                                                            Pago em{' '}
                                                            {new Date(f.pago_em).toLocaleDateString('pt-BR')}
                                                        </p>
                                                    )}
                                                </td>
                                                <td className="px-4 py-3 text-right">
                                                    <div className="flex flex-wrap justify-end gap-1.5">
                                                        {f.invoice_url && f.status !== 'pago' && f.status !== 'cancelada' && (
                                                            <a
                                                                href={f.invoice_url}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg bg-indigo-600 px-3 py-1 text-[11px] font-semibold text-white hover:bg-indigo-500"
                                                            >
                                                                Pagar Agora
                                                            </a>
                                                        )}
                                                        {f.boleto_url && f.status !== 'pago' && (
                                                            <a
                                                                href={f.boleto_url}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                            >
                                                                Boleto
                                                            </a>
                                                        )}
                                                        {f.pix_copia_cola && f.status !== 'pago' && (
                                                            <button
                                                                type="button"
                                                                onClick={() => handleCopyPix(f)}
                                                                className="rounded-lg border border-emerald-200 px-2.5 py-1 text-[11px] font-medium text-emerald-700 hover:bg-emerald-50"
                                                            >
                                                                {copiedId === f.id ? 'PIX Copiado!' : 'Copiar PIX'}
                                                            </button>
                                                        )}
                                                        {f.status === 'pago' && f.invoice_url && (
                                                            <a
                                                                href={f.invoice_url}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                            >
                                                                Comprovante
                                                            </a>
                                                        )}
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
            </PortalLayout>
        </>
    );
}
