import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import BrandLogo from '../../components/BrandLogo';

interface SharedPageProps {
    [key: string]: unknown;
    name?: string;
    appBuild?: {
        versao?: string;
        commit?: string;
    };
}

export default function Login() {
    const page = usePage<SharedPageProps>();
    const brandName = page.props?.name || 'Robô Jurídico';
    const versao = page.props?.appBuild?.versao;
    const [showPassword, setShowPassword] = useState(false);

    const form = useForm({
        email: '',
        password: '',
        remember: false,
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/login', {
            onFinish: () => form.reset('password'),
        });
    }

    return (
        <>
            <Head title={`Entrar — ${brandName}`} />

            <div className="min-h-screen bg-slate-950 lg:grid lg:grid-cols-12">
                {/* Coluna Visual Editorial (Desktop) */}
                <aside className="relative hidden overflow-hidden bg-slate-950 text-white lg:col-span-6 lg:flex lg:flex-col lg:justify-between xl:col-span-7">
                    <img
                        src="/images/login-hero.jpg"
                        alt="Fachada iluminada do Supremo Tribunal Federal em Brasília"
                        className="absolute inset-0 h-full w-full object-cover object-center opacity-80"
                    />
                    <div className="absolute inset-0 bg-gradient-to-tr from-slate-950 via-slate-950/80 to-indigo-950/35" />
                    <div className="absolute inset-0 bg-gradient-to-b from-slate-950/75 via-transparent to-slate-950/90" />

                    <div className="relative z-10 flex items-center justify-between p-10 xl:p-12">
                        <BrandLogo
                            theme="dark"
                            subtitle="Plataforma Jurídica & API"
                            showBeta
                            markClassName="h-10 w-10"
                        />
                        {versao && (
                            <span className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-slate-900/70 px-3 py-1 font-mono text-[11px] font-medium text-slate-200 backdrop-blur-sm">
                                <span className="h-1.5 w-1.5 rounded-full bg-emerald-400" />
                                v{versao}
                            </span>
                        )}
                    </div>

                    <div className="relative z-10 space-y-6 p-10 xl:p-12">
                        <div className="max-w-xl space-y-3">
                            <span className="inline-flex items-center gap-2 rounded-full border border-sky-400/30 bg-sky-500/15 px-3 py-1 text-[11px] font-semibold tracking-wider text-sky-200 uppercase backdrop-blur-sm">
                                Programa Beta Aberto
                            </span>
                            <h2 className="text-3xl leading-tight font-bold tracking-tight text-white xl:text-4xl">
                                Inteligência processual, liquidação judicial e API em um só fluxo.
                            </h2>
                            <p className="text-sm leading-relaxed text-slate-300">
                                Consulte DataJud e DJEN, acompanhe movimentações automáticas, gere laudos conforme a Lei
                                14.905/2024 e opere seu escritório pela Web ou via API REST.
                            </p>
                        </div>

                        <div className="grid max-w-2xl grid-cols-3 gap-3">
                            <div className="rounded-xl border border-white/10 bg-slate-900/65 p-3.5 backdrop-blur-md">
                                <p className="text-xs font-semibold text-white">DataJud &amp; DJEN</p>
                                <p className="mt-1 text-[11px] leading-snug text-slate-300">
                                    Consultas em paralelo e atualização contínua de processos.
                                </p>
                            </div>
                            <div className="rounded-xl border border-white/10 bg-slate-900/65 p-3.5 backdrop-blur-md">
                                <p className="text-xs font-semibold text-white">Cálculos A4 &amp; PDF</p>
                                <p className="mt-1 text-[11px] leading-snug text-slate-300">
                                    Motor Go com histórico, validação SHA-256 e relatórios.
                                </p>
                            </div>
                            <div className="rounded-xl border border-white/10 bg-slate-900/65 p-3.5 backdrop-blur-md">
                                <p className="text-xs font-semibold text-white">Portal &amp; API REST</p>
                                <p className="mt-1 text-[11px] leading-snug text-slate-300">
                                    Carteira, prazos, GED, faturas e chaves por plano.
                                </p>
                            </div>
                        </div>

                        <div className="flex items-center justify-between border-t border-white/10 pt-4 text-[11px] text-slate-400">
                            <span>Ambiente Beta para validação com escritórios e equipes jurídicas</span>
                            <span>Foto: STF · Domínio Público</span>
                        </div>
                    </div>
                </aside>

                {/* Coluna do Formulário */}
                <main className="flex min-h-screen flex-col justify-between bg-white px-6 py-10 sm:px-10 lg:col-span-6 lg:px-14 xl:col-span-5">
                    <div className="flex items-center justify-between lg:justify-end">
                        <div className="lg:hidden">
                            <BrandLogo
                                theme="light"
                                subtitle="Acesso Beta"
                                showBeta
                                markClassName="h-9 w-9"
                            />
                        </div>
                        <Link
                            href="/calculadora"
                            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50"
                        >
                            Calculadora Pública
                        </Link>
                    </div>

                    <div className="mx-auto my-auto w-full max-w-md py-10">
                        <div>
                            <h1 className="text-2xl font-bold tracking-tight text-slate-900">Entrar na plataforma</h1>
                            <p className="mt-1.5 text-sm text-slate-500">
                                Acesse o Portal do Cliente ou o Painel Administrativo com seu e-mail corporativo.
                            </p>
                        </div>

                        <form onSubmit={handleSubmit} className="mt-7 space-y-5">
                            <div>
                                <label htmlFor="email" className="block text-xs font-semibold text-slate-700">
                                    E-mail
                                </label>
                                <input
                                    id="email"
                                    type="email"
                                    required
                                    autoFocus
                                    autoComplete="email"
                                    value={form.data.email}
                                    onChange={(e) => form.setData('email', e.target.value)}
                                    placeholder="voce@escritorio.com.br"
                                    className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-600 focus:ring-2 focus:ring-indigo-600/15 focus:outline-none"
                                />
                                {form.errors.email && (
                                    <p className="mt-1.5 text-xs font-medium text-rose-600">{form.errors.email}</p>
                                )}
                            </div>

                            <div>
                                <div className="flex items-center justify-between">
                                    <label htmlFor="password" className="block text-xs font-semibold text-slate-700">
                                        Senha
                                    </label>
                                    <Link
                                        href="/forgot-password"
                                        className="text-xs font-medium text-indigo-600 transition hover:text-indigo-500 hover:underline"
                                    >
                                        Esqueci minha senha
                                    </Link>
                                </div>
                                <div className="relative mt-1.5">
                                    <input
                                        id="password"
                                        type={showPassword ? 'text' : 'password'}
                                        required
                                        autoComplete="current-password"
                                        value={form.data.password}
                                        onChange={(e) => form.setData('password', e.target.value)}
                                        placeholder="••••••••"
                                        className="w-full rounded-xl border border-slate-300 bg-white py-2.5 pr-16 pl-3.5 text-sm text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-600 focus:ring-2 focus:ring-indigo-600/15 focus:outline-none"
                                    />
                                    <button
                                        type="button"
                                        onClick={() => setShowPassword((prev) => !prev)}
                                        className="absolute inset-y-0 right-0 flex items-center px-3 text-xs font-medium text-slate-500 transition hover:text-slate-800"
                                    >
                                        {showPassword ? 'Ocultar' : 'Mostrar'}
                                    </button>
                                </div>
                                {form.errors.password && (
                                    <p className="mt-1.5 text-xs font-medium text-rose-600">{form.errors.password}</p>
                                )}
                            </div>

                            <label className="flex cursor-pointer items-center gap-2 text-xs text-slate-600 select-none">
                                <input
                                    type="checkbox"
                                    checked={form.data.remember}
                                    onChange={(e) => form.setData('remember', e.target.checked)}
                                    className="h-4 w-4 rounded border-slate-300 text-indigo-600 focus:ring-indigo-600"
                                />
                                Manter sessão conectada neste navegador
                            </label>

                            <button
                                type="submit"
                                disabled={form.processing}
                                className="flex w-full items-center justify-center rounded-xl bg-slate-900 px-4 py-3 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 focus:ring-2 focus:ring-indigo-600 focus:ring-offset-2 focus:outline-none disabled:opacity-50"
                            >
                                {form.processing ? 'Autenticando...' : 'Entrar no Portal'}
                            </button>
                        </form>
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-5 text-xs text-slate-500">
                        <span>{brandName} · Versão Beta</span>
                        <div className="flex items-center gap-4">
                            <Link href="/calculadora" className="font-medium text-slate-700 hover:text-indigo-600">
                                Calculadora
                            </Link>
                            <a
                                href="/docs"
                                target="_blank"
                                rel="noreferrer"
                                className="font-medium text-slate-700 hover:text-indigo-600"
                            >
                                Documentação API
                            </a>
                        </div>
                    </div>
                </main>
            </div>
        </>
    );
}
