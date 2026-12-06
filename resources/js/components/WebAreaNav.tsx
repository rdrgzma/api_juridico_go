import { Link, usePage } from '@inertiajs/react';

interface PageSharedProps {
    auth?: { user?: { role?: string } | null };
    portalCliente?: {
        permite_relatorios?: boolean;
        permite_calculadora?: boolean;
    } | null;
    [key: string]: unknown;
}

export default function WebAreaNav() {
    const page = usePage<PageSharedProps>();
    const path = page.url.split('?')[0];
    const isAdmin = page.props.auth?.user?.role === 'admin';
    const permiteRelatorios = page.props.portalCliente?.permite_relatorios ?? isAdmin;
    const permiteCalculadora = page.props.portalCliente?.permite_calculadora ?? isAdmin;

    const tabs = [
        { href: '/portal/web', label: 'Visão Geral', exact: true },
        { href: '/portal/web/processos', label: 'Processos & CNJ' },
        { href: '/portal/web/oab', label: 'OAB & DJEN' },
        { href: '/portal/web/prazos', label: 'Prazos & Feriados' },
        { href: '/portal/web/financeiro', label: 'Financiamento & Índices' },
        { href: '/portal/web/webhooks', label: 'Webhooks Push' },
        ...(permiteRelatorios ? [{ href: '/portal/relatorios', label: 'Relatórios PDF' }] : []),
        ...(permiteCalculadora ? [{ href: '/portal/calculadora', label: 'Calculadora Judicial' }] : []),
    ];

    return (
        <div className="mb-6 flex flex-wrap items-center gap-1.5 rounded-2xl border border-slate-200 bg-white p-1.5 shadow-xs">
            {tabs.map((tab) => {
                const active = tab.exact
                    ? path === tab.href
                    : path === tab.href || path.startsWith(tab.href + '/');

                return (
                    <Link
                        key={tab.href}
                        href={tab.href}
                        className={`rounded-xl px-3 py-2 text-xs font-medium transition ${
                            active
                                ? 'bg-indigo-600 text-white shadow-xs'
                                : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
                        }`}
                    >
                        {tab.label}
                    </Link>
                );
            })}
        </div>
    );
}
