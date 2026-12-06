import type { ReactNode } from 'react';

export interface TableFilterOption {
    value: string;
    label: string;
}

export interface TableFilterSelect {
    key: string;
    label: string;
    value: string;
    onChange: (value: string) => void;
    options: TableFilterOption[];
}

interface TableToolbarProps {
    search: string;
    onSearchChange: (value: string) => void;
    placeholder?: string;
    filters?: TableFilterSelect[];
    totalCount: number;
    filteredCount: number;
    extra?: ReactNode;
    onReset?: () => void;
}

export function normalizeText(val: unknown): string {
    return String(val ?? '')
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase()
        .trim();
}

export function matchesSearch(query: string, fields: unknown[]): boolean {
    const q = normalizeText(query);
    if (!q) return true;
    return fields.some((field) => normalizeText(field).includes(q));
}

export default function TableToolbar({
    search,
    onSearchChange,
    placeholder = 'Pesquisar na tabela...',
    filters = [],
    totalCount,
    filteredCount,
    extra,
    onReset,
}: TableToolbarProps) {
    const hasActiveFilters = search.trim() !== '' || filters.some((f) => f.value !== '');

    function handleClear() {
        onSearchChange('');
        filters.forEach((f) => f.onChange(''));
        onReset?.();
    }

    return (
        <div className="flex flex-col gap-3 border-b border-slate-200 bg-slate-50/70 px-4 py-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
            <div className="flex flex-1 flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
                <div className="relative min-w-[220px] flex-1 sm:max-w-xs">
                    <svg
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth={2}
                        className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400"
                    >
                        <circle cx="11" cy="11" r="8" />
                        <path d="M21 21l-4.35-4.35" />
                    </svg>
                    <input
                        type="search"
                        value={search}
                        onChange={(e) => onSearchChange(e.target.value)}
                        placeholder={placeholder}
                        className="w-full rounded-xl border border-slate-200 bg-white py-1.5 pr-3 pl-9 text-xs text-slate-800 placeholder:text-slate-400 focus:border-indigo-400 focus:outline-none"
                    />
                </div>

                {filters.map((filter) => (
                    <select
                        key={filter.key}
                        aria-label={filter.label}
                        value={filter.value}
                        onChange={(e) => filter.onChange(e.target.value)}
                        className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-700 focus:border-indigo-400 focus:outline-none"
                    >
                        <option value="">{filter.label}: Todos</option>
                        {filter.options.map((opt) => (
                            <option key={opt.value} value={opt.value}>
                                {opt.label}
                            </option>
                        ))}
                    </select>
                ))}

                {hasActiveFilters && (
                    <button
                        type="button"
                        onClick={handleClear}
                        className="self-start rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-100 sm:self-auto"
                    >
                        Limpar filtros
                    </button>
                )}
            </div>

            <div className="flex flex-wrap items-center gap-2">
                <span className="rounded-full bg-white px-2.5 py-1 text-[11px] font-medium text-slate-500 ring-1 ring-slate-200">
                    {filteredCount === totalCount
                        ? `${totalCount} registro(s)`
                        : `${filteredCount} de ${totalCount}`}
                </span>
                {extra}
            </div>
        </div>
    );
}
