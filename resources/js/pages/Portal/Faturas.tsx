import { Head, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TabbedModal from '../../components/TabbedModal';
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
        pode_gerar_fatura?: boolean;
        gateway_ativo?: boolean;
        asaas_disponivel?: boolean;
        stripe_disponivel?: boolean;
        provedor_padrao?: string;
        competencia_sugerida?: string;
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

    const podeGerar = Boolean(resumo?.pode_gerar_fatura);
    const asaasOK = Boolean(resumo?.asaas_disponivel);
    const stripeOK = Boolean(resumo?.stripe_disponivel);
    const defaultProvider =
        resumo?.provedor_padrao === 'stripe' && stripeOK
            ? 'stripe'
            : asaasOK
              ? 'asaas'
              : stripeOK
                ? 'stripe'
                : 'asaas';

    const [modalGerar, setModalGerar] = useState(false);
    const [abaGerar, setAbaGerar] = useState<'dados' | 'pagamento'>('dados');
    const [faturaAlvo, setFaturaAlvo] = useState<Fatura | null>(null);
    const [pixModalFatura, setPixModalFatura] = useState<Fatura | null>(null);

    const gerarForm = useForm({
        competencia: resumo?.competencia_sugerida || new Date().toISOString().slice(0, 7),
        provider: defaultProvider,
        forma_pagamento: 'UNDEFINED',
        cpf_cnpj: '',
    });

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

    function abrirNovaFatura() {
        setFaturaAlvo(null);
        setAbaGerar('dados');
        gerarForm.setData({
            competencia: resumo?.competencia_sugerida || new Date().toISOString().slice(0, 7),
            provider: defaultProvider,
            forma_pagamento: 'UNDEFINED',
            cpf_cnpj: '',
        });
        setModalGerar(true);
    }

    function abrirPagarExistente(f: Fatura) {
        setFaturaAlvo(f);
        setAbaGerar('pagamento');
        gerarForm.setData({
            competencia: f.competencia || new Date().toISOString().slice(0, 7),
            provider: defaultProvider,
            forma_pagamento: 'UNDEFINED',
            cpf_cnpj: '',
        });
        setModalGerar(true);
    }

    function handleSubmeterCobranca(e: FormEvent) {
        e.preventDefault();
        if (faturaAlvo) {
            router.post(`/portal/faturas/${faturaAlvo.id}/pagar`, gerarForm.data, {
                onSuccess: () => setModalGerar(false),
            });
            return;
        }
        gerarForm.post('/portal/faturas/gerar', {
            onSuccess: () => setModalGerar(false),
        });
    }

    return (
        <>
            <Head title="Minhas Faturas — Portal do Cliente" />

            <PortalLayout
                title="Minhas Faturas"
                subtitle="Consulte seu histórico financeiro, gere novas faturas do seu plano e efetue pagamentos online."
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

                {podeGerar ? (
                    <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-indigo-200 bg-indigo-50/70 p-4">
                        <div className="min-w-0">
                            <p className="text-xs font-bold text-indigo-950">
                                Autoatendimento de Faturas Habilitado
                            </p>
                            <p className="mt-0.5 text-xs text-indigo-800">
                                Gere a cobrança da competência mensal do seu plano ({formatBRL((resumo?.valor_mensal_centavos ?? 0) / 100)}) e pague por PIX, Boleto ou Cartão.
                            </p>
                        </div>
                        <button
                            type="button"
                            onClick={abrirNovaFatura}
                            disabled={(resumo?.valor_mensal_centavos ?? 0) <= 0}
                            className="shrink-0 rounded-xl bg-indigo-600 px-4 py-2.5 text-xs font-semibold text-white shadow-xs hover:bg-indigo-500 disabled:opacity-50"
                        >
                            + Gerar &amp; Pagar Fatura
                        </button>
                    </div>
                ) : (
                    <div className="mb-6 rounded-2xl border border-slate-200 bg-slate-50 px-4 py-3 text-xs text-slate-600">
                        Emissão direta de faturas pelo portal desativada para a sua conta. Caso deseje gerar novas cobranças por aqui, solicite ao administrador.
                    </div>
                )}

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
                                        const emAberto = f.status !== 'pago' && f.status !== 'cancelada';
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
                                                        {emAberto && f.invoice_url && (
                                                            <a
                                                                href={f.invoice_url}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg bg-indigo-600 px-3 py-1 text-[11px] font-semibold text-white hover:bg-indigo-500"
                                                            >
                                                                Pagar Agora
                                                            </a>
                                                        )}
                                                        {emAberto && podeGerar && (!f.invoice_url || f.provider === 'manual') && (
                                                            <button
                                                                type="button"
                                                                onClick={() => abrirPagarExistente(f)}
                                                                className="rounded-lg bg-emerald-600 px-3 py-1 text-[11px] font-semibold text-white hover:bg-emerald-500"
                                                            >
                                                                Gerar Link / PIX
                                                            </button>
                                                        )}
                                                        {f.boleto_url && emAberto && (
                                                            <a
                                                                href={f.boleto_url}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                            >
                                                                Boleto
                                                            </a>
                                                        )}
                                                        {f.pix_copia_cola && emAberto && (
                                                            <>
                                                                <button
                                                                    type="button"
                                                                    onClick={() => setPixModalFatura(f)}
                                                                    className="rounded-lg border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-[11px] font-semibold text-emerald-700 hover:bg-emerald-100"
                                                                >
                                                                    Ver PIX
                                                                </button>
                                                                <button
                                                                    type="button"
                                                                    onClick={() => handleCopyPix(f)}
                                                                    className="rounded-lg border border-emerald-200 px-2.5 py-1 text-[11px] font-medium text-emerald-700 hover:bg-emerald-50"
                                                                >
                                                                    {copiedId === f.id ? 'Copiado!' : 'Copiar PIX'}
                                                                </button>
                                                            </>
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

                {/* Modal Gerar & Pagar Fatura com Abas */}
                <TabbedModal
                    open={modalGerar}
                    onClose={() => setModalGerar(false)}
                    title={faturaAlvo ? `Pagar Fatura #${faturaAlvo.id}` : 'Gerar & Pagar Fatura'}
                    subtitle={
                        faturaAlvo
                            ? `${faturaAlvo.descricao} · ${formatBRL(faturaAlvo.valor_centavos / 100)}`
                            : `Plano ${resumo?.plano?.toUpperCase()} · ${formatBRL((resumo?.valor_mensal_centavos ?? 0) / 100)}/mês`
                    }
                    maxWidthClass="max-w-lg"
                    tabs={[
                        { id: 'dados', label: 'Dados da Fatura' },
                        { id: 'pagamento', label: 'Meio de Pagamento' },
                    ]}
                    activeTab={abaGerar}
                    onTabChange={(id) => setAbaGerar(id as 'dados' | 'pagamento')}
                    onSubmit={handleSubmeterCobranca}
                    processing={gerarForm.processing}
                    submitLabel={faturaAlvo ? 'Gerar Link de Pagamento' : 'Gerar & Pagar Fatura'}
                    submitProcessingLabel="Processando cobrança..."
                    submitTone="indigo"
                >
                    {abaGerar === 'dados' && (
                        <div className="space-y-4">
                            <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-xs">
                                <div className="flex items-center justify-between">
                                    <span className="text-slate-500">Plano contratado</span>
                                    <strong className="uppercase text-slate-900">{resumo?.plano}</strong>
                                </div>
                                <div className="mt-2 flex items-center justify-between">
                                    <span className="text-slate-500">Valor da cobrança</span>
                                    <strong className="text-base text-emerald-700">
                                        {formatBRL(
                                            (faturaAlvo ? faturaAlvo.valor_centavos : resumo?.valor_mensal_centavos ?? 0) /
                                                100,
                                        )}
                                    </strong>
                                </div>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">Competência</label>
                                <input
                                    type="month"
                                    disabled={Boolean(faturaAlvo)}
                                    value={gerarForm.data.competencia}
                                    onChange={(e) => gerarForm.setData('competencia', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs disabled:bg-slate-100"
                                />
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    CPF ou CNPJ do Pagador (opcional — recomendado para Asaas)
                                </label>
                                <input
                                    type="text"
                                    value={gerarForm.data.cpf_cnpj}
                                    onChange={(e) => gerarForm.setData('cpf_cnpj', e.target.value)}
                                    placeholder="000.000.000-00 ou 00.000.000/0001-00"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                />
                            </div>
                        </div>
                    )}

                    {abaGerar === 'pagamento' && (
                        <div className="space-y-4">
                            {!resumo?.gateway_ativo && (
                                <div className="rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-900">
                                    Nenhum gateway online (Asaas ou Stripe) está ativo no momento. A fatura será registrada como pendente para atendimento manual.
                                </div>
                            )}

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Gateway de Pagamento
                                </label>
                                <select
                                    value={gerarForm.data.provider}
                                    onChange={(e) => gerarForm.setData('provider', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    {asaasOK && <option value="asaas">Asaas (PIX, Boleto e Cartão)</option>}
                                    {stripeOK && <option value="stripe">Stripe Checkout (Cartão)</option>}
                                    {!asaasOK && !stripeOK && (
                                        <option value="manual">Solicitação Manual</option>
                                    )}
                                </select>
                            </div>

                            {gerarForm.data.provider === 'asaas' && asaasOK && (
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Forma Preferencial no Asaas
                                    </label>
                                    <select
                                        value={gerarForm.data.forma_pagamento}
                                        onChange={(e) => gerarForm.setData('forma_pagamento', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                    >
                                        <option value="UNDEFINED">Escolher no link (PIX / Boleto / Cartão)</option>
                                        <option value="PIX">PIX Instantâneo (Copia e Cola)</option>
                                        <option value="BOLETO">Boleto Bancário</option>
                                        <option value="CREDIT_CARD">Cartão de Crédito</option>
                                    </select>
                                </div>
                            )}
                        </div>
                    )}
                </TabbedModal>

                {/* Modal PIX Copia e Cola */}
                <TabbedModal
                    open={Boolean(pixModalFatura)}
                    onClose={() => setPixModalFatura(null)}
                    title={pixModalFatura ? `Pagamento PIX — Fatura #${pixModalFatura.id}` : 'Pagamento PIX'}
                    subtitle={
                        pixModalFatura
                            ? `${pixModalFatura.competencia} · ${formatBRL(pixModalFatura.valor_centavos / 100)}`
                            : undefined
                    }
                    maxWidthClass="max-w-md"
                    footerRight={
                        pixModalFatura ? (
                            <>
                                <button
                                    type="button"
                                    onClick={() => setPixModalFatura(null)}
                                    className="rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-medium text-slate-700"
                                >
                                    Fechar
                                </button>
                                <button
                                    type="button"
                                    onClick={() => handleCopyPix(pixModalFatura)}
                                    className="rounded-xl bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-500"
                                >
                                    {copiedId === pixModalFatura.id ? 'PIX Copiado!' : 'Copiar Código PIX'}
                                </button>
                            </>
                        ) : undefined
                    }
                >
                    {pixModalFatura && (
                        <div className="space-y-3">
                            <p className="text-xs text-slate-600">
                                Copie o código PIX Copia e Cola abaixo e pague pelo aplicativo do seu banco:
                            </p>
                            <textarea
                                readOnly
                                rows={4}
                                value={pixModalFatura.pix_copia_cola}
                                className="w-full rounded-xl border border-slate-300 bg-slate-50 p-3 font-mono text-[11px] text-slate-800"
                            />
                            {pixModalFatura.invoice_url && (
                                <a
                                    href={pixModalFatura.invoice_url}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="inline-block text-xs font-semibold text-indigo-600 hover:underline"
                                >
                                    Ou abrir página completa da fatura →
                                </a>
                            )}
                        </div>
                    )}
                </TabbedModal>
            </PortalLayout>
        </>
    );
}
