import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';
import BrandLogo from '../components/BrandLogo';

interface SharedProps {
    auth?: {
        user?: {
            id: number;
            name: string;
            email: string;
            role: string;
            avatar_url?: string;
        } | null;
    };
    flash?: {
        toast?: string | null;
        erro?: string | null;
        novaChave?: string | null;
        novoTokenCRM?: string | null;
    };
    appBuild?: {
        versao?: string;
        commit?: string;
        built_at?: string;
        go_version?: string;
    };
    [key: string]: unknown;
}

interface AdminLayoutProps {
    title: string;
    subtitle?: string;
    children: ReactNode;
}

function Icon({ d }: { d: string }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.8}
            strokeLinecap="round"
            strokeLinejoin="round"
            className="h-4 w-4 shrink-0"
        >
            <path d={d} />
        </svg>
    );
}

const NAV_GROUPS = [
    {
        id: 'gestao',
        title: 'Gestão & CRM',
        items: [
            { href: '/admin', label: 'Visão Geral', icon: 'M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-4 0h4' },
            { href: '/admin/clientes', label: 'Clientes', icon: 'M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z' },
            { href: '/admin/leads', label: 'CRM & Laudos', icon: 'M9 17v-2m3 2v-4m3 4v-6m2 10H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z' },
            { href: '/admin/ged', label: 'GED Interno', icon: 'M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z' },
        ],
    },
    {
        id: 'financeiro',
        title: 'Planos & Financeiro',
        items: [
            { href: '/admin/planos', label: 'Planos', icon: 'M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z' },
            { href: '/admin/financeiro', label: 'Financeiro', icon: 'M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z' },
            { href: '/admin/integracoes', label: 'Meios de Pagamento', icon: 'M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1' },
        ],
    },
    {
        id: 'infraestrutura',
        title: 'API, Sistema & Segurança',
        items: [
            { href: '/admin/chaves', label: 'Chaves API', icon: 'M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z' },
            { href: '/admin/usos', label: 'Usos Globais', icon: 'M13 10V3L4 14h7v7l9-11h-7z' },
            { href: '/admin/proxy', label: 'Config. de Proxy', icon: 'M21 12a9 9 0 01-9 9m9-9a9 9 0 00-9-9m9 9H3m9 9a9 9 0 01-9-9m9 9c1.657 0 3-4.03 3-9s-1.343-9-3-9m0 18c-1.657 0-3-4.03-3-9s1.343-9 3-9m-9 9a9 9 0 019-9' },
            { href: '/admin/configuracoes', label: 'Data, Hora & E-mail', icon: 'M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z' },
            { href: '/admin/eventos', label: 'Auditoria', icon: 'M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2' },
            { href: '/admin/admins', label: 'Colaboradores', icon: 'M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z' },
        ],
    },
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
    const [mobileOpen, setMobileOpen] = useState(false);
    const [collapsed, setCollapsed] = useState(false);
    const [openGroups, setOpenGroups] = useState<Record<string, boolean>>({});

    useEffect(() => {
        try {
            if (localStorage.getItem('rj_admin_sidebar_collapsed') === '1') {
                setCollapsed(true);
            }
            const rawGroups = localStorage.getItem('rj_admin_open_groups');
            if (rawGroups) {
                const parsed = JSON.parse(rawGroups);
                if (parsed && typeof parsed === 'object') {
                    setOpenGroups(parsed);
                }
            }
        } catch {
            // ignore
        }
    }, []);

    function toggleGroup(groupId: string) {
        setOpenGroups((prev) => {
            const current = prev[groupId] ?? true;
            const next = { ...prev, [groupId]: !current };
            try {
                localStorage.setItem('rj_admin_open_groups', JSON.stringify(next));
            } catch {
                // ignore
            }
            return next;
        });
    }

    function toggleCollapse() {
        setCollapsed((prev) => {
            const next = !prev;
            try {
                localStorage.setItem('rj_admin_sidebar_collapsed', next ? '1' : '0');
            } catch {
                // ignore
            }
            return next;
        });
    }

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

    function renderSidebar(isCollapsed: boolean) {
        return (
            <div className="flex h-full flex-col bg-slate-950 text-white">
                <div className={`border-b border-white/10 py-4 ${isCollapsed ? 'px-3' : 'px-4'}`}>
                    <Link
                        href="/admin"
                        title="Painel Admin"
                        onClick={() => setMobileOpen(false)}
                        className="block"
                    >
                        <BrandLogo
                            theme="dark"
                            subtitle="Painel Admin"
                            compact={isCollapsed}
                            showBeta
                        />
                    </Link>
                </div>

                <nav className={`flex-1 space-y-3 overflow-y-auto py-4 ${isCollapsed ? 'px-2' : 'px-3'}`}>
                    {NAV_GROUPS.map((group) => {
                        const groupHasActive = group.items.some((item) =>
                            item.href === '/admin'
                                ? currentPath === '/admin'
                                : currentPath.startsWith(item.href) ||
                                  (item.href === '/admin/leads' &&
                                      currentPath.startsWith('/admin/calculos-salvos')),
                        );
                        const isOpen = isCollapsed || (openGroups[group.id] ?? true);

                        return (
                            <div key={group.id}>
                                {!isCollapsed ? (
                                    <button
                                        type="button"
                                        onClick={() => toggleGroup(group.id)}
                                        aria-expanded={isOpen}
                                        className="mb-1 flex w-full items-center justify-between rounded-lg px-2.5 py-1 text-left text-[10px] font-semibold uppercase tracking-wider text-slate-400 transition hover:bg-white/5 hover:text-white"
                                    >
                                        <span className="flex items-center gap-1.5">
                                            <span>{group.title}</span>
                                            {!isOpen && groupHasActive && (
                                                <span className="h-1.5 w-1.5 rounded-full bg-indigo-400" />
                                            )}
                                        </span>
                                        <svg
                                            viewBox="0 0 20 20"
                                            fill="currentColor"
                                            className={`h-3.5 w-3.5 transition-transform duration-150 ${
                                                isOpen ? 'rotate-0' : '-rotate-90'
                                            }`}
                                        >
                                            <path
                                                fillRule="evenodd"
                                                d="M5.23 7.21a.75.75 0 011.06.02L10 11.168l3.71-3.938a.75.75 0 111.08 1.04l-4.25 4.5a.75.75 0 01-1.08 0l-4.25-4.5a.75.75 0 01.02-1.06z"
                                                clipRule="evenodd"
                                            />
                                        </svg>
                                    </button>
                                ) : (
                                    <div className="mx-2 mb-2 border-t border-white/10" />
                                )}

                                {isOpen && (
                                    <div className="space-y-0.5">
                                        {group.items.map((item) => {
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
                                                    title={item.label}
                                                    onClick={() => setMobileOpen(false)}
                                                    className={`flex items-center whitespace-nowrap rounded-xl py-2 text-xs font-medium transition ${
                                                        isCollapsed ? 'justify-center px-2' : 'gap-2.5 px-3'
                                                    } ${
                                                        active
                                                            ? 'bg-white text-slate-950 shadow-xs'
                                                            : 'text-slate-300 hover:bg-white/10 hover:text-white'
                                                    }`}
                                                >
                                                    <Icon d={item.icon} />
                                                    {!isCollapsed && <span>{item.label}</span>}
                                                </Link>
                                            );
                                        })}
                                    </div>
                                )}
                            </div>
                        );
                    })}
                </nav>

                {user && (
                    <div className="border-t border-white/10 p-3">
                        <div className={`flex items-center ${isCollapsed ? 'justify-center' : 'gap-2.5'}`}>
                            <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-indigo-500/20 text-xs font-bold text-indigo-300 ring-1 ring-indigo-400/30">
                                {user.name?.[0]?.toUpperCase() ?? 'A'}
                            </span>
                            {!isCollapsed && (
                                <div className="min-w-0 flex-1">
                                    <p className="truncate text-xs font-semibold text-white">{user.name}</p>
                                    <p className="truncate text-[11px] text-slate-400">{user.email}</p>
                                </div>
                            )}
                        </div>
                        {!isCollapsed && page.props.appBuild?.versao && (
                            <p
                                title={
                                    page.props.appBuild.built_at
                                        ? `Build ${page.props.appBuild.commit} em ${page.props.appBuild.built_at}`
                                        : `Commit ${page.props.appBuild.commit}`
                                }
                                className="mt-2 truncate font-mono text-[10px] text-slate-500"
                            >
                                v{page.props.appBuild.versao} · {page.props.appBuild.commit || 'dev'}
                            </p>
                        )}
                    </div>
                )}
            </div>
        );
    }

    return (
        <div className="flex min-h-screen bg-slate-50 text-slate-900">
            {/* Sidebar Desktop Retrátil */}
            <aside
                className={`hidden shrink-0 transition-all duration-200 lg:sticky lg:top-0 lg:block lg:h-screen ${
                    collapsed ? 'w-[72px]' : 'w-64'
                }`}
            >
                {renderSidebar(collapsed)}
            </aside>

            {/* Drawer Mobile */}
            {mobileOpen && (
                <div className="fixed inset-0 z-50 flex lg:hidden">
                    <div
                        className="fixed inset-0 bg-slate-950/50 backdrop-blur-xs"
                        onClick={() => setMobileOpen(false)}
                    />
                    <aside className="relative z-10 w-64 max-w-[80vw] shadow-xl">
                        {renderSidebar(false)}
                    </aside>
                </div>
            )}

            {/* Coluna Principal */}
            <div className="flex min-w-0 flex-1 flex-col">
                <header className="sticky top-0 z-30 border-b border-slate-200 bg-white/95 backdrop-blur">
                    <div className="flex h-14 items-center justify-between gap-3 px-4 sm:px-6 lg:px-8">
                        <div className="flex min-w-0 items-center gap-2.5">
                            <button
                                type="button"
                                onClick={() => setMobileOpen(true)}
                                aria-label="Abrir menu"
                                className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-slate-200 text-slate-600 hover:bg-slate-100 lg:hidden"
                            >
                                <Icon d="M4 6h16M4 12h16M4 18h16" />
                            </button>
                            <button
                                type="button"
                                onClick={toggleCollapse}
                                aria-label={collapsed ? 'Expandir barra lateral' : 'Recolher barra lateral'}
                                title={collapsed ? 'Expandir barra lateral' : 'Recolher barra lateral'}
                                className="hidden h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-slate-200 text-slate-600 transition hover:bg-slate-100 lg:inline-flex"
                            >
                                <Icon d={collapsed ? 'M13 5l7 7-7 7M5 5l7 7-7 7' : 'M11 19l-7-7 7-7m8 14l-7-7 7-7'} />
                            </button>
                            <span className="truncate text-sm font-semibold text-slate-800">{title}</span>
                        </div>

                        <div className="flex shrink-0 items-center gap-2 text-xs">
                            {page.props.appBuild?.versao && (
                                <a
                                    href="/saude"
                                    target="_blank"
                                    rel="noreferrer"
                                    title={
                                        [
                                            `Versão: v${page.props.appBuild.versao}`,
                                            page.props.appBuild.commit ? `Commit: ${page.props.appBuild.commit}` : '',
                                            page.props.appBuild.go_version ? page.props.appBuild.go_version : '',
                                            page.props.appBuild.built_at ? `Build: ${page.props.appBuild.built_at}` : '',
                                        ]
                                            .filter(Boolean)
                                            .join(' · ')
                                    }
                                    className="hidden items-center gap-1.5 whitespace-nowrap rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1 font-mono text-[11px] font-medium text-slate-600 transition hover:border-indigo-200 hover:bg-indigo-50 hover:text-indigo-700 md:inline-flex"
                                >
                                    <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                                    v{page.props.appBuild.versao}
                                    {page.props.appBuild.commit ? ` · ${page.props.appBuild.commit}` : ''}
                                </a>
                            )}
                            <a
                                href="/docs"
                                target="_blank"
                                rel="noreferrer"
                                className="hidden whitespace-nowrap rounded-lg border border-slate-200 px-3 py-1.5 font-medium text-slate-700 hover:bg-slate-100 sm:inline-flex"
                            >
                                Docs API ↗
                            </a>
                            <Link
                                href="/portal/calculadora"
                                className="hidden whitespace-nowrap rounded-lg border border-slate-200 px-3 py-1.5 font-medium text-slate-700 hover:bg-slate-100 sm:inline-flex"
                            >
                                Calculadora
                            </Link>
                            <Link
                                href="/portal"
                                className="whitespace-nowrap rounded-lg border border-slate-200 px-3 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                            >
                                Portal
                            </Link>
                            <button
                                type="button"
                                onClick={handleLogout}
                                className="whitespace-nowrap rounded-lg bg-slate-900 px-3 py-1.5 font-medium text-white hover:bg-rose-600"
                            >
                                Sair
                            </button>
                        </div>
                    </div>
                </header>

                <main className={`mx-auto w-full flex-1 px-4 py-7 sm:px-6 lg:px-8 ${collapsed ? 'max-w-[1440px]' : 'max-w-7xl'}`}>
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
                                <code className="break-all rounded-lg bg-white px-3 py-2 font-mono text-xs text-slate-900 ring-1 ring-amber-200">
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
                                <code className="break-all rounded-lg bg-white px-3 py-2 font-mono text-xs text-slate-900 ring-1 ring-indigo-200">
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
        </div>
    );
}
