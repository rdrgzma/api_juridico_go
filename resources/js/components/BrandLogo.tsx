import { usePage } from '@inertiajs/react';

interface BrandMarkProps {
    className?: string;
}

export function BrandMark({ className = 'h-9 w-9' }: BrandMarkProps) {
    return (
        <svg
            viewBox="0 0 64 64"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
            className={`shrink-0 ${className}`}
            aria-hidden="true"
        >
            <defs>
                <linearGradient id="rj-brand-bg" x1="8" y1="6" x2="56" y2="58" gradientUnits="userSpaceOnUse">
                    <stop offset="0%" stopColor="#1E293B" />
                    <stop offset="55%" stopColor="#0F172A" />
                    <stop offset="100%" stopColor="#1E1B4B" />
                </linearGradient>
                <linearGradient id="rj-brand-accent" x1="16" y1="14" x2="48" y2="48" gradientUnits="userSpaceOnUse">
                    <stop offset="0%" stopColor="#38BDF8" />
                    <stop offset="100%" stopColor="#818CF8" />
                </linearGradient>
            </defs>
            <rect x="2" y="2" width="60" height="60" rx="15" fill="url(#rj-brand-bg)" />
            <rect
                x="2.75"
                y="2.75"
                width="58.5"
                height="58.5"
                rx="14.25"
                stroke="url(#rj-brand-accent)"
                strokeOpacity="0.45"
                strokeWidth="1.5"
            />
            <line x1="32" y1="15" x2="32" y2="48" stroke="#F8FAFC" strokeWidth="3" strokeLinecap="round" />
            <line x1="21" y1="48" x2="43" y2="48" stroke="#F8FAFC" strokeWidth="3" strokeLinecap="round" />
            <line x1="16" y1="22" x2="48" y2="22" stroke="#F8FAFC" strokeWidth="2.75" strokeLinecap="round" />
            <circle cx="32" cy="14.5" r="3.5" fill="url(#rj-brand-accent)" />
            <path d="M16 22L10.5 34.5H21.5L16 22Z" stroke="#94A3B8" strokeWidth="2" strokeLinejoin="round" />
            <path
                d="M9.5 34.5C9.5 38.09 12.41 40.5 16 40.5C19.59 40.5 22.5 38.09 22.5 34.5H9.5Z"
                fill="#F8FAFC"
            />
            <path d="M48 22L42.5 34.5H53.5L48 22Z" stroke="#94A3B8" strokeWidth="2" strokeLinejoin="round" />
            <path
                d="M41.5 34.5C41.5 38.09 44.41 40.5 48 40.5C51.59 40.5 54.5 38.09 54.5 34.5H41.5Z"
                fill="#38BDF8"
            />
        </svg>
    );
}

interface BrandLogoProps {
    title?: string;
    subtitle?: string;
    theme?: 'light' | 'dark';
    compact?: boolean;
    showBeta?: boolean;
    markClassName?: string;
}

export default function BrandLogo({
    title,
    subtitle,
    theme = 'light',
    compact = false,
    showBeta = true,
    markClassName = 'h-9 w-9',
}: BrandLogoProps) {
    const page = usePage<{ name?: string; [key: string]: unknown }>();
    const brandName = title || page.props?.name || 'Robô Jurídico';

    const titleColor = theme === 'dark' ? 'text-white' : 'text-slate-900';
    const subColor = theme === 'dark' ? 'text-slate-400' : 'text-slate-500';
    const betaBadgeClass =
        theme === 'dark'
            ? 'border-sky-400/30 bg-sky-500/15 text-sky-300'
            : 'border-indigo-200 bg-indigo-50 text-indigo-700';

    return (
        <div className={`flex min-w-0 items-center ${compact ? 'justify-center' : 'gap-3'}`}>
            <BrandMark className={markClassName} />
            {!compact && (
                <div className="min-w-0 leading-tight">
                    <div className="flex items-center gap-1.5">
                        <span className={`truncate text-sm font-semibold tracking-tight ${titleColor}`}>
                            {brandName}
                        </span>
                        {showBeta && (
                            <span
                                className={`inline-flex shrink-0 items-center rounded-md border px-1.5 py-0.5 text-[9px] font-bold tracking-wider uppercase ${betaBadgeClass}`}
                            >
                                Beta
                            </span>
                        )}
                    </div>
                    {subtitle && <span className={`mt-0.5 block truncate text-[11px] ${subColor}`}>{subtitle}</span>}
                </div>
            )}
        </div>
    );
}
