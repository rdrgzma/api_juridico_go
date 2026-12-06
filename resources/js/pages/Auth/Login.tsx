import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

export default function Login() {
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
            <Head title="Entrar — Robô Jurídico" />

            <div className="flex min-h-screen flex-col items-center justify-center bg-slate-50 px-4 py-12">
                <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                    <div className="flex items-center gap-3">
                        <div className="flex h-11 w-11 items-center justify-center rounded-xl bg-slate-900 text-sm font-bold text-white">
                            RJ
                        </div>
                        <div>
                            <h1 className="text-lg font-bold tracking-tight text-slate-900">
                                Acesso ao Robô Jurídico
                            </h1>
                            <p className="text-xs text-slate-500">Portal do Cliente e Painel Administrativo</p>
                        </div>
                    </div>

                    <form onSubmit={handleSubmit} className="mt-6 space-y-4">
                        <div>
                            <label htmlFor="email" className="block text-xs font-medium text-slate-700">
                                E-mail
                            </label>
                            <input
                                id="email"
                                type="email"
                                required
                                autoComplete="email"
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                placeholder="voce@escritorio.com.br"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm focus:border-slate-900 focus:outline-none"
                            />
                            {form.errors.email && (
                                <p className="mt-1 text-xs text-rose-600">{form.errors.email}</p>
                            )}
                        </div>

                        <div>
                            <label htmlFor="password" className="block text-xs font-medium text-slate-700">
                                Senha
                            </label>
                            <input
                                id="password"
                                type="password"
                                required
                                autoComplete="current-password"
                                value={form.data.password}
                                onChange={(e) => form.setData('password', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm focus:border-slate-900 focus:outline-none"
                            />
                            {form.errors.password && (
                                <p className="mt-1 text-xs text-rose-600">{form.errors.password}</p>
                            )}
                        </div>

                        <label className="flex items-center gap-2 text-xs text-slate-600">
                            <input
                                type="checkbox"
                                checked={form.data.remember}
                                onChange={(e) => form.setData('remember', e.target.checked)}
                                className="rounded border-slate-300"
                            />
                            Manter sessão conectada
                        </label>

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="w-full rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-slate-800 disabled:opacity-50"
                        >
                            {form.processing ? 'Entrando...' : 'Entrar no Portal'}
                        </button>
                    </form>

                    <div className="mt-6 border-t border-slate-100 pt-4 text-center">
                        <Link href="/calculadora" className="text-xs font-medium text-indigo-600 hover:underline">
                            ← Voltar para a Calculadora Judicial Pública
                        </Link>
                    </div>
                </div>
            </div>
        </>
    );
}
