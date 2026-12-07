import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import BrandLogo from '../components/BrandLogo';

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
    permite_relatorios?: boolean;
    permite_equipe_whitelabel?: boolean;
    permite_agenda?: boolean;
    agenda_multi_colaboradores?: boolean;
    permite_cadastros_juridicos?: boolean;
    permite_ged?: boolean;
    permite_faturamento_cliente?: boolean;
    permite_calculadora?: boolean;
    permite_mni?: boolean;
    permite_alertas?: boolean;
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
    appBuild?: {
        versao?: string;
        commit?: string;
        built_at?: string;
        go_version?: string;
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
    icon: ReactNode;
    highlight?: boolean;
    exact?: boolean;
}

interface NavGroup {
    id: string;
    title: string;
    items: NavItem[];
}

const PERFIL_BADGE: Record<string, { label: string; className: string }> = {
    web: { label: 'Cliente Web', className: 'bg-indigo-50 text-indigo-700 ring-1 ring-indigo-200' },
    api: { label: 'Somente API', className: 'bg-slate-100 text-slate-700 ring-1 ring-slate-200' },
    ambos: { label: 'Web + API', className: 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200' },
};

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

export default function PortalLayout({ title, subtitle, children }: PortalLayoutProps) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const portalCliente = page.props.portalCliente;
    const toast = page.props.flash?.toast;
    const erro = page.props.flash?.erro;
    const currentPath = page.url.split('?')[0];
    const [mobileOpen, setMobileOpen] = useState(false);
    const [collapsed, setCollapsed] = useState(false);
    const [openGroups, setOpenGroups] = useState<Record<string, boolean>>({});

    useEffect(() => {
        try {
            if (localStorage.getItem('rj_portal_sidebar_collapsed') === '1') {
                setCollapsed(true);
            }
            const rawGroups = localStorage.getItem('rj_portal_open_groups');
            if (rawGroups) {
                const parsed = JSON.parse(rawGroups);
                if (parsed && typeof parsed === 'object') {
                    setOpenGroups(parsed);
                }
            }
        } catch {
            // ignore storage errors
        }
    }, []);

    function toggleCollapse() {
        setCollapsed((prev) => {
            const next = !prev;
            try {
                localStorage.setItem('rj_portal_sidebar_collapsed', next ? '1' : '0');
            } catch {
                // ignore
            }
            return next;
        });
    }

    function toggleGroup(groupId: string) {
        setOpenGroups((prev) => {
            const current = prev[groupId] ?? true;
            const next = { ...prev, [groupId]: !current };
            try {
                localStorage.setItem('rj_portal_open_groups', JSON.stringify(next));
            } catch {
                // ignore
            }
            return next;
        });
    }

    const isAdminUser = user?.role === 'admin';
    const permiteWeb = portalCliente?.permite_web ?? isAdminUser;
    const permiteAPI = portalCliente?.permite_api ?? true;
    const permiteRelatorios = portalCliente?.permite_relatorios ?? isAdminUser;
    const permiteEquipe = portalCliente?.permite_equipe_whitelabel ?? isAdminUser;
    const permiteAgenda = portalCliente?.permite_agenda ?? isAdminUser;
    const permiteCadastros = portalCliente?.permite_cadastros_juridicos ?? isAdminUser;
    const permiteGED = portalCliente?.permite_ged ?? isAdminUser;
    const permiteCalculadora = portalCliente?.permite_calculadora ?? isAdminUser;
    const permiteMNI = portalCliente?.permite_mni ?? isAdminUser;
    const permiteAlertas = portalCliente?.permite_alertas ?? isAdminUser;
    const perfilInfo = PERFIL_BADGE[portalCliente?.perfil ?? 'api'] ?? PERFIL_BADGE.api;

    const operacaoItems: NavItem[] = [
        ...(permiteCalculadora
            ? [
                  {
                      href: '/portal/calculadora',
                      label: 'Calculadora Judicial',
                      icon: <Icon d="M9 7h6m0 10v-3m-3 3h.01M9 17h.01M9 14h.01M12 14h.01M15 11h.01M12 11h.01M9 11h.01M7 21h10a2 2 0 002-2V5a2 2 0 00-2-2H7a2 2 0 00-2 2v14a2 2 0 002 2z" />,
                  },
                  {
                      href: '/portal/calculos',
                      label: 'Meus Cálculos',
                      icon: <Icon d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />,
                  },
              ]
            : []),
        ...(permiteRelatorios
            ? [
                  {
                      href: '/portal/relatorios',
                      label: 'Relatórios',
                      icon: <Icon d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />,
                  },
              ]
            : []),
        ...(permiteAlertas
            ? [
                  {
                      href: '/portal/alertas',
                      label: 'Alertas & E-mail',
                      icon: <Icon d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />,
                  },
              ]
            : []),
        ...(permiteMNI
            ? [
                  {
                      href: '/portal/credenciais-tribunais',
                      label: 'Cofre MNI & Cert. A1',
                      icon: <Icon d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />,
                  },
              ]
            : []),
        ...(permiteAgenda
            ? [
                  {
                      href: '/portal/agenda',
                      label: 'Agenda',
                      icon: <Icon d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />,
                  },
              ]
            : []),
        ...(permiteCadastros
            ? [
                  {
                      href: '/portal/clientes-adv',
                      label: 'Meus Clientes',
                      icon: <Icon d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z" />,
                  },
                  {
                      href: '/portal/processos',
                      label: 'Carteira de Processos',
                      icon: <Icon d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />,
                  },
              ]
            : []),
        ...(permiteGED
            ? [
                  {
                      href: '/portal/ged',
                      label: 'GED / Documentos',
                      icon: <Icon d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />,
                  },
              ]
            : []),
    ];

    const navGroups: NavGroup[] = [
        {
            id: 'plataforma',
            title: 'Plataforma',
            items: [
                {
                    href: '/portal',
                    label: 'Meu Plano & Cota',
                    exact: true,
                    icon: <Icon d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />,
                },
                {
                    href: '/portal/faturas',
                    label: 'Minhas Faturas',
                    icon: <Icon d="M9 14l6-6m-5.5.5h.01m4.99 5h.01M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16l3.5-2 3.5 2 3.5-2 3.5 2z" />,
                },
            ],
        },
        ...(permiteWeb
            ? [
                  {
                      id: 'web',
                      title: 'Área Web',
                      items: [
                          {
                              href: '/portal/web',
                              label: 'Visão Geral Web',
                              highlight: true,
                              exact: true,
                              icon: <Icon d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-4 0h4" />,
                          },
                          {
                              href: '/portal/web/processos',
                              label: 'Processos & CNJ',
                              icon: <Icon d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />,
                          },
                          {
                              href: '/portal/web/oab',
                              label: 'OAB & DJEN',
                              icon: <Icon d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />,
                          },
                          {
                              href: '/portal/web/prazos',
                              label: 'Prazos & Feriados',
                              icon: <Icon d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />,
                          },
                          {
                              href: '/portal/web/financeiro',
                              label: 'Financiamento & Índices',
                              icon: <Icon d="M7 12l3-3 3 3 4-4M8 21l4-4 4 4M3 4h18M4 4h16v12a1 1 0 01-1 1H5a1 1 0 01-1-1V4z" />,
                          },
                          {
                              href: '/portal/web/webhooks',
                              label: 'Webhooks Push',
                              icon: <Icon d="M13 10V3L4 14h7v7l9-11h-7z" />,
                          },
                      ],
                  },
              ]
            : []),
        ...(operacaoItems.length > 0
            ? [
                  {
                      id: 'operacao',
                      title: 'Operação Jurídica',
                      items: operacaoItems,
                  },
              ]
            : []),
        ...(permiteAPI
            ? [
                  {
                      id: 'api',
                      title: 'API & Desenvolvedor',
                      items: [
                          {
                              href: '/portal/chaves',
                              label: 'Minhas Chaves API',
                              icon: <Icon d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />,
                          },
                          {
                              href: '/portal/usos',
                              label: 'Histórico de Uso',
                              icon: <Icon d="M9 17v-2m3 2v-4m3 4v-6m2 10H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />,
                          },
                          {
                              href: '/portal/documentacao',
                              label: 'Documentação API',
                              icon: <Icon d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4" />,
                          },
                      ],
                  },
              ]
            : []),
        {
            id: 'conta',
            title: permiteEquipe ? 'Escritório & Conta' : 'Minha Conta',
            items: [
                ...(permiteEquipe
                    ? [
                          {
                              href: '/portal/equipe',
                              label: 'Equipe & Marca',
                              icon: <Icon d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z" />,
                          },
                      ]
                    : []),
                {
                    href: '/portal/perfil',
                    label: 'Meu Perfil',
                    icon: <Icon d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />,
                },
            ],
        },
    ];

    function isActive(item: NavItem) {
        if (item.exact) {
            if (item.href === '/portal') {
                return currentPath === '/portal' || currentPath === '/portal/meu-plano';
            }
            return currentPath === item.href;
        }
        return currentPath === item.href || currentPath.startsWith(item.href + '/');
    }

    function handleLogout() {
        router.post('/logout');
    }

    function renderSidebarContent(isCollapsed: boolean) {
        return (
            <div className="flex h-full flex-col">
                <div className={`border-b border-slate-100 py-4 ${isCollapsed ? 'px-3' : 'px-4'}`}>
                    <Link
                        href={permiteWeb && !permiteAPI ? '/portal/web' : '/portal'}
                        className="block"
                        onClick={() => setMobileOpen(false)}
                        title="Portal do Cliente"
                    >
                        <BrandLogo
                            theme="light"
                            subtitle="Portal do Cliente"
                            compact={isCollapsed}
                            showBeta
                        />
                    </Link>
                    {!isCollapsed && (
                        <div className="mt-3 flex items-center justify-between gap-2">
                            <span
                                className={`inline-flex rounded-full px-2 py-0.5 text-[10px] font-semibold ${perfilInfo.className}`}
                            >
                                {perfilInfo.label}
                            </span>
                            {portalCliente?.plano && (
                                <span className="truncate rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-medium uppercase text-slate-600">
                                    {portalCliente.plano}
                                </span>
                            )}
                        </div>
                    )}
                </div>

                <nav className={`flex-1 space-y-3 overflow-y-auto py-4 ${isCollapsed ? 'px-2' : 'px-3'}`}>
                    {navGroups.map((group) => {
                        const groupHasActive = group.items.some((it) => isActive(it));
                        const isOpen = isCollapsed || (openGroups[group.id] ?? true);

                        return (
                            <div key={group.id}>
                                {!isCollapsed ? (
                                    <button
                                        type="button"
                                        onClick={() => toggleGroup(group.id)}
                                        aria-expanded={isOpen}
                                        className="mb-1 flex w-full items-center justify-between rounded-lg px-2.5 py-1 text-left text-[10px] font-semibold uppercase tracking-wider text-slate-400 transition hover:bg-slate-50 hover:text-slate-700"
                                    >
                                        <span className="flex items-center gap-1.5">
                                            <span>{group.title}</span>
                                            {!isOpen && groupHasActive && (
                                                <span className="h-1.5 w-1.5 rounded-full bg-indigo-500" />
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
                                    <div className="mx-2 mb-2 border-t border-slate-100" />
                                )}

                                {isOpen && (
                                    <div className="space-y-0.5">
                                        {group.items.map((item) => {
                                            const active = isActive(item);
                                            return (
                                                <Link
                                                    key={item.href}
                                                    href={item.href}
                                                    title={item.label}
                                                    onClick={() => setMobileOpen(false)}
                                                    className={`flex items-center whitespace-nowrap rounded-xl py-2 text-xs font-medium transition ${
                                                        isCollapsed ? 'justify-center px-2' : 'gap-2.5 px-2.5'
                                                    } ${
                                                        active
                                                            ? item.highlight
                                                                ? 'bg-indigo-600 text-white shadow-xs'
                                                                : 'bg-slate-900 text-white shadow-xs'
                                                            : item.highlight
                                                              ? 'bg-indigo-50/70 text-indigo-700 hover:bg-indigo-100'
                                                              : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
                                                    }`}
                                                >
                                                    {item.icon}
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
                    <div className="border-t border-slate-100 p-2.5">
                        <Link
                            href="/portal/perfil"
                            title={`${user.name} (${user.email})`}
                            onClick={() => setMobileOpen(false)}
                            className={`flex items-center rounded-xl p-2 transition hover:bg-slate-50 ${
                                isCollapsed ? 'justify-center' : 'gap-2.5'
                            }`}
                        >
                            {user.avatar_url ? (
                                <img
                                    src={user.avatar_url}
                                    alt={user.name}
                                    className="h-8 w-8 shrink-0 rounded-full border border-slate-200 object-cover"
                                />
                            ) : (
                                <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-slate-900 text-xs font-bold text-white">
                                    {user.name?.[0]?.toUpperCase() ?? 'U'}
                                </span>
                            )}
                            {!isCollapsed && (
                                <div className="min-w-0 flex-1">
                                    <p className="truncate text-xs font-semibold text-slate-900">{user.name}</p>
                                    <p className="truncate text-[11px] text-slate-500">{user.email}</p>
                                </div>
                            )}
                        </Link>
                        {!isCollapsed && page.props.appBuild?.versao && (
                            <p
                                title={
                                    page.props.appBuild.built_at
                                        ? `Build ${page.props.appBuild.commit} em ${page.props.appBuild.built_at}`
                                        : `Commit ${page.props.appBuild.commit}`
                                }
                                className="mt-1 px-2 font-mono text-[10px] text-slate-400"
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
                className={`hidden shrink-0 border-r border-slate-200 bg-white transition-all duration-200 lg:sticky lg:top-0 lg:block lg:h-screen ${
                    collapsed ? 'w-[72px]' : 'w-64'
                }`}
            >
                {renderSidebarContent(collapsed)}
            </aside>

            {/* Drawer Mobile */}
            {mobileOpen && (
                <div className="fixed inset-0 z-50 flex lg:hidden">
                    <div
                        className="fixed inset-0 bg-slate-950/40 backdrop-blur-xs"
                        onClick={() => setMobileOpen(false)}
                    />
                    <aside className="relative z-10 w-64 max-w-[80vw] bg-white shadow-xl">
                        {renderSidebarContent(false)}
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
                                <span
                                    title={
                                        page.props.appBuild.built_at
                                            ? `Build ${page.props.appBuild.commit || 'dev'} em ${page.props.appBuild.built_at}`
                                            : `Versão v${page.props.appBuild.versao} · ${page.props.appBuild.commit || 'dev'}`
                                    }
                                    className="hidden items-center gap-1.5 whitespace-nowrap rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1 font-mono text-[11px] font-medium text-slate-600 sm:inline-flex"
                                >
                                    <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                                    v{page.props.appBuild.versao}
                                </span>
                            )}
                            {user?.role === 'admin' && (
                                <Link
                                    href="/admin"
                                    className="whitespace-nowrap rounded-lg bg-indigo-600 px-3 py-1.5 font-medium text-white transition hover:bg-indigo-500"
                                >
                                    Painel Admin
                                </Link>
                            )}
                            {permiteCalculadora && (
                                <Link
                                    href="/portal/calculadora"
                                    className="hidden whitespace-nowrap rounded-lg border border-slate-200 px-3 py-1.5 font-medium text-slate-700 transition hover:bg-slate-100 sm:inline-flex"
                                >
                                    Calculadora
                                </Link>
                            )}
                            <button
                                type="button"
                                onClick={handleLogout}
                                className="whitespace-nowrap rounded-lg border border-slate-200 px-3 py-1.5 font-medium text-slate-700 transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-700"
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

                    {typeof toast === 'string' && (
                        <div
                            role="status"
                            className="mb-6 flex items-center gap-2.5 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900"
                        >
                            <Icon d="M5 13l4 4L19 7" />
                            <span>{toast}</span>
                        </div>
                    )}

                    {typeof erro === 'string' && (
                        <div
                            role="alert"
                            className="mb-6 flex items-center gap-2.5 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
                        >
                            <Icon d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                            <span>{erro}</span>
                        </div>
                    )}

                    {children}
                </main>
            </div>
        </div>
    );
}
