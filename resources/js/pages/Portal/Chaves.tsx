import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';

interface Chave {
    id: number;
    nome: string;
    prefixo: string;
    revogada_em: string | null;
    ultimo_uso: string | null;
    created_at: string;
}

interface Props {
    chaves: Chave[];
}

interface FlashProps {
    flash?: {
        novaChave?: string | null;
    };
    [key: string]: unknown;
}

export default function Chaves({ chaves }: Props) {
    const page = usePage<FlashProps>();
    const novaChave = typeof page.props.flash?.novaChave === 'string' ? page.props.flash.novaChave : null;
    const [copiada, setCopiada] = useState(false);
    const [search, setSearch] = useState('');
    const [statusFilter, setStatusFilter] = useState('');

    const filtered = useMemo(
        () =>
            chaves.filter((c) => {
                const ativa = c.revogada_em === null;
                if (statusFilter === 'ativa' && !ativa) return false;
                if (statusFilter === 'revogada' && ativa) return false;
                return matchesSearch(search, [c.nome, c.prefixo]);
            }),
        [chaves, search, statusFilter],
    );

    const form = useForm({
        nome: '',
    });

    function handleCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/portal/chaves', {
            onSuccess: () => form.reset(),
        });
    }

    function handleRevoke(id: number, nome: string) {
        if (!window.confirm(`Tem certeza que deseja revogar a chave "${nome}"? Esta ação não pode ser desfeita.`)) {
            return;
        }
        router.delete(`/portal/chaves/${id}`);
    }

    async function handleCopy(value: string) {
        await navigator.clipboard.writeText(value);
        setCopiada(true);
        setTimeout(() => setCopiada(false), 2500);
    }

    return (
        <>
            <Head title="Minhas Chaves API — Portal do Cliente" />

            <PortalLayout
                title="Minhas Chaves de API"
                subtitle="Emita e revogue credenciais rj_live_... com hash criptográfico SHA-256."
            >
                {novaChave && (
                    <div className="mb-6 rounded-2xl border border-amber-300 bg-amber-50 p-5">
                        <p className="text-xs font-bold tracking-wide text-amber-900 uppercase">
                            Copie sua nova chave agora — exibida apenas uma vez
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-2">
                            <code className="rounded-lg bg-white px-3 py-2 font-mono text-xs text-slate-900 ring-1 ring-amber-200">
                                {novaChave}
                            </code>
                            <button
                                type="button"
                                onClick={() => handleCopy(novaChave)}
                                className="rounded-lg bg-slate-900 px-3 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                            >
                                {copiada ? 'Copiada!' : 'Copiar chave'}
                            </button>
                        </div>
                    </div>
                )}

                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                    <h2 className="text-sm font-semibold text-slate-900">Emitir Nova Chave</h2>
                    <form onSubmit={handleCreate} className="mt-3 flex flex-col gap-3 sm:flex-row">
                        <div className="grow">
                            <input
                                type="text"
                                required
                                value={form.data.nome}
                                onChange={(e) => form.setData('nome', e.target.value)}
                                placeholder="Ex: Integração CRM / Produção / n8n"
                                className="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:border-slate-900 focus:outline-none"
                            />
                            {form.errors.nome && (
                                <p className="mt-1 text-xs text-rose-600">{form.errors.nome}</p>
                            )}
                        </div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="shrink-0 rounded-xl bg-slate-900 px-5 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                        >
                            {form.processing ? 'Gerando...' : 'Gerar Chave rj_live_'}
                        </button>
                    </form>
                </div>

                <div className="mt-6 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar identificação ou prefixo..."
                        filters={[
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: 'ativa', label: 'Ativa' },
                                    { value: 'revogada', label: 'Revogada' },
                                ],
                            },
                        ]}
                        totalCount={chaves.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Identificação</th>
                                    <th className="px-4 py-3 font-semibold">Prefixo</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 font-semibold">Último Uso</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            {chaves.length === 0
                                                ? 'Nenhuma chave cadastrada ainda. Crie sua primeira chave acima.'
                                                : 'Nenhuma chave corresponde aos filtros aplicados.'}
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((chave) => {
                                        const ativa = chave.revogada_em === null;
                                        return (
                                            <tr key={chave.id}>
                                                <td className="px-4 py-3 font-medium text-slate-900">
                                                    {chave.nome}
                                                </td>
                                                <td className="px-4 py-3 font-mono text-slate-600">
                                                    {chave.prefixo}...
                                                </td>
                                                <td className="px-4 py-3">
                                                    <span
                                                        className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                                                            ativa
                                                                ? 'bg-emerald-100 text-emerald-800'
                                                                : 'bg-rose-100 text-rose-700'
                                                        }`}
                                                    >
                                                        {ativa ? 'Ativa' : 'Revogada'}
                                                    </span>
                                                </td>
                                                <td className="px-4 py-3 text-slate-500">
                                                    {chave.ultimo_uso
                                                        ? new Date(chave.ultimo_uso).toLocaleString('pt-BR')
                                                        : 'Nunca usada'}
                                                </td>
                                                <td className="px-4 py-3 text-right">
                                                    {ativa ? (
                                                        <button
                                                            type="button"
                                                            onClick={() => handleRevoke(chave.id, chave.nome)}
                                                            className="rounded-lg border border-rose-200 px-3 py-1 text-xs font-medium text-rose-700 hover:bg-rose-50"
                                                        >
                                                            Revogar
                                                        </button>
                                                    ) : (
                                                        <span className="text-slate-400">—</span>
                                                    )}
                                                </td>
                                            </tr>
                                        );
                                    })
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>
            </PortalLayout>
        </>
    );
}
