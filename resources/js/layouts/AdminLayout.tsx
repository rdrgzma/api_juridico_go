import { Link, router, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

interface SharedProps {
    auth?: {
        user?: {
            id: number;
            name: string;
            email: string;
            role: string;
        } | null;
    };
    flash?: {
        toast?: string | null;
        erro?: string | null;
        novaChave?: string | null;
        novoTokenCRM?: string | null;
    };
    [key: string]: unknown;
}

interface AdminLayoutProps {
    title: string;
    subtitle?: string;
    children: ReactNode;
}

const NAV_ITEMS = [
    { href: '/admin', label: 'Visão Geral' },
    { href: '/admin/clientes', label: 'Clientes' },
    { href: '/admin/planos', label: 'Planos' },
    { href: '/admin/chaves', label: 'Chaves API' },
    { href: '/admin/leads', label: 'CRM & Laudos' },
    { href: '/admin/usos', label: 'Usos Globais' },
    { href: '/admin/proxy', label: 'Proxy DataImpulse' },
    { href: '/admin/eventos', label: 'Auditoria' },
    { href: '/admin/admins', label: 'Admins' },
];

export default function AdminLayout({ title, subtitle, children }: AdminLayoutProps) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const toast = page.props.flash?.toast;
    const erro = page.props.flash?.erro;
    const novaChave = page.props.flash?.novaChave;
    const novoTokenCRM = page.props.flash?.novoTokenCRM;
    const currentPath = page.url.split('?')[0];
    const [copiada, setCopiada] = useState(false);
    const [tokenCopiado, setTokenCopiado] = useState(false);

    function handleLogout() {
        router.post('/logout');
    }

    async function handleCopyKey(val: string) {
        await navigator.clipboard.writeText(val);
        setCopiada(true);
        setTimeout(() => setCopiada(false), 2500);
    }

    async function handleCopyToken(val: string) {
        await navigator.clipboard.writeText(val);
        setTokenCopiado(true);
        setTimeout(() => setTokenCopiado(false), 2500);
    }

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <header className="border-b border-slate-800 bg-slate-950 text-white">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6 lg:px-8">
                    <div className="flex items-center gap-5">
                        <Link href="/admin" className="flex items-center gap-2.5">
                            <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-500 text-xs font-bold text-white">
                                RJ
                            </div>
                            <div className="leading-tight">
                                <span className="block text-sm font-semibold">Painel Admin</span>
                                <span className="block text-[11px] text-slate-400">Robô Jurídico</span>
                            </div>
                        </Link>

                        <nav className="hidden items-center gap-1 lg:flex">
                            {NAV_ITEMS.map((item) => {
                                const active =
                                    item.href === '/admin'
                                        ? currentPath === '/admin'
                                        : currentPath.startsWith(item.href) ||
                                          (item.href === '/admin/leads' &&
                                              currentPath.startsWith('/admin/calculos-salvos'));
                                return (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        className={`rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                                            active
                                                ? 'bg-white text-slate-950'
                                                : 'text-slate-300 hover:bg-white/10 hover:text-white'
                                        }`}
                                    >
                                        {item.label}
                                    </Link>
                                );
                            })}
                        </nav>
                    </div>

                    <div className="flex items-center gap-2.5 text-xs">
                        <Link
                            href="/calculadora"
                            className="rounded-lg border border-white/15 px-3 py-1.5 text-slate-200 hover:bg-white/10"
                        >
                            Calculadora
                        </Link>
                        <Link
                            href="/portal"
                            className="rounded-lg border border-white/15 px-3 py-1.5 text-slate-200 hover:bg-white/10"
                        >
                            Portal
                        </Link>
                        {user && <span className="hidden text-slate-400 xl:inline">{user.email}</span>}
                        <button
                            type="button"
                            onClick={handleLogout}
                            className="rounded-lg bg-white/10 px-3 py-1.5 font-medium text-white hover:bg-rose-600"
                        >
                            Sair
                        </button>
                    </div>
                </div>

                <div className="flex gap-1 overflow-x-auto border-t border-white/10 px-4 py-2 lg:hidden">
                    {NAV_ITEMS.map((item) => {
                        const active =
                            item.href === '/admin'
                                ? currentPath === '/admin'
                                : currentPath.startsWith(item.href);
                        return (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={`shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium ${
                                    active ? 'bg-white text-slate-950' : 'text-slate-300 hover:bg-white/10'
                                }`}
                            >
                                {item.label}
                            </Link>
                        );
                    })}
                </div>
            </header>

            <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
                <div className="mb-6">
                    <h1 className="text-2xl font-bold tracking-tight text-slate-900">{title}</h1>
                    {subtitle && <p className="mt-1 text-sm text-slate-500">{subtitle}</p>}
                </div>

                {typeof novaChave === 'string' && (
                    <div className="mb-6 rounded-2xl border border-amber-300 bg-amber-50 p-5">
                        <p className="text-xs font-bold tracking-wide text-amber-900 uppercase">
                            Chave de API Gerada — Copie Agora (Exibida Apenas Uma Vez)
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-2">
                            <code className="rounded-lg bg-white px-3 py-2 font-mono text-xs text-slate-900 ring-1 ring-amber-200">
                                {novaChave}
                            </code>
                            <button
                                type="button"
                                onClick={() => handleCopyKey(novaChave)}
                                className="rounded-lg bg-slate-900 px-3 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                            >
                                {copiada ? 'Copiada!' : 'Copiar chave'}
                            </button>
                        </div>
                    </div>
                )}

                {typeof novoTokenCRM === 'string' && (
                    <div className="mb-6 rounded-2xl border border-indigo-300 bg-indigo-50 p-5">
                        <p className="text-xs font-bold tracking-wide text-indigo-900 uppercase">
                            Token de Automação CRM Gerado — Copie Agora (Exibido Apenas Uma Vez)
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-2">
                            <code className="rounded-lg bg-white px-3 py-2 font-mono text-xs text-slate-900 ring-1 ring-indigo-200">
                                {novoTokenCRM}
                            </code>
                            <button
                                type="button"
                                onClick={() => handleCopyToken(novoTokenCRM)}
                                className="rounded-lg bg-indigo-600 px-3 py-2 text-xs font-semibold text-white hover:bg-indigo-500"
                            >
                                {tokenCopiado ? 'Copiado!' : 'Copiar token CRM'}
                            </button>
                        </div>
                    </div>
                )}

                {typeof toast === 'string' && (
                    <div
                        role="status"
                        className="mb-6 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900"
                    >
                        {toast}
                    </div>
                )}

                {typeof erro === 'string' && (
                    <div
                        role="alert"
                        className="mb-6 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
                    >
                        {erro}
                    </div>
                )}

                {children}
            </main>
        </div>
    );
}
