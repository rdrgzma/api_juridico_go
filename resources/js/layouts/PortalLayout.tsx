import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface SharedUser {
    id: number;
    name: string;
    email: string;
    role: string;
    avatar_url?: string;
}

interface PortalClienteMeta {
    id: number;
    nome: string;
    plano: string;
    perfil: 'api' | 'web' | 'ambos';
    permite_api: boolean;
    permite_web: boolean;
    permite_equipe_whitelabel?: boolean;
}

interface SharedProps {
    auth?: {
        user?: SharedUser | null;
    };
    portalCliente?: PortalClienteMeta | null;
    flash?: {
        toast?: string | null;
        erro?: string | null;
        novaChave?: string | null;
    };
    [key: string]: unknown;
}

interface PortalLayoutProps {
    title: string;
    subtitle?: string;
    children: ReactNode;
}

interface NavItem {
    href: string;
    label: string;
    highlight?: boolean;
}

const PERFIL_BADGE: Record<string, { label: string; className: string }> = {
    web: { label: 'Cliente Web', className: 'bg-indigo-100 text-indigo-800' },
    api: { label: 'Perfil API', className: 'bg-slate-100 text-slate-700' },
    ambos: { label: 'Web + API', className: 'bg-emerald-100 text-emerald-800' },
};

export default function PortalLayout({ title, subtitle, children }: PortalLayoutProps) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const portalCliente = page.props.portalCliente;
    const toast = page.props.flash?.toast;
    const erro = page.props.flash?.erro;
    const currentPath = page.url.split('?')[0];

    const permiteWeb = portalCliente?.permite_web ?? user?.role === 'admin';
    const permiteAPI = portalCliente?.permite_api ?? true;
    const permiteEquipe = portalCliente?.permite_equipe_whitelabel ?? user?.role === 'admin';
    const perfilInfo = PERFIL_BADGE[portalCliente?.perfil ?? 'api'] ?? PERFIL_BADGE.api;

    const navItems: NavItem[] = [
        ...(permiteWeb ? [{ href: '/portal/web', label: 'Área Web', highlight: true }] : []),
        { href: '/portal', label: 'Meu Plano & Cota' },
        { href: '/portal/relatorios', label: 'Relatórios' },
        ...(permiteEquipe ? [{ href: '/portal/equipe', label: 'Equipe & Marca' }] : []),
        ...(permiteAPI ? [{ href: '/portal/chaves', label: 'Minhas Chaves API' }] : []),
        { href: '/portal/usos', label: 'Histórico de Uso' },
        { href: '/portal/calculos', label: 'Meus Cálculos' },
        { href: '/portal/perfil', label: 'Meu Perfil' },
        ...(permiteAPI ? [{ href: '/portal/documentacao', label: 'Documentação API' }] : []),
    ];

    function isActive(href: string) {
        if (href === '/portal') {
            return currentPath === '/portal' || currentPath === '/portal/meu-plano';
        }
        return currentPath === href || currentPath.startsWith(href + '/');
    }

    function handleLogout() {
        router.post('/logout');
    }

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6 lg:px-8">
                    <div className="flex items-center gap-6">
                        <Link
                            href={permiteWeb && !permiteAPI ? '/portal/web' : '/portal'}
                            className="flex items-center gap-2.5"
                        >
                            <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-slate-900 text-xs font-bold text-white">
                                RJ
                            </div>
                            <div className="leading-tight">
                                <div className="flex items-center gap-2">
                                    <span className="block text-sm font-semibold text-slate-900">
                                        Portal do Cliente
                                    </span>
                                    <span
                                        className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${perfilInfo.className}`}
                                    >
                                        {perfilInfo.label}
                                    </span>
                                </div>
                                <span className="block text-[11px] text-slate-500">
                                    Robô Jurídico {permiteWeb ? 'Plataforma Web' : 'API'}
                                </span>
                            </div>
                        </Link>

                        <nav className="hidden items-center gap-1 md:flex">
                            {navItems.map((item) => {
                                const active = isActive(item.href);

                                return (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        className={`rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                                            active
                                                ? item.highlight
                                                    ? 'bg-indigo-600 text-white'
                                                    : 'bg-slate-900 text-white'
                                                : item.highlight
                                                  ? 'bg-indigo-50 text-indigo-700 hover:bg-indigo-100'
                                                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
                                        }`}
                                    >
                                        {item.label}
                                    </Link>
                                );
                            })}
                        </nav>
                    </div>

                    <div className="flex items-center gap-3 text-xs">
                        {user?.role === 'admin' && (
                            <Link
                                href="/admin"
                                className="rounded-lg bg-indigo-600 px-3 py-1.5 font-medium text-white hover:bg-indigo-500"
                            >
                                Painel Admin
                            </Link>
                        )}
                        <Link
                            href="/calculadora"
                            className="rounded-lg border border-slate-200 px-3 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                        >
                            Calculadora
                        </Link>
                        {user && (
                            <Link
                                href="/portal/perfil"
                                className="hidden items-center gap-2 rounded-lg border border-slate-200 px-2.5 py-1 text-slate-600 hover:bg-slate-100 sm:flex"
                            >
                                {user.avatar_url ? (
                                    <img
                                        src={user.avatar_url}
                                        alt={user.name}
                                        className="h-5 w-5 rounded-full object-cover"
                                    />
                                ) : (
                                    <span className="flex h-5 w-5 items-center justify-center rounded-full bg-slate-900 text-[10px] font-bold text-white">
                                        {user.name?.[0]?.toUpperCase() ?? 'U'}
                                    </span>
                                )}
                                <span className="font-medium text-slate-800">{user.name}</span>
                            </Link>
                        )}
                        <button
                            type="button"
                            onClick={handleLogout}
                            className="rounded-lg border border-slate-200 px-3 py-1.5 font-medium text-slate-700 hover:bg-rose-50 hover:text-rose-700"
                        >
                            Sair
                        </button>
                    </div>
                </div>

                {/* Navegação Mobile */}
                <div className="flex gap-1 overflow-x-auto border-t border-slate-100 px-4 py-2 md:hidden">
                    {navItems.map((item) => {
                        const active = isActive(item.href);
                        return (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={`shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium ${
                                    active
                                        ? item.highlight
                                            ? 'bg-indigo-600 text-white'
                                            : 'bg-slate-900 text-white'
                                        : item.highlight
                                          ? 'bg-indigo-50 text-indigo-700'
                                          : 'text-slate-600 hover:bg-slate-100'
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
