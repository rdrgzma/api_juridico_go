import { Head, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import AdminLayout from '../../layouts/AdminLayout';

interface AdminGedRow {
    id: number;
    uuid: string;
    owner_user_id: number;
    owner_nome: string;
    cliente_id: number | null;
    cliente_nome: string;
    visibilidade: 'privado' | 'escritorio';
    titulo: string;
    categoria: string;
    tags: string;
    descricao: string;
    nome_original: string;
    extensao: string;
    tamanho_bytes: number;
    sha256: string;
    created_at: string;
}

interface ClienteOpt {
    id: number;
    nome: string;
}

interface Props {
    documentos: AdminGedRow[];
    clientesOpts: ClienteOpt[];
    currentUserId: number;
}

function formatBytes(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export default function AdminGED({ documentos, clientesOpts, currentUserId }: Props) {
    const [uploadOpen, setUploadOpen] = useState(false);
    const [search, setSearch] = useState('');
    const [visFilter, setVisFilter] = useState('');

    const form = useForm({
        arquivo: null as File | null,
        titulo: '',
        categoria: 'operacional',
        visibilidade: 'escritorio' as 'escritorio' | 'privado',
        cliente_id: '',
        tags: '',
        descricao: '',
    });

    const filtered = useMemo(
        () =>
            documentos.filter((d) => {
                if (visFilter && d.visibilidade !== visFilter) return false;
                return matchesSearch(search, [
                    d.titulo,
                    d.nome_original,
                    d.categoria,
                    d.tags,
                    d.cliente_nome,
                    d.owner_nome,
                ]);
            }),
        [documentos, visFilter, search],
    );

    function handleUpload(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/ged', {
            forceFormData: true,
            onSuccess: () => {
                setUploadOpen(false);
                form.reset();
            },
        });
    }

    return (
        <>
            <Head title="GED Interno — Painel Admin" />

            <AdminLayout
                title="GED Interno (Admin & Colaboradores)"
                subtitle="Armazene documentos globais da equipe SaaS, contratos vinculados a clientes ou arquivos privados por colaborador."
            >
                <div className="mb-4 flex justify-end">
                    <button
                        type="button"
                        onClick={() => setUploadOpen(true)}
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Enviar Documento Interno
                    </button>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar título, arquivo, cliente SaaS ou tags..."
                        filters={[
                            {
                                key: 'vis',
                                label: 'Visibilidade',
                                value: visFilter,
                                onChange: setVisFilter,
                                options: [
                                    { value: 'escritorio', label: 'Global Admin & Colaboradores' },
                                    { value: 'privado', label: 'Privado (Somente eu)' },
                                ],
                            },
                        ]}
                        totalCount={documentos.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Documento</th>
                                    <th className="px-4 py-3 font-semibold">Cliente SaaS</th>
                                    <th className="px-4 py-3 font-semibold">Visibilidade / Autor</th>
                                    <th className="px-4 py-3 font-semibold">Tamanho / Data</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum documento interno cadastrado.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((d) => (
                                        <tr key={d.uuid}>
                                            <td className="px-4 py-3">
                                                <p className="font-semibold text-slate-900">{d.titulo}</p>
                                                <p className="text-[11px] text-slate-500">
                                                    {d.nome_original} ·{' '}
                                                    <span className="uppercase">{d.categoria}</span>
                                                </p>
                                            </td>
                                            <td className="px-4 py-3 text-slate-700">
                                                {d.cliente_nome || 'Global SaaS'}
                                            </td>
                                            <td className="px-4 py-3">
                                                <span
                                                    className={`inline-flex rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                        d.visibilidade === 'privado'
                                                            ? 'bg-amber-100 text-amber-800'
                                                            : 'bg-indigo-100 text-indigo-800'
                                                    }`}
                                                >
                                                    {d.visibilidade === 'privado'
                                                        ? 'Privado (Somente Dono)'
                                                        : 'Global Admin'}
                                                </span>
                                                <p className="mt-0.5 text-[11px] text-slate-500">
                                                    Por: {d.owner_nome || 'Admin'}
                                                </p>
                                            </td>
                                            <td className="px-4 py-3 whitespace-nowrap text-slate-600">
                                                <p>{formatBytes(d.tamanho_bytes)}</p>
                                                <p className="text-[10px] text-slate-400">
                                                    {new Date(d.created_at).toLocaleDateString('pt-BR')}
                                                </p>
                                            </td>
                                            <td className="px-4 py-3 text-right">
                                                <div className="flex flex-wrap justify-end gap-1.5">
                                                    <a
                                                        href={`/admin/ged/${d.uuid}/download`}
                                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Baixar
                                                    </a>
                                                    {(d.visibilidade === 'escritorio' ||
                                                        d.owner_user_id === currentUserId) && (
                                                        <button
                                                            type="button"
                                                            onClick={() => {
                                                                if (window.confirm(`Excluir "${d.titulo}"?`)) {
                                                                    router.delete(`/admin/ged/${d.uuid}`);
                                                                }
                                                            }}
                                                            className="rounded-lg border border-rose-200 px-2.5 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                                        >
                                                            Excluir
                                                        </button>
                                                    )}
                                                </div>
                                            </td>
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>

                {uploadOpen && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <form
                            onSubmit={handleUpload}
                            className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl bg-white p-6 shadow-xl"
                        >
                            <h2 className="text-base font-semibold text-slate-900">Enviar ao GED Interno</h2>
                            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Arquivo (máx. 20 MB) *
                                    </label>
                                    <input
                                        type="file"
                                        required
                                        onChange={(e) => form.setData('arquivo', e.target.files?.[0] ?? null)}
                                        className="mt-1 block w-full text-xs text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-indigo-50 file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-indigo-700"
                                    />
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">Título</label>
                                    <input
                                        type="text"
                                        value={form.data.titulo}
                                        onChange={(e) => form.setData('titulo', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Visibilidade</label>
                                    <select
                                        value={form.data.visibilidade}
                                        onChange={(e) =>
                                            form.setData(
                                                'visibilidade',
                                                e.target.value as 'escritorio' | 'privado',
                                            )
                                        }
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="escritorio">Global Admin &amp; Colaboradores</option>
                                        <option value="privado">Privado (Somente eu)</option>
                                    </select>
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Categoria</label>
                                    <select
                                        value={form.data.categoria}
                                        onChange={(e) => form.setData('categoria', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="operacional">Operacional</option>
                                        <option value="contrato">Contrato SaaS</option>
                                        <option value="financeiro">Financeiro / Fiscal</option>
                                        <option value="juridico">Jurídico Interno</option>
                                        <option value="outros">Outros</option>
                                    </select>
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Vincular a Cliente SaaS (opcional)
                                    </label>
                                    <select
                                        value={form.data.cliente_id}
                                        onChange={(e) => form.setData('cliente_id', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="">Nenhum (Arquivo Global Interno)</option>
                                        {clientesOpts.map((c) => (
                                            <option key={c.id} value={c.id}>
                                                {c.nome}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                            </div>
                            <div className="mt-5 flex justify-end gap-2">
                                <button
                                    type="button"
                                    onClick={() => setUploadOpen(false)}
                                    className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    Cancelar
                                </button>
                                <button
                                    type="submit"
                                    disabled={form.processing}
                                    className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
                                >
                                    {form.processing ? 'Enviando...' : 'Salvar Documento'}
                                </button>
                            </div>
                        </form>
                    </div>
                )}
            </AdminLayout>
        </>
    );
}
