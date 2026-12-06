import { Head, Link, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TabbedModal from '../../components/TabbedModal';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import AdminLayout from '../../layouts/AdminLayout';
import { formatBRL } from '../../lib/csrf';

interface FaturaRow {
    id: number;
    cliente_id: number;
    cliente_nome: string;
    cliente_email: string;
    plano_slug: string;
    provider: string;
    external_id: string;
    invoice_url: string;
    boleto_url: string;
    valor_centavos: number;
    status: string;
    competencia: string;
    descricao: string;
    vencimento_em: string | null;
    pago_em: string | null;
    created_at: string;
}

interface ClienteOpt {
    id: number;
    nome: string;
    email: string;
    plano: string;
    valor_mensal_centavos: number;
    ativo: boolean;
}

interface Props {
    faturas: FaturaRow[];
    clientes: ClienteOpt[];
    resumo: {
        mrr_centavos: number;
        recebido_mes_centavos: number;
        pendente_centavos: number;
        vencido_centavos: number;
        provedor_padrao: string;
    };
}

const STATUS_BADGE: Record<string, { label: string; cls: string }> = {
    pendente: { label: 'Pendente', cls: 'bg-amber-100 text-amber-800' },
    pago: { label: 'Pago', cls: 'bg-emerald-100 text-emerald-800' },
    vencida: { label: 'Vencida', cls: 'bg-rose-100 text-rose-800' },
    cancelada: { label: 'Cancelada', cls: 'bg-slate-100 text-slate-500' },
};

export default function Financeiro({ faturas, clientes, resumo }: Props) {
    const [modalOpen, setModalOpen] = useState(false);
    const [abaModal, setAbaModal] = useState<'cliente' | 'gateway'>('cliente');
    const [search, setSearch] = useState('');
    const [statusFilter, setStatusFilter] = useState('');
    const [providerFilter, setProviderFilter] = useState('');

    const firstCliente = clientes[0];
    const form = useForm({
        cliente_id: firstCliente?.id ?? 0,
        provider: resumo?.provedor_padrao || 'asaas',
        valor_centavos: firstCliente?.valor_mensal_centavos ?? 19900,
        competencia: new Date().toISOString().slice(0, 7),
        vencimento_em: new Date(Date.now() + 5 * 86400000).toISOString().slice(0, 10),
        descricao: '',
    });

    const filtered = useMemo(
        () =>
            faturas.filter((f) => {
                if (statusFilter && f.status !== statusFilter) return false;
                if (providerFilter && f.provider !== providerFilter) return false;
                return matchesSearch(search, [
                    f.cliente_nome,
                    f.cliente_email,
                    f.plano_slug,
                    f.provider,
                    f.competencia,
                    f.descricao,
                    f.external_id,
                ]);
            }),
        [faturas, search, statusFilter, providerFilter],
    );

    function handleSelectCliente(id: number) {
        const cli = clientes.find((c) => c.id === id);
        form.setData({
            ...form.data,
            cliente_id: id,
            valor_centavos: cli ? cli.valor_mensal_centavos : form.data.valor_centavos,
        });
    }

    function handleCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/financeiro/faturas', {
            onSuccess: () => setModalOpen(false),
        });
    }

    return (
        <>
            <Head title="Financeiro — Painel Admin" />

            <AdminLayout
                title="Financeiro & Faturamento"
                subtitle="Acompanhe MRR, recebimentos, inadimplência e emita cobranças via Asaas, Stripe ou manual."
            >
                {/* KPIs */}
                <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-xs font-medium text-slate-500">MRR Previsto (Ativos)</p>
                        <p className="mt-1 text-2xl font-bold text-slate-900">
                            {formatBRL((resumo?.mrr_centavos ?? 0) / 100)}
                        </p>
                    </div>
                    <div className="rounded-2xl border border-emerald-200 bg-emerald-50/50 p-5 shadow-xs">
                        <p className="text-xs font-medium text-emerald-700">Recebido no Mês</p>
                        <p className="mt-1 text-2xl font-bold text-emerald-800">
                            {formatBRL((resumo?.recebido_mes_centavos ?? 0) / 100)}
                        </p>
                    </div>
                    <div className="rounded-2xl border border-amber-200 bg-amber-50/50 p-5 shadow-xs">
                        <p className="text-xs font-medium text-amber-700">A Receber (Pendente)</p>
                        <p className="mt-1 text-2xl font-bold text-amber-800">
                            {formatBRL((resumo?.pendente_centavos ?? 0) / 100)}
                        </p>
                    </div>
                    <div className="rounded-2xl border border-rose-200 bg-rose-50/50 p-5 shadow-xs">
                        <p className="text-xs font-medium text-rose-700">Vencidas / Inadimplência</p>
                        <p className="mt-1 text-2xl font-bold text-rose-800">
                            {formatBRL((resumo?.vencido_centavos ?? 0) / 100)}
                        </p>
                    </div>
                </div>

                <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                    <Link
                        href="/admin/integracoes"
                        className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                        Configurar Asaas &amp; Stripe
                    </Link>
                    <button
                        type="button"
                        onClick={() => setModalOpen(true)}
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Gerar Fatura / Cobrança
                    </button>
                </div>

                {/* Tabela de Faturas */}
                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar cliente, competência, descrição ou ID..."
                        filters={[
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: 'pendente', label: 'Pendente' },
                                    { value: 'pago', label: 'Pago' },
                                    { value: 'vencida', label: 'Vencida' },
                                    { value: 'cancelada', label: 'Cancelada' },
                                ],
                            },
                            {
                                key: 'provider',
                                label: 'Gateway',
                                value: providerFilter,
                                onChange: setProviderFilter,
                                options: [
                                    { value: 'asaas', label: 'Asaas' },
                                    { value: 'stripe', label: 'Stripe' },
                                    { value: 'manual', label: 'Manual' },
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
                                    <th className="px-4 py-3 font-semibold">Cliente</th>
                                    <th className="px-4 py-3 font-semibold">Competência / Descrição</th>
                                    <th className="px-4 py-3 font-semibold">Gateway</th>
                                    <th className="px-4 py-3 font-semibold">Valor</th>
                                    <th className="px-4 py-3 font-semibold">Vencimento</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={7} className="px-4 py-8 text-center text-slate-500">
                                            Nenhuma fatura encontrada.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((f) => {
                                        const st = STATUS_BADGE[f.status] ?? STATUS_BADGE.pendente;
                                        return (
                                            <tr key={f.id}>
                                                <td className="px-4 py-3">
                                                    <p className="font-semibold text-slate-900">{f.cliente_nome}</p>
                                                    <p className="text-[11px] text-slate-500">{f.cliente_email}</p>
                                                </td>
                                                <td className="px-4 py-3">
                                                    <p className="font-medium text-slate-800">{f.competencia || '—'}</p>
                                                    <p className="text-[11px] text-slate-500">{f.descricao}</p>
                                                </td>
                                                <td className="px-4 py-3">
                                                    <span className="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-semibold uppercase text-slate-700">
                                                        {f.provider}
                                                    </span>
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
                                                </td>
                                                <td className="px-4 py-3 text-right">
                                                    <div className="flex flex-wrap justify-end gap-1">
                                                        {f.invoice_url && (
                                                            <a
                                                                href={f.invoice_url}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg border border-indigo-200 bg-indigo-50 px-2 py-1 text-[11px] font-medium text-indigo-700 hover:bg-indigo-100"
                                                            >
                                                                Link
                                                            </a>
                                                        )}
                                                        {f.status !== 'pago' && f.status !== 'cancelada' && (
                                                            <button
                                                                type="button"
                                                                onClick={() =>
                                                                    router.patch(`/admin/financeiro/faturas/${f.id}/pagar`)
                                                                }
                                                                className="rounded-lg border border-emerald-200 px-2 py-1 text-[11px] font-medium text-emerald-700 hover:bg-emerald-50"
                                                            >
                                                                Dar Baixa
                                                            </button>
                                                        )}
                                                        {f.status === 'pendente' && (
                                                            <button
                                                                type="button"
                                                                onClick={() =>
                                                                    router.patch(`/admin/financeiro/faturas/${f.id}/cancelar`)
                                                                }
                                                                className="rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-medium text-slate-600 hover:bg-slate-50"
                                                            >
                                                                Cancelar
                                                            </button>
                                                        )}
                                                        <button
                                                            type="button"
                                                            onClick={() => {
                                                                if (window.confirm('Remover esta fatura?')) {
                                                                    router.delete(`/admin/financeiro/faturas/${f.id}`);
                                                                }
                                                            }}
                                                            className="rounded-lg border border-rose-200 px-2 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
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

                {/* Modal Nova Fatura com Abas */}
                <TabbedModal
                    open={modalOpen}
                    onClose={() => setModalOpen(false)}
                    title="Gerar Nova Fatura / Cobrança"
                    subtitle="Selecione o cliente, ajuste o valor e escolha o gateway de cobrança."
                    maxWidthClass="max-w-lg"
                    tabs={[
                        { id: 'cliente', label: 'Cliente & Valor' },
                        { id: 'gateway', label: 'Gateway & Vencimento' },
                    ]}
                    activeTab={abaModal}
                    onTabChange={(id) => setAbaModal(id as 'cliente' | 'gateway')}
                    onSubmit={handleCreate}
                    processing={form.processing}
                    submitLabel="Emitir Fatura"
                    submitProcessingLabel="Emitindo..."
                >
                    {abaModal === 'cliente' && (
                        <div className="space-y-4">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Cliente *</label>
                                <select
                                    value={form.data.cliente_id}
                                    onChange={(e) => handleSelectCliente(Number(e.target.value))}
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    {clientes.map((c) => (
                                        <option key={c.id} value={c.id}>
                                            {c.nome} ({c.email}) — {formatBRL(c.valor_mensal_centavos / 100)}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Valor (centavos) *
                                    </label>
                                    <input
                                        type="number"
                                        min={100}
                                        value={form.data.valor_centavos}
                                        onChange={(e) =>
                                            form.setData('valor_centavos', Number(e.target.value) || 0)
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Valor (Reais)
                                    </label>
                                    <input
                                        type="number"
                                        min={1}
                                        step="0.01"
                                        value={(form.data.valor_centavos / 100).toFixed(2)}
                                        onChange={(e) => {
                                            const v = Number(e.target.value);
                                            if (!Number.isNaN(v) && v >= 0) {
                                                form.setData('valor_centavos', Math.round(v * 100));
                                            }
                                        }}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                    <p className="mt-1 text-[11px] text-emerald-700">
                                        Total: {formatBRL(form.data.valor_centavos / 100)}
                                    </p>
                                </div>
                            </div>
                        </div>
                    )}

                    {abaModal === 'gateway' && (
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                            <div className="sm:col-span-2">
                                <label className="block text-xs font-medium text-slate-700">Gateway</label>
                                <select
                                    value={form.data.provider}
                                    onChange={(e) => form.setData('provider', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="asaas">Asaas (PIX / Boleto / Cartão)</option>
                                    <option value="stripe">Stripe Checkout</option>
                                    <option value="manual">Manual / Offline</option>
                                </select>
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Competência</label>
                                <input
                                    type="month"
                                    value={form.data.competencia}
                                    onChange={(e) => form.setData('competencia', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Vencimento</label>
                                <input
                                    type="date"
                                    value={form.data.vencimento_em}
                                    onChange={(e) => form.setData('vencimento_em', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <div className="sm:col-span-2">
                                <label className="block text-xs font-medium text-slate-700">
                                    Descrição (opcional)
                                </label>
                                <input
                                    type="text"
                                    value={form.data.descricao}
                                    onChange={(e) => form.setData('descricao', e.target.value)}
                                    placeholder="Assinatura mensal Robô Jurídico"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                        </div>
                    )}
                </TabbedModal>
            </AdminLayout>
        </>
    );
}
