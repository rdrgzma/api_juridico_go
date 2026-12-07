import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import BrandLogo from '../../components/BrandLogo';

export default function ForgotPassword() {
    const form = useForm({ email: '' });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/forgot-password');
    }

    return (
        <>
            <Head title="Recuperar Senha — Robô Jurídico" />
            <div className="flex min-h-screen items-center justify-center bg-slate-950 px-4">
                <div className="w-full max-w-md rounded-2xl border border-slate-800 bg-slate-900 p-8 text-white shadow-xl">
                    <div className="mb-6 border-b border-slate-800 pb-4">
                        <BrandLogo theme="dark" subtitle="Recuperação de acesso" showBeta />
                    </div>
                    <h1 className="text-xl font-bold">Recuperar Senha</h1>
                    <p className="mt-1 text-xs text-slate-400">
                        Informe o e-mail da sua conta para receber o link de redefinição.
                    </p>

                    <form onSubmit={handleSubmit} className="mt-6 space-y-4">
                        <div>
                            <label className="block text-xs font-medium text-slate-300">E-mail</label>
                            <input
                                type="email"
                                required
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-white"
                            />
                            {form.errors.email && (
                                <p className="mt-1 text-xs text-rose-400">{form.errors.email}</p>
                            )}
                        </div>

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                        >
                            {form.processing ? 'Enviando...' : 'Enviar Link de Redefinição'}
                        </button>
                    </form>

                    <div className="mt-5 text-center text-xs">
                        <Link href="/login" className="text-indigo-400 hover:underline">
                            ← Voltar para o login
                        </Link>
                    </div>
                </div>
            </div>
        </>
    );
}
