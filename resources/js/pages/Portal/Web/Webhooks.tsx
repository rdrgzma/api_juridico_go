import { Head, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import WebAreaNav from '../../../components/WebAreaNav';
import PortalLayout from '../../../layouts/PortalLayout';
import { csrfHeaders } from '../../../lib/csrf';

interface WebhookItem {
    id: string;
    tipo_alvo: string;
    alvo: string;
    url_destino: string;
    eventos: string[];
    ativo: boolean;
    criado_em: string;
}

interface Props {
    webhooks: WebhookItem[];
}

export default function Webhooks({ webhooks }: Props) {
    const form = useForm({
        tipo_alvo: 'PROCESSO',
        alvo: '',
        url_destino: '',
        segredo: '',
        eventos: ['nova_publicacao', 'nova_movimentacao'],
    });

    const [testUrl, setTestUrl] = useState('');
    const [testAlvo, setTestAlvo] = useState('0000001-23.2024.8.26.0100');
    const [testSegredo, setTestSegredo] = useState('');
    const [enviarHTTP, setEnviarHTTP] = useState(false);
    const [testando, setTestando] = useState(false);
    const [testeResp, setTesteResp] = useState<string | null>(null);
    const [testeErro, setTesteErro] = useState<string | null>(null);

    function toggleEvento(ev: string) {
        const atual = form.data.eventos;
        if (atual.includes(ev)) {
            form.setData(
                'eventos',
                atual.filter((x) => x !== ev),
            );
        } else {
            form.setData('eventos', [...atual, ev]);
        }
    }

    function handleCriar(e: FormEvent) {
        e.preventDefault();
        form.post('/portal/web/webhooks', {
            onSuccess: () => {
                form.setData({
                    tipo_alvo: 'PROCESSO',
                    alvo: '',
                    url_destino: '',
                    segredo: '',
                    eventos: ['nova_publicacao', 'nova_movimentacao'],
                });
            },
        });
    }

    function handleRemover(w: WebhookItem) {
        if (!window.confirm(`Remover monitoramento do alvo "${w.alvo}"?`)) {
            return;
        }
        router.delete(`/portal/web/webhooks/${w.id}`);
    }

    async function handleTestar(e: FormEvent) {
        e.preventDefault();
        setTesteErro(null);
        setTesteResp(null);
        setTestando(true);
        try {
            const res = await fetch('/portal/web/webhooks/testar', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({
                    url_destino: testUrl,
                    segredo: testSegredo,
                    evento: 'nova_publicacao',
                    alvo: testAlvo,
                    enviar_http: enviarHTTP,
                }),
            });
            const data = await res.json();
            if (!res.ok) {
                setTesteErro(data?.erro?.mensagem || 'Erro ao testar webhook.');
                return;
            }
            setTesteResp(JSON.stringify(data, null, 2));
        } catch {
            setTesteErro('Erro de comunicação ao disparar teste de webhook.');
        } finally {
            setTestando(false);
        }
    }

    return (
        <>
            <Head title="Webhooks Push — Área Web" />

            <PortalLayout
                title="Webhooks Push & Monitoramento Automático"
                subtitle="Cadastre processos CNJ ou OAB para receber alertas assinados via HMAC-SHA256."
            >
                <WebAreaNav />

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                    <div className="space-y-6 lg:col-span-7">
                        <form
                            onSubmit={handleCriar}
                            className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                        >
                            <h2 className="text-sm font-semibold text-slate-900">Novo Monitoramento Push</h2>

                            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Tipo de Alvo</label>
                                    <select
                                        value={form.data.tipo_alvo}
                                        onChange={(e) => form.setData('tipo_alvo', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="PROCESSO">Processo CNJ</option>
                                        <option value="OAB">Inscrição OAB</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Alvo *</label>
                                    <input
                                        type="text"
                                        required
                                        value={form.data.alvo}
                                        onChange={(e) => form.setData('alvo', e.target.value)}
                                        placeholder={
                                            form.data.tipo_alvo === 'OAB'
                                                ? 'SP/123456'
                                                : '0000001-23.2024.8.26.0100'
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        URL de Destino (HTTPS/HTTP) *
                                    </label>
                                    <input
                                        type="url"
                                        required
                                        value={form.data.url_destino}
                                        onChange={(e) => form.setData('url_destino', e.target.value)}
                                        placeholder="https://seu-sistema.com.br/webhooks/juridico"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Segredo HMAC-SHA256 (opcional)
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.segredo}
                                        onChange={(e) => form.setData('segredo', e.target.value)}
                                        placeholder="Usado para assinar o cabeçalho X-Webhook-Signature"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                            </div>

                            <div className="mt-3 flex flex-wrap gap-4 text-xs text-slate-700">
                                {[
                                    { id: 'nova_publicacao', label: 'Nova Publicação DJEN' },
                                    { id: 'nova_movimentacao', label: 'Nova Movimentação DataJud' },
                                ].map((ev) => (
                                    <label key={ev.id} className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={form.data.eventos.includes(ev.id)}
                                            onChange={() => toggleEvento(ev.id)}
                                            className="rounded border-slate-300"
                                        />
                                        {ev.label}
                                    </label>
                                ))}
                            </div>

                            <div className="mt-4">
                                <button
                                    type="submit"
                                    disabled={form.processing}
                                    className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                                >
                                    {form.processing ? 'Salvando...' : '+ Cadastrar Webhook'}
                                </button>
                            </div>
                        </form>

                        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                            <div className="border-b border-slate-100 px-5 py-3">
                                <h3 className="text-sm font-semibold text-slate-900">
                                    Inscrições Ativas ({webhooks.length})
                                </h3>
                            </div>
                            {webhooks.length === 0 ? (
                                <p className="p-5 text-xs text-slate-500">
                                    Nenhum webhook cadastrado ainda para sua conta.
                                </p>
                            ) : (
                                <ul className="divide-y divide-slate-100 text-xs">
                                    {webhooks.map((w) => (
                                        <li key={w.id} className="flex flex-wrap items-center justify-between gap-3 p-4">
                                            <div>
                                                <div className="flex items-center gap-2">
                                                    <span className="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800">
                                                        {w.tipo_alvo}
                                                    </span>
                                                    <span className="font-mono font-semibold text-slate-900">
                                                        {w.alvo}
                                                    </span>
                                                    <span className="font-mono text-[10px] text-slate-400">
                                                        ({w.id})
                                                    </span>
                                                </div>
                                                <p className="mt-1 font-mono text-[11px] text-slate-600">
                                                    {w.url_destino}
                                                </p>
                                                <p className="mt-0.5 text-[10px] text-slate-400">
                                                    Eventos: {w.eventos.join(', ')}
                                                </p>
                                            </div>
                                            <button
                                                type="button"
                                                onClick={() => handleRemover(w)}
                                                className="rounded-lg border border-rose-200 px-3 py-1.5 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                            >
                                                Remover
                                            </button>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </div>
                    </div>

                    {/* Simulador / Disparo de Teste */}
                    <div className="lg:col-span-5">
                        <form
                            onSubmit={handleTestar}
                            className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                        >
                            <h2 className="text-sm font-semibold text-slate-900">
                                Testar Payload & Assinatura HMAC
                            </h2>
                            <p className="mt-1 text-xs text-slate-500">
                                Simule o JSON assinado com SHA-256 ou envie uma requisição POST real para seu endpoint.
                            </p>

                            <div className="mt-4 space-y-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Alvo de Exemplo</label>
                                    <input
                                        type="text"
                                        value={testAlvo}
                                        onChange={(e) => setTestAlvo(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        URL de Destino (obrigatória só se enviar HTTP real)
                                    </label>
                                    <input
                                        type="url"
                                        value={testUrl}
                                        onChange={(e) => setTestUrl(e.target.value)}
                                        placeholder="https://webhook.site/..."
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Segredo</label>
                                    <input
                                        type="text"
                                        value={testSegredo}
                                        onChange={(e) => setTestSegredo(e.target.value)}
                                        placeholder="segredo_padrao_webhook"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <label className="flex items-center gap-2 text-xs text-slate-700">
                                    <input
                                        type="checkbox"
                                        checked={enviarHTTP}
                                        onChange={(e) => setEnviarHTTP(e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Disparar HTTP POST real para a URL acima
                                </label>
                            </div>

                            <button
                                type="submit"
                                disabled={testando}
                                className="mt-4 w-full rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                            >
                                {testando ? 'Disparando...' : 'Gerar / Disparar Teste'}
                            </button>

                            {testeErro && (
                                <div className="mt-3 rounded-xl border border-rose-200 bg-rose-50 p-3 text-xs text-rose-900">
                                    {testeErro}
                                </div>
                            )}

                            {testeResp && (
                                <pre className="mt-3 max-h-80 overflow-auto rounded-xl bg-slate-950 p-3 font-mono text-[11px] text-emerald-300">
                                    {testeResp}
                                </pre>
                            )}
                        </form>
                    </div>
                </div>
            </PortalLayout>
        </>
    );
}
