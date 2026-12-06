import { Head, router, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import AdminLayout from '../../layouts/AdminLayout';

interface Props {
    config: {
        provedor_padrao: string;
        asaas_ambiente: string;
        asaas_api_key: string;
        asaas_webhook_token: string;
        stripe_public_key: string;
        stripe_secret_key: string;
        stripe_webhook_secret: string;
        webhook_url_base: string;
        ativo: boolean;
    };
    webhookUrls: {
        asaas: string;
        stripe: string;
    };
}

export default function Integracoes({ config, webhookUrls }: Props) {
    const form = useForm({
        provedor_padrao: config?.provedor_padrao || 'asaas',
        asaas_ambiente: config?.asaas_ambiente || 'sandbox',
        asaas_api_key: config?.asaas_api_key || '',
        asaas_webhook_token: config?.asaas_webhook_token || '',
        stripe_public_key: config?.stripe_public_key || '',
        stripe_secret_key: config?.stripe_secret_key || '',
        stripe_webhook_secret: config?.stripe_webhook_secret || '',
        webhook_url_base: config?.webhook_url_base || '',
        ativo: config?.ativo ?? true,
    });

    function handleSave(e: FormEvent) {
        e.preventDefault();
        form.put('/admin/integracoes');
    }

    return (
        <>
            <Head title="Integrações Asaas & Stripe — Painel Admin" />

            <AdminLayout
                title="Integrações de Pagamento (Asaas & Stripe)"
                subtitle="Configure as chaves de API, ambiente e webhooks para emissão automática de cobranças."
            >
                <form onSubmit={handleSave} className="space-y-6">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <h2 className="text-sm font-semibold text-slate-900">Configuração Geral</h2>
                        <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Gateway Padrão
                                </label>
                                <select
                                    value={form.data.provedor_padrao}
                                    onChange={(e) => form.setData('provedor_padrao', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                >
                                    <option value="asaas">Asaas (PIX / Boleto / Cartão)</option>
                                    <option value="stripe">Stripe (Cartão / Checkout)</option>
                                    <option value="manual">Manual</option>
                                </select>
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    URL Base para Webhooks (opcional)
                                </label>
                                <input
                                    type="url"
                                    value={form.data.webhook_url_base}
                                    onChange={(e) => form.setData('webhook_url_base', e.target.value)}
                                    placeholder="https://juridicosaas.fabricadanet.com.br"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                        </div>
                    </div>

                    <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                        {/* Asaas */}
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <div className="flex items-center justify-between">
                                <h2 className="text-sm font-semibold text-slate-900">Asaas</h2>
                                <button
                                    type="button"
                                    onClick={() => router.post('/admin/integracoes/testar-asaas')}
                                    className="rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-semibold text-indigo-700 hover:bg-indigo-100"
                                >
                                    Testar Asaas
                                </button>
                            </div>
                            <div className="mt-4 space-y-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Ambiente</label>
                                    <select
                                        value={form.data.asaas_ambiente}
                                        onChange={(e) => form.setData('asaas_ambiente', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="sandbox">Sandbox (Homologação)</option>
                                        <option value="producao">Produção</option>
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Asaas API Key ($aact_...)
                                    </label>
                                    <input
                                        type="password"
                                        value={form.data.asaas_api_key}
                                        onChange={(e) => form.setData('asaas_api_key', e.target.value)}
                                        placeholder="$aact_..."
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Token de Autenticação do Webhook (asaas-access-token)
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.asaas_webhook_token}
                                        onChange={(e) => form.setData('asaas_webhook_token', e.target.value)}
                                        placeholder="Token secreto para validar webhooks"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                                <div className="rounded-xl bg-slate-50 p-3 text-[11px] text-slate-600">
                                    <p className="font-semibold text-slate-800">URL do Webhook Asaas:</p>
                                    <code className="mt-1 block break-all font-mono text-indigo-700">
                                        {webhookUrls.asaas}
                                    </code>
                                </div>
                            </div>
                        </div>

                        {/* Stripe */}
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <div className="flex items-center justify-between">
                                <h2 className="text-sm font-semibold text-slate-900">Stripe</h2>
                                <button
                                    type="button"
                                    onClick={() => router.post('/admin/integracoes/testar-stripe')}
                                    className="rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-semibold text-indigo-700 hover:bg-indigo-100"
                                >
                                    Testar Stripe
                                </button>
                            </div>
                            <div className="mt-4 space-y-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Publishable Key (pk_...)
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.stripe_public_key}
                                        onChange={(e) => form.setData('stripe_public_key', e.target.value)}
                                        placeholder="pk_live_... ou pk_test_..."
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Secret Key (sk_...)
                                    </label>
                                    <input
                                        type="password"
                                        value={form.data.stripe_secret_key}
                                        onChange={(e) => form.setData('stripe_secret_key', e.target.value)}
                                        placeholder="sk_live_... ou sk_test_..."
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Webhook Signing Secret (whsec_...)
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.stripe_webhook_secret}
                                        onChange={(e) => form.setData('stripe_webhook_secret', e.target.value)}
                                        placeholder="whsec_..."
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                                <div className="rounded-xl bg-slate-50 p-3 text-[11px] text-slate-600">
                                    <p className="font-semibold text-slate-800">URL do Webhook Stripe:</p>
                                    <code className="mt-1 block break-all font-mono text-indigo-700">
                                        {webhookUrls.stripe}
                                    </code>
                                </div>
                            </div>
                        </div>
                    </div>

                    <div className="flex justify-end">
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded-xl bg-slate-900 px-6 py-2.5 text-sm font-semibold text-white hover:bg-slate-800"
                        >
                            Salvar Configurações de Gateways
                        </button>
                    </div>
                </form>
            </AdminLayout>
        </>
    );
}
