import { useEffect, type FormEvent, type ReactNode } from 'react';

export interface ModalTab {
    id: string;
    label: string;
    badge?: string | number;
}

interface TabbedModalProps {
    open: boolean;
    onClose: () => void;
    title: string;
    subtitle?: string;
    tabs?: ModalTab[];
    activeTab?: string;
    onTabChange?: (tabId: string) => void;
    maxWidthClass?: string;
    onSubmit?: (e: FormEvent) => void;
    errorBanner?: string | null;
    footerExtra?: ReactNode;
    footerLeft?: ReactNode;
    footerRight?: ReactNode;
    cancelLabel?: string;
    submitLabel?: string;
    submitProcessingLabel?: string;
    processing?: boolean;
    submitDisabled?: boolean;
    submitTone?: 'dark' | 'indigo' | 'emerald';
    showTabNavArrows?: boolean;
    children: ReactNode;
}

export default function TabbedModal({
    open,
    onClose,
    title,
    subtitle,
    tabs,
    activeTab,
    onTabChange,
    maxWidthClass = 'max-w-2xl',
    onSubmit,
    errorBanner,
    footerExtra,
    footerLeft,
    footerRight,
    cancelLabel = 'Cancelar',
    submitLabel = 'Salvar',
    submitProcessingLabel = 'Salvando...',
    processing = false,
    submitDisabled = false,
    submitTone = 'dark',
    showTabNavArrows = true,
    children,
}: TabbedModalProps) {
    useEffect(() => {
        if (!open) return;
        const onKeyDown = (e: KeyboardEvent) => {
            if (e.key === 'Escape') {
                onClose();
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [open, onClose]);

    if (!open) return null;

    const tabList = tabs ?? [];
    const currentIdx = tabList.findIndex((t) => t.id === activeTab);
    const hasPrev = showTabNavArrows && tabList.length > 1 && currentIdx > 0;
    const hasNext = showTabNavArrows && tabList.length > 1 && currentIdx >= 0 && currentIdx < tabList.length - 1;

    const submitToneCls =
        submitTone === 'indigo'
            ? 'bg-indigo-600 hover:bg-indigo-500'
            : submitTone === 'emerald'
              ? 'bg-emerald-600 hover:bg-emerald-500'
              : 'bg-slate-900 hover:bg-slate-800';

    const bodyAndFooter = (
        <>
            <div className="flex-1 overflow-y-auto px-6 py-5">
                {errorBanner && (
                    <div className="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs font-medium text-rose-800">
                        {errorBanner}
                    </div>
                )}
                {children}
            </div>

            {(footerExtra || footerLeft || footerRight || onSubmit || hasPrev || hasNext) && (
                <div className="border-t border-slate-200 bg-slate-50/70 px-6 py-4">
                    {footerExtra && <div className="mb-3">{footerExtra}</div>}

                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex items-center gap-1.5 text-[11px] text-slate-500">
                            {footerLeft ?? (
                                <>
                                    {hasPrev && onTabChange && (
                                        <button
                                            type="button"
                                            onClick={() => onTabChange(tabList[currentIdx - 1].id)}
                                            className="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                                        >
                                            ← Anterior
                                        </button>
                                    )}
                                    {hasNext && onTabChange && (
                                        <button
                                            type="button"
                                            onClick={() => onTabChange(tabList[currentIdx + 1].id)}
                                            className="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                                        >
                                            Próxima aba →
                                        </button>
                                    )}
                                </>
                            )}
                        </div>

                        <div className="flex items-center gap-2">
                            {footerRight ??
                                (onSubmit && (
                                    <>
                                        <button
                                            type="button"
                                            onClick={onClose}
                                            className="rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                        >
                                            {cancelLabel}
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing || submitDisabled}
                                            className={`inline-flex items-center gap-2 rounded-xl px-4 py-2 text-xs font-semibold text-white disabled:opacity-60 ${submitToneCls}`}
                                        >
                                            {processing && (
                                                <span className="h-3 w-3 animate-spin rounded-full border-2 border-white border-t-transparent" />
                                            )}
                                            <span>{processing ? submitProcessingLabel : submitLabel}</span>
                                        </button>
                                    </>
                                ))}
                        </div>
                    </div>
                </div>
            )}
        </>
    );

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4 backdrop-blur-[1px]"
            role="dialog"
            aria-modal="true"
        >
            <div
                className={`flex max-h-[90vh] w-full ${maxWidthClass} flex-col overflow-hidden rounded-2xl bg-white shadow-xl`}
            >
                <div className={`border-b border-slate-200 px-6 pt-5 ${tabList.length > 0 ? 'pb-0' : 'pb-4'}`}>
                    <div className={`flex items-start justify-between gap-3 ${tabList.length > 0 ? 'pb-4' : ''}`}>
                        <div className="min-w-0">
                            <h2 className="text-base font-semibold text-slate-900">{title}</h2>
                            {subtitle && <p className="mt-0.5 text-xs text-slate-500">{subtitle}</p>}
                        </div>
                        <button
                            type="button"
                            onClick={onClose}
                            aria-label="Fechar modal"
                            className="shrink-0 rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
                        >
                            ✕
                        </button>
                    </div>

                    {tabList.length > 0 && onTabChange && (
                        <nav className="-mb-px flex gap-1 overflow-x-auto" aria-label="Abas do modal">
                            {tabList.map((aba) => {
                                const ativa = activeTab === aba.id;
                                return (
                                    <button
                                        key={aba.id}
                                        type="button"
                                        onClick={() => onTabChange(aba.id)}
                                        className={`flex shrink-0 items-center gap-1.5 border-b-2 px-3.5 py-2.5 text-xs font-semibold transition ${
                                            ativa
                                                ? 'border-slate-900 text-slate-900'
                                                : 'border-transparent text-slate-500 hover:border-slate-300 hover:text-slate-800'
                                        }`}
                                    >
                                        <span>{aba.label}</span>
                                        {aba.badge !== undefined && aba.badge !== '' && (
                                            <span
                                                className={`rounded-full px-1.5 py-0.5 text-[10px] font-semibold ${
                                                    ativa
                                                        ? 'bg-slate-900 text-white'
                                                        : 'bg-slate-100 text-slate-600'
                                                }`}
                                            >
                                                {aba.badge}
                                            </span>
                                        )}
                                    </button>
                                );
                            })}
                        </nav>
                    )}
                </div>

                {onSubmit ? (
                    <form onSubmit={onSubmit} className="flex min-h-0 flex-1 flex-col">
                        {bodyAndFooter}
                    </form>
                ) : (
                    <div className="flex min-h-0 flex-1 flex-col">{bodyAndFooter}</div>
                )}
            </div>
        </div>
    );
}
