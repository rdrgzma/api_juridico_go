import { Head, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import AdminLayout from '../../layouts/AdminLayout';
import { csrfHeaders } from '../../lib/csrf';

interface ProxyConfig {
    provedor: string;
    ativo: boolean;
    modo: 'rotativo' | 'sticky';
    host: string;
    porta_rotativa: number;
    porta_inicial: number;
    quantidade_portas: number;
    login: string;
    pais: string;
    parametros_extra: string;
    paralelo: number;
    proxies_extras: string;
}

interface TesteResultado {
    ok: boolean;
    ip?: string;
    pais?: string;
    codigo_pais?: string;
    regiao?: string;
    cidade?: string;
    isp?: string;
    latencia_ms: number;
    via_proxy: boolean;
    erro?: string;
}

interface Props {
    config: ProxyConfig;
    temSenha: boolean;
    totalPoolAtivo: number;
    previewUrl: string;
}

export default function Proxy({ config, temSenha, totalPoolAtivo, previewUrl }: Props) {
    const form = useForm({
        provedor: config.provedor || 'dataimpulse',
        ativo: Boolean(config.ativo),
        modo: (config.modo || 'rotativo') as 'rotativo' | 'sticky',
        host: config.host || 'gw.dataimpulse.com',
        porta_rotativa: config.porta_rotativa || 823,
        porta_inicial: config.porta_inicial || 10000,
        quantidade_portas: config.quantidade_portas || 8,
        login: config.login || '',
        senha: '',
        pais: config.pais ?? 'br',
        parametros_extra: config.parametros_extra || '',
        paralelo: config.paralelo || 2,
        proxies_extras: config.proxies_extras || '',
    });

    const [testando, setTestando] = useState(false);
    const [testeResp, setTesteResp] = useState<TesteResultado | null>(null);

    function handleSalvar(e: FormEvent) {
        e.preventDefault();
        form.put('/admin/proxy');
    }

    async function handleTestar() {
        setTestando(true);
        setTesteResp(null);
        try {
            const res = await fetch('/admin/proxy/testar', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify(form.data),
            });
            const data = await res.json();
            setTesteResp(data);
        } catch {
            setTesteResp({
                ok: false,
                latencia_ms: 0,
                via_proxy: true,
                erro: 'Erro de comunicação ao executar teste de proxy.',
            });
        } finally {
            setTestando(false);
        }
    }

    return (
        <>
            <Head title="Proxy Residencial DataImpulse — Painel Admin" />

            <AdminLayout
                title="Proxy Residencial — DataImpulse"
                subtitle="Configure suas credenciais do DataImpulse com IPs residenciais brasileiros para consultas ao DJEN/Comunica CNJ."
            >
                <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                        <p className="text-[11px] font-medium text-slate-500">Status do Proxy Pool</p>
                        <p className="mt-1 text-lg font-bold text-slate-900">
                            {totalPoolAtivo > 0 ? (
                                <span className="text-emerald-700">Ativo ({totalPoolAtivo} endpoint{totalPoolAtivo > 1 ? 's' : ''})</span>
                            ) : (
                                <span className="text-amber-700">Conexão Direta (sem proxy)</span>
                            )}
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs sm:col-span-2">
                        <p className="text-[11px] font-medium text-slate-500">Endpoint Montado (mascarado)</p>
                        <p className="mt-1 truncate font-mono text-xs font-semibold text-indigo-700">
                            {previewUrl}
                        </p>
                    </div>
                </div>

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                    <form
                        onSubmit={handleSalvar}
                        className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-8"
                    >
                        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4">
                            <div>
                                <h2 className="text-sm font-semibold text-slate-900">
                                    Credenciais DataImpulse (Gateway Residencial)
                                </h2>
                                <p className="text-xs text-slate-500">
                                    Pegue seu Login e Senha no painel{' '}
                                    <a
                                        href="https://app.dataimpulse.com/"
                                        target="_blank"
                                        rel="noreferrer"
                                        className="font-semibold text-indigo-600 hover:underline"
                                    >
                                        app.dataimpulse.com ↗
                                    </a>
                                </p>
                            </div>

                            <label className="flex items-center gap-2 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs font-semibold text-emerald-900">
                                <input
                                    type="checkbox"
                                    checked={form.data.ativo}
                                    onChange={(e) => form.setData('ativo', e.target.checked)}
                                    className="rounded border-emerald-400"
                                />
                                Ativar Proxy Residencial
                            </label>
                        </div>

                        <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Gateway Host *
                                </label>
                                <input
                                    type="text"
                                    required
                                    value={form.data.host}
                                    onChange={(e) => form.setData('host', e.target.value)}
                                    placeholder="gw.dataimpulse.com"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                />
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Modo de Sessão DataImpulse
                                </label>
                                <select
                                    value={form.data.modo}
                                    onChange={(e) =>
                                        form.setData('modo', e.target.value as 'rotativo' | 'sticky')
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="rotativo">
                                        Rotativo (Porta 823 — 1 IP novo por consulta · Econômico)
                                    </option>
                                    <option value="sticky">
                                        Sticky Multi-Porta (10000+ — Corrida paralela · Mais rápido)
                                    </option>
                                </select>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Login DataImpulse *
                                </label>
                                <input
                                    type="text"
                                    value={form.data.login}
                                    onChange={(e) => form.setData('login', e.target.value)}
                                    placeholder="ex: 8f9a2b3c4d5e"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                />
                                <p className="mt-1 text-[10px] text-slate-500">
                                    Não precisa digitar <code>__cr.br</code> — adicionamos automaticamente pelo campo País.
                                </p>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Senha DataImpulse {temSenha ? '(já salva)' : '*'}
                                </label>
                                <input
                                    type="password"
                                    value={form.data.senha}
                                    onChange={(e) => form.setData('senha', e.target.value)}
                                    placeholder={temSenha ? 'Deixe vazio para manter a senha atual' : 'Cole a senha do DataImpulse'}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                />
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    País (Geo-Targeting gratuito)
                                </label>
                                <select
                                    value={form.data.pais}
                                    onChange={(e) => form.setData('pais', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="br">Brasil (__cr.br — Recomendado para CNJ/DJEN)</option>
                                    <option value="">Qualquer país (sem filtro)</option>
                                    <option value="us">Estados Unidos (__cr.us)</option>
                                </select>
                            </div>

                            {form.data.modo === 'rotativo' ? (
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Porta Rotativa HTTP/HTTPS
                                    </label>
                                    <input
                                        type="number"
                                        min={1}
                                        max={65535}
                                        value={form.data.porta_rotativa}
                                        onChange={(e) =>
                                            form.setData('porta_rotativa', Number(e.target.value))
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                    />
                                </div>
                            ) : (
                                <>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Porta Inicial Sticky
                                        </label>
                                        <input
                                            type="number"
                                            min={1}
                                            max={65535}
                                            value={form.data.porta_inicial}
                                            onChange={(e) =>
                                                form.setData('porta_inicial', Number(e.target.value))
                                            }
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Quantidade de Portas (1–50)
                                        </label>
                                        <input
                                            type="number"
                                            min={1}
                                            max={50}
                                            value={form.data.quantidade_portas}
                                            onChange={(e) =>
                                                form.setData('quantidade_portas', Number(e.target.value))
                                            }
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Paralelismo por Lote (1–8)
                                        </label>
                                        <input
                                            type="number"
                                            min={1}
                                            max={8}
                                            value={form.data.paralelo}
                                            onChange={(e) => form.setData('paralelo', Number(e.target.value))}
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                        />
                                    </div>
                                </>
                            )}

                            <div className="sm:col-span-2">
                                <label className="block text-xs font-medium text-slate-700">
                                    Parâmetros Extras DataImpulse (opcional)
                                </label>
                                <input
                                    type="text"
                                    value={form.data.parametros_extra}
                                    onChange={(e) => form.setData('parametros_extra', e.target.value)}
                                    placeholder="Ex: state.saopaulo (deixe vazio para evitar multiplicador de banda)"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs"
                                />
                            </div>
                        </div>

                        <div className="mt-5 flex flex-wrap items-center gap-2">
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="rounded-xl bg-slate-900 px-5 py-2.5 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                            >
                                {form.processing ? 'Salvando...' : 'Salvar e Ativar Proxy'}
                            </button>
                            <button
                                type="button"
                                onClick={handleTestar}
                                disabled={testando}
                                className="rounded-xl border border-indigo-200 bg-indigo-50 px-4 py-2.5 text-xs font-semibold text-indigo-800 hover:bg-indigo-100 disabled:opacity-50"
                            >
                                {testando ? 'Testando conexão...' : 'Testar Proxy & Ver IP Brasileiro'}
                            </button>
                        </div>
                    </form>

                    {/* Painel de Resultado do Teste e Dicas */}
                    <aside className="space-y-4 lg:col-span-4">
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <h3 className="text-sm font-semibold text-slate-900">Resultado do Teste ao Vivo</h3>

                            {!testeResp ? (
                                <p className="mt-2 text-xs text-slate-500">
                                    Clique em <strong>&ldquo;Testar Proxy &amp; Ver IP Brasileiro&rdquo;</strong> para validar autenticação, país, operadora residencial (ISP) e latência real.
                                </p>
                            ) : testeResp.ok ? (
                                <div className="mt-3 space-y-2 rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-xs text-emerald-950">
                                    <p className="font-bold">
                                        {testeResp.via_proxy ? 'Conectado via Proxy Residencial!' : 'Conectado (IP Direto do Servidor)'}
                                    </p>
                                    <p>
                                        <strong>IP de Saída:</strong>{' '}
                                        <span className="font-mono">{testeResp.ip}</span>
                                    </p>
                                    <p>
                                        <strong>Localização:</strong> {testeResp.cidade || '—'},{' '}
                                        {testeResp.regiao || '—'} — {testeResp.pais} ({testeResp.codigo_pais})
                                    </p>
                                    <p>
                                        <strong>Operadora (ISP):</strong> {testeResp.isp || '—'}
                                    </p>
                                    <p>
                                        <strong>Latência:</strong> {testeResp.latencia_ms} ms
                                    </p>
                                </div>
                            ) : (
                                <div className="mt-3 rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs text-rose-900">
                                    <p className="font-bold">Falha ao conectar no proxy</p>
                                    <p className="mt-1 font-mono text-[11px]">{testeResp.erro}</p>
                                </div>
                            )}
                        </div>

                        <div className="rounded-2xl border border-slate-200 bg-white p-5 text-xs text-slate-600 shadow-xs">
                            <h3 className="font-semibold text-slate-900">Boas Práticas DataImpulse</h3>
                            <ul className="mt-2 list-disc space-y-1.5 pl-4">
                                <li>
                                    Use <strong>Rotativo (porta 823)</strong> com país <strong>Brasil (<code>__cr.br</code>)</strong> para menor consumo de GB (1 IP residencial novo por chamada).
                                </li>
                                <li>
                                    Use <strong>Sticky Multi-Porta (10000+)</strong> com paralelismo 2–4 caso priorize latência mínima em picos no DJEN.
                                </li>
                                <li>
                                    Mantenha <em>Parâmetros Extras</em> vazio para não ativar multiplicador de tráfego por cidade/ASN.
                                </li>
                            </ul>
                        </div>
                    </aside>
                </div>
            </AdminLayout>
        </>
    );
}
