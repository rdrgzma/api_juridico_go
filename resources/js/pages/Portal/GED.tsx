import { Head, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TabbedModal from '../../components/TabbedModal';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';

interface GedDocRow {
    id: number;
    uuid: string;
    owner_user_id: number;
    owner_nome: string;
    cliente_advogado_id: number | null;
    cliente_adv_nome: string;
    processo_juridico_id: number | null;
    processo_cnj: string;
    visibilidade: 'privado' | 'escritorio';
    titulo: string;
    categoria: string;
    tags: string;
    descricao: string;
    nome_original: string;
    mime_type: string;
    extensao: string;
    tamanho_bytes: number;
    sha256: string;
    created_at: string;
}

interface ClienteOpt {
    id: number;
    nome: string;
    cpf_cnpj: string;
}

interface ProcessoOpt {
    id: number;
    numero_cnj: string;
    titulo: string;
    cliente_advogado_id: number | null;
}

interface Props {
    documentos: GedDocRow[];
    clientesOpts: ClienteOpt[];
    processosOpts: ProcessoOpt[];
    currentUserId: number;
}

const CATEGORIAS = [
    { value: 'peticao', label: 'Petição / Peça' },
    { value: 'contrato', label: 'Contrato' },
    { value: 'procuracao', label: 'Procuração' },
    { value: 'documento_pessoal', label: 'RG / CPF / CNH / CNPJ' },
    { value: 'comprovante', label: 'Comprovante / Guia' },
    { value: 'laudo', label: 'Laudo / Perícia' },
    { value: 'audiencia', label: 'Ata / Audiência' },
    { value: 'outros', label: 'Outros' },
];

function formatBytes(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export default function GED({ documentos, clientesOpts, processosOpts, currentUserId }: Props) {
    const [uploadOpen, setUploadOpen] = useState(false);
    const [abaUpload, setAbaUpload] = useState<'arquivo' | 'vinculos'>('arquivo');
    const [editDoc, setEditDoc] = useState<GedDocRow | null>(null);
    const [abaEdit, setAbaEdit] = useState<'metadados' | 'vinculos'>('metadados');
    const [search, setSearch] = useState('');
    const [visFilter, setVisFilter] = useState('');
    const [catFilter, setCatFilter] = useState('');
    const [tab, setTab] = useState<'todos' | 'escritorio' | 'privado' | 'clientes' | 'processos'>('todos');

    const uploadForm = useForm({
        arquivo: null as File | null,
        titulo: '',
        categoria: 'peticao',
        visibilidade: 'escritorio' as 'escritorio' | 'privado',
        cliente_advogado_id: '',
        processo_juridico_id: '',
        tags: '',
        descricao: '',
    });

    const editForm = useForm({
        titulo: '',
        categoria: 'outros',
        visibilidade: 'escritorio' as 'escritorio' | 'privado',
        cliente_advogado_id: '',
        processo_juridico_id: '',
        tags: '',
        descricao: '',
    });

    const filtered = useMemo(
        () =>
            documentos.filter((d) => {
                if (tab === 'escritorio' && d.visibilidade !== 'escritorio') return false;
                if (tab === 'privado' && d.visibilidade !== 'privado') return false;
                if (tab === 'clientes' && !d.cliente_advogado_id) return false;
                if (tab === 'processos' && !d.processo_juridico_id) return false;
                if (visFilter && d.visibilidade !== visFilter) return false;
                if (catFilter && d.categoria !== catFilter) return false;
                return matchesSearch(search, [
                    d.titulo,
                    d.nome_original,
                    d.categoria,
                    d.tags,
                    d.descricao,
                    d.cliente_adv_nome,
                    d.processo_cnj,
                    d.owner_nome,
                    d.sha256,
                ]);
            }),
        [documentos, tab, visFilter, catFilter, search],
    );

    function handleUpload(e: FormEvent) {
        e.preventDefault();
        uploadForm.post('/portal/ged', {
            forceFormData: true,
            onSuccess: () => {
                setUploadOpen(false);
                uploadForm.reset();
            },
        });
    }

    function openEdit(d: GedDocRow) {
        setEditDoc(d);
        setAbaEdit('metadados');
        editForm.setData({
            titulo: d.titulo,
            categoria: d.categoria,
            visibilidade: d.visibilidade,
            cliente_advogado_id: d.cliente_advogado_id ? String(d.cliente_advogado_id) : '',
            processo_juridico_id: d.processo_juridico_id ? String(d.processo_juridico_id) : '',
            tags: d.tags || '',
            descricao: d.descricao || '',
        });
    }

    function handleEditSave(e: FormEvent) {
        e.preventDefault();
        if (!editDoc) return;
        router.put(
            `/portal/ged/${editDoc.uuid}`,
            {
                ...editForm.data,
                cliente_advogado_id: editForm.data.cliente_advogado_id
                    ? Number(editForm.data.cliente_advogado_id)
                    : null,
                processo_juridico_id: editForm.data.processo_juridico_id
                    ? Number(editForm.data.processo_juridico_id)
                    : null,
            },
            { onSuccess: () => setEditDoc(null) },
        );
    }

    return (
        <>
            <Head title="GED Jurídico — Portal do Cliente" />

            <PortalLayout
                title="GED — Gestão Eletrônica de Documentos"
                subtitle="Repositório seguro fora da raiz pública, vinculado a clientes e processos, com arquivos globais do escritório e privados por usuário."
            >
                <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                    <div className="flex flex-wrap gap-1 rounded-xl bg-slate-100 p-1 text-xs font-medium">
                        {(
                            [
                                { key: 'todos', label: 'Todos Acessíveis' },
                                { key: 'escritorio', label: 'Globais do Escritório' },
                                { key: 'privado', label: 'Meus Privados' },
                                { key: 'clientes', label: 'Por Cliente' },
                                { key: 'processos', label: 'Por Processo' },
                            ] as const
                        ).map((t) => (
                            <button
                                key={t.key}
                                type="button"
                                onClick={() => setTab(t.key)}
                                className={`rounded-lg px-3 py-1.5 transition ${
                                    tab === t.key
                                        ? 'bg-white text-slate-900 shadow-xs'
                                        : 'text-slate-600 hover:text-slate-900'
                                }`}
                            >
                                {t.label}
                            </button>
                        ))}
                    </div>

                    <button
                        type="button"
                        onClick={() => setUploadOpen(true)}
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Enviar Documento
                    </button>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar título, arquivo, tags, cliente, CNJ..."
                        filters={[
                            {
                                key: 'visibilidade',
                                label: 'Visibilidade',
                                value: visFilter,
                                onChange: setVisFilter,
                                options: [
                                    { value: 'escritorio', label: 'Global do Escritório' },
                                    { value: 'privado', label: 'Privado (somente eu)' },
                                ],
                            },
                            {
                                key: 'categoria',
                                label: 'Categoria',
                                value: catFilter,
                                onChange: setCatFilter,
                                options: CATEGORIAS,
                            },
                        ]}
                        totalCount={documentos.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Documento / Arquivo</th>
                                    <th className="px-4 py-3 font-semibold">Vínculo (Cliente / Processo)</th>
                                    <th className="px-4 py-3 font-semibold">Visibilidade / Dono</th>
                                    <th className="px-4 py-3 font-semibold">Tamanho / Data</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum documento encontrado neste filtro.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((d) => {
                                        const canInline =
                                            d.extensao === '.pdf' ||
                                            ['.png', '.jpg', '.jpeg', '.webp'].includes(d.extensao);
                                        return (
                                            <tr key={d.uuid}>
                                                <td className="px-4 py-3">
                                                    <p className="font-semibold text-slate-900">{d.titulo}</p>
                                                    <p className="text-[11px] text-slate-500">
                                                        {d.nome_original} ·{' '}
                                                        <span className="uppercase">{d.categoria}</span>
                                                    </p>
                                                    {d.tags && (
                                                        <p className="mt-0.5 text-[10px] text-indigo-600">
                                                            Tags: {d.tags}
                                                        </p>
                                                    )}
                                                </td>
                                                <td className="px-4 py-3">
                                                    {d.cliente_adv_nome && (
                                                        <p className="font-medium text-slate-800">
                                                            Cliente: {d.cliente_adv_nome}
                                                        </p>
                                                    )}
                                                    {d.processo_cnj && (
                                                        <p className="font-mono text-[11px] text-indigo-700">
                                                            CNJ: {d.processo_cnj}
                                                        </p>
                                                    )}
                                                    {!d.cliente_adv_nome && !d.processo_cnj && (
                                                        <span className="text-slate-400">Arquivo Global</span>
                                                    )}
                                                </td>
                                                <td className="px-4 py-3">
                                                    <span
                                                        className={`inline-flex rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                            d.visibilidade === 'privado'
                                                                ? 'bg-amber-100 text-amber-800'
                                                                : 'bg-emerald-100 text-emerald-800'
                                                        }`}
                                                    >
                                                        {d.visibilidade === 'privado'
                                                            ? 'Privado (Somente Dono)'
                                                            : 'Global do Escritório'}
                                                    </span>
                                                    <p className="mt-0.5 text-[11px] text-slate-500">
                                                        Por: {d.owner_nome || 'Usuário'}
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
                                                        {canInline && (
                                                            <a
                                                                href={`/portal/ged/${d.uuid}/download?inline=1`}
                                                                target="_blank"
                                                                rel="noreferrer"
                                                                className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-medium text-indigo-700 hover:bg-indigo-100"
                                                            >
                                                                Visualizar
                                                            </a>
                                                        )}
                                                        <a
                                                            href={`/portal/ged/${d.uuid}/download`}
                                                            className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Baixar
                                                        </a>
                                                        <button
                                                            type="button"
                                                            onClick={() => openEdit(d)}
                                                            className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Editar
                                                        </button>
                                                        {(d.visibilidade === 'escritorio' ||
                                                            d.owner_user_id === currentUserId) && (
                                                            <button
                                                                type="button"
                                                                onClick={() => {
                                                                    if (window.confirm(`Excluir "${d.titulo}" do GED?`)) {
                                                                        router.delete(`/portal/ged/${d.uuid}`);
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
                                        );
                                    })
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>

                {/* Modal Upload com Abas */}
                <TabbedModal
                    open={uploadOpen}
                    onClose={() => setUploadOpen(false)}
                    title="Enviar Documento ao GED"
                    subtitle="Segurança Zero-Trust: arquivos privados são acessíveis apenas por você."
                    maxWidthClass="max-w-lg"
                    tabs={[
                        { id: 'arquivo', label: 'Arquivo & Privacidade' },
                        { id: 'vinculos', label: 'Classificação & Vínculos' },
                    ]}
                    activeTab={abaUpload}
                    onTabChange={(id) => setAbaUpload(id as 'arquivo' | 'vinculos')}
                    onSubmit={handleUpload}
                    processing={uploadForm.processing}
                    submitDisabled={!uploadForm.data.arquivo}
                    submitLabel="Enviar para o GED"
                    submitProcessingLabel="Enviando..."
                >
                    {abaUpload === 'arquivo' && (
                        <div className="space-y-4">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Arquivo (PDF, DOCX, XLSX, imagens, ZIP, P7S — máx. 20 MB) *
                                </label>
                                <input
                                    type="file"
                                    onChange={(e) =>
                                        uploadForm.setData('arquivo', e.target.files?.[0] ?? null)
                                    }
                                    className="mt-1 block w-full text-xs text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-indigo-50 file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-indigo-700"
                                />
                                {uploadForm.data.arquivo && (
                                    <p className="mt-1 text-[11px] text-emerald-700">
                                        Selecionado: {uploadForm.data.arquivo.name} (
                                        {formatBytes(uploadForm.data.arquivo.size)})
                                    </p>
                                )}
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Título</label>
                                <input
                                    type="text"
                                    value={uploadForm.data.titulo}
                                    onChange={(e) => uploadForm.setData('titulo', e.target.value)}
                                    placeholder="Nome descritivo (ou usa o nome do arquivo)"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Visibilidade</label>
                                <select
                                    value={uploadForm.data.visibilidade}
                                    onChange={(e) =>
                                        uploadForm.setData(
                                            'visibilidade',
                                            e.target.value as 'escritorio' | 'privado',
                                        )
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="escritorio">Global do Escritório</option>
                                    <option value="privado">Privado (Somente eu posso ver)</option>
                                </select>
                            </div>
                        </div>
                    )}

                    {abaUpload === 'vinculos' && (
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                            <div className="sm:col-span-2">
                                <label className="block text-xs font-medium text-slate-700">Categoria</label>
                                <select
                                    value={uploadForm.data.categoria}
                                    onChange={(e) => uploadForm.setData('categoria', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    {CATEGORIAS.map((c) => (
                                        <option key={c.value} value={c.value}>
                                            {c.label}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Vincular ao Cliente (opcional)
                                </label>
                                <select
                                    value={uploadForm.data.cliente_advogado_id}
                                    onChange={(e) =>
                                        uploadForm.setData('cliente_advogado_id', e.target.value)
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="">Nenhum (Global / Geral)</option>
                                    {clientesOpts.map((c) => (
                                        <option key={c.id} value={c.id}>
                                            {c.nome}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Vincular ao Processo (opcional)
                                </label>
                                <select
                                    value={uploadForm.data.processo_juridico_id}
                                    onChange={(e) =>
                                        uploadForm.setData('processo_juridico_id', e.target.value)
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                >
                                    <option value="">Nenhum</option>
                                    {processosOpts.map((p) => (
                                        <option key={p.id} value={p.id}>
                                            {p.numero_cnj}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div className="sm:col-span-2">
                                <label className="block text-xs font-medium text-slate-700">
                                    Tags (separadas por vírgula)
                                </label>
                                <input
                                    type="text"
                                    value={uploadForm.data.tags}
                                    onChange={(e) => uploadForm.setData('tags', e.target.value)}
                                    placeholder="urgente, inicial, procuração"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                        </div>
                    )}
                </TabbedModal>

                {/* Modal Editar Metadados com Abas */}
                <TabbedModal
                    open={Boolean(editDoc)}
                    onClose={() => setEditDoc(null)}
                    title="Editar Documento"
                    subtitle={editDoc ? editDoc.nome_original : undefined}
                    maxWidthClass="max-w-lg"
                    tabs={[
                        { id: 'metadados', label: 'Metadados & Privacidade' },
                        { id: 'vinculos', label: 'Vínculos & Tags' },
                    ]}
                    activeTab={abaEdit}
                    onTabChange={(id) => setAbaEdit(id as 'metadados' | 'vinculos')}
                    onSubmit={handleEditSave}
                    submitLabel="Salvar Alterações"
                >
                    {editDoc && (
                        <>
                            {abaEdit === 'metadados' && (
                                <div className="space-y-4">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">Título *</label>
                                        <input
                                            type="text"
                                            value={editForm.data.titulo}
                                            onChange={(e) => editForm.setData('titulo', e.target.value)}
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">Categoria</label>
                                        <select
                                            value={editForm.data.categoria}
                                            onChange={(e) => editForm.setData('categoria', e.target.value)}
                                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                        >
                                            {CATEGORIAS.map((c) => (
                                                <option key={c.value} value={c.value}>
                                                    {c.label}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    {editDoc.owner_user_id === currentUserId && (
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Visibilidade
                                            </label>
                                            <select
                                                value={editForm.data.visibilidade}
                                                onChange={(e) =>
                                                    editForm.setData(
                                                        'visibilidade',
                                                        e.target.value as 'escritorio' | 'privado',
                                                    )
                                                }
                                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                            >
                                                <option value="escritorio">Global do Escritório</option>
                                                <option value="privado">Privado (Somente eu)</option>
                                            </select>
                                        </div>
                                    )}
                                </div>
                            )}

                            {abaEdit === 'vinculos' && (
                                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">Cliente</label>
                                        <select
                                            value={editForm.data.cliente_advogado_id}
                                            onChange={(e) =>
                                                editForm.setData('cliente_advogado_id', e.target.value)
                                            }
                                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                        >
                                            <option value="">Nenhum</option>
                                            {clientesOpts.map((c) => (
                                                <option key={c.id} value={c.id}>
                                                    {c.nome}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">Processo</label>
                                        <select
                                            value={editForm.data.processo_juridico_id}
                                            onChange={(e) =>
                                                editForm.setData('processo_juridico_id', e.target.value)
                                            }
                                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                        >
                                            <option value="">Nenhum</option>
                                            {processosOpts.map((p) => (
                                                <option key={p.id} value={p.id}>
                                                    {p.numero_cnj}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs font-medium text-slate-700">Tags</label>
                                        <input
                                            type="text"
                                            value={editForm.data.tags}
                                            onChange={(e) => editForm.setData('tags', e.target.value)}
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                        />
                                    </div>
                                </div>
                            )}
                        </>
                    )}
                </TabbedModal>
            </PortalLayout>
        </>
    );
}
