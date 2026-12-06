export function getCsrfToken(): string {
    const meta = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]');
    return meta?.content ?? '';
}

export function csrfHeaders(extra: Record<string, string> = {}): Record<string, string> {
    return {
        'X-CSRF-TOKEN': getCsrfToken(),
        Accept: 'application/json',
        ...extra,
    };
}

export function formatBRL(value: string | number | null | undefined): string {
    const num = typeof value === 'number' ? value : Number.parseFloat(String(value ?? '0'));
    if (Number.isNaN(num)) {
        return 'R$ 0,00';
    }
    return new Intl.NumberFormat('pt-BR', {
        style: 'currency',
        currency: 'BRL',
    }).format(num);
}

export function formatDateBR(iso: string | null | undefined): string {
    if (!iso) {
        return '—';
    }
    const clean = iso.slice(0, 10);
    const parts = clean.split('-');
    if (parts.length === 3) {
        return `${parts[2]}/${parts[1]}/${parts[0]}`;
    }
    return iso;
}
