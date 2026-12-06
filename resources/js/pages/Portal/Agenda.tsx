import { Head, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';

interface AgendaEvento {
    id: number;
    cliente_id: number | null;
    user_id: number;
    responsavel_user_id: number | null;
    titulo: string;
    tipo: string;
    numero_processo: string;
    tribunal: string;
    local_ou_link: string;
    descricao: string;
    inicio_em: string;
    fim_em: string;
    status: string;
    origem: string;
    google_event_id: string;
    outlook_event_id: string;
}

interface ColaboradorOption {
    id: number;
    name: string;
    email: string;
    avatar_url?: string;
}

interface Props {
    eventos: AgendaEvento[];
    colaboradores: ColaboradorOption[];
    multiColaboradores: boolean;
    conexoes: {
        google: { conectado: boolean; email: string };
        outlook: { conectado: boolean; email: string };
    };
    oauthDisponivel: {
        google: boolean;
        outlook: boolean;
    };
}

const TIPO_LABEL: Record<string, { label: string; badge: string }> = {
    audiencia: { label: 'Audiência', badge: 'bg-rose-100 text-rose-800' },
    prazo: { label: 'Prazo', badge: 'bg-amber-100 text-amber-800' },
    reuniao: { label: 'Reunião', badge: 'bg-indigo-100 text-indigo-800' },
    diligencia: { label: 'Diligência', badge: 'bg-emerald-100 text-emerald-800' },
    outro: { label: 'Outro', badge: 'bg-slate-100 text-slate-700' },
};

const STATUS_LABEL: Record<string, { label: string; badge: string }> = {
    agendado: { label: 'Agendado', badge: 'bg-indigo-50 text-indigo-700 ring-1 ring-indigo-200' },
    concluido: { label: 'Concluído', badge: 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200' },
    cancelado: { label: 'Cancelado', badge: 'bg-slate-100 text-slate-500 ring-1 ring-slate-200' },
};

function toLocalInput(iso: string): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '';
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function toGoogleDate(iso: string): string {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '';
    return d.toISOString().replace(/[-:]/g, '').replace(/\.\d{3}Z$/, 'Z');
}

function googleCalendarLink(ev: AgendaEvento): string {
    const params = new URLSearchParams({
        action: 'TEMPLATE',
        text: ev.titulo,
        dates: `${toGoogleDate(ev.inicio_em)}/${toGoogleDate(ev.fim_em)}`,
        details: [ev.numero_processo ? `Processo: ${ev.numero_processo}` : '', ev.descricao]
            .filter(Boolean)
            .join('\n'),
        location: ev.local_ou_link || '',
    });
    return `https://calendar.google.com/calendar/render?${params.toString()}`;
}

function outlookCalendarLink(ev: AgendaEvento): string {
    const params = new URLSearchParams({
        path: '/calendar/action/compose',
        rru: 'addevent',
        subject: ev.titulo,
        startdt: new Date(ev.inicio_em).toISOString(),
        enddt: new Date(ev.fim_em).toISOString(),
        body: [ev.numero_processo ? `Processo: ${ev.numero_processo}` : '', ev.descricao]
            .filter(Boolean)
            .join('\n'),
        location: ev.local_ou_link || '',
    });
    return `https://outlook.live.com/calendar/0/deeplink/compose?${params.toString()}`;
}

export default function Agenda({
    eventos,
    colaboradores,
    multiColaboradores,
    conexoes,
    oauthDisponivel,
}: Props) {
    const [modalOpen, setModalOpen] = useState(false);
    const [editId, setEditId] = useState<number | null>(null);
    const [search, setSearch] = useState('');
    const [tipoFilter, setTipoFilter] = useState('');
    const [statusFilter, setStatusFilter] = useState('');
    const [colabFilter, setColabFilter] = useState('');

    const form = useForm({
        titulo: '',
        tipo: 'audiencia',
        numero_processo: '',
        tribunal: '',
        local_ou_link: '',
        descricao: '',
        inicio_em: '',
        fim_em: '',
        responsavel_user_id: '' as string | number,
    });

    const colabMap = useMemo(() => {
        const m = new Map<number, ColaboradorOption>();
        colaboradores.forEach((c) => m.set(c.id, c));
        return m;
    }, [colaboradores]);

    const filtered = useMemo(
        () =>
            eventos.filter((ev) => {
                if (tipoFilter && ev.tipo !== tipoFilter) return false;
                if (statusFilter && ev.status !== statusFilter) return false;
                if (colabFilter) {
                    const target = String(ev.responsavel_user_id ?? '');
                    if (target !== colabFilter) return false;
                }
                const respName = ev.responsavel_user_id ? colabMap.get(ev.responsavel_user_id)?.name : '';
                return matchesSearch(search, [
                    ev.titulo,
                    ev.numero_processo,
                    ev.tribunal,
                    ev.local_ou_link,
                    ev.descricao,
                    ev.tipo,
                    respName,
                ]);
            }),
        [eventos, tipoFilter, statusFilter, colabFilter, search, colabMap],
    );

    function openNew() {
        setEditId(null);
        form.setData({
            titulo: '',
            tipo: 'audiencia',
            numero_processo: '',
            tribunal: '',
            local_ou_link: '',
            descricao: '',
            inicio_em: '',
            fim_em: '',
            responsavel_user_id: '',
        });
        setModalOpen(true);
    }

    function openEdit(ev: AgendaEvento) {
        setEditId(ev.id);
        form.setData({
            titulo: ev.titulo,
            tipo: ev.tipo || 'audiencia',
            numero_processo: ev.numero_processo || '',
            tribunal: ev.tribunal || '',
            local_ou_link: ev.local_ou_link || '',
            descricao: ev.descricao || '',
            inicio_em: toLocalInput(ev.inicio_em),
            fim_em: toLocalInput(ev.fim_em),
            responsavel_user_id: ev.responsavel_user_id ?? '',
        });
        setModalOpen(true);
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        const payload = {
            ...form.data,
            responsavel_user_id: form.data.responsavel_user_id
                ? Number(form.data.responsavel_user_id)
                : null,
        };
        if (editId) {
            router.put(`/portal/agenda/${editId}`, payload, {
                onSuccess: () => setModalOpen(false),
            });
        } else {
            router.post('/portal/agenda', payload, {
                onSuccess: () => setModalOpen(false),
            });
        }
    }

    function handleToggleConcluido(ev: AgendaEvento) {
        router.put(`/portal/agenda/${ev.id}`, {
            ...ev,
            inicio_em: toLocalInput(ev.inicio_em),
            fim_em: toLocalInput(ev.fim_em),
            status: ev.status === 'concluido' ? 'agendado' : 'concluido',
        });
    }

    function handleDelete(ev: AgendaEvento) {
        if (!window.confirm(`Remover "${ev.titulo}" da agenda?`)) return;
        router.delete(`/portal/agenda/${ev.id}`);
    }

    return (
        <>
            <Head title="Agenda Jurídica — Portal do Cliente" />

            <PortalLayout
                title="Agenda Jurídica"
                subtitle={
                    multiColaboradores
                        ? 'Modo multi-agendas ativo: gerencie compromissos por colaborador ou na agenda geral do escritório.'
                        : 'Agenda unificada da conta para audiências, prazos, reuniões e diligências.'
                }
            >
                {/* Painel de Integrações Google Agenda & Outlook */}
                <div className="mb-6 grid grid-cols-1 gap-4 lg:grid-cols-12">
                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs lg:col-span-5">
                        <div className="flex items-center justify-between gap-3">
                            <div>
                                <p className="text-xs font-semibold text-slate-900">Google Agenda</p>
                                <p className="text-[11px] text-slate-500">
                                    {conexoes.google.conectado
                                        ? `Conectado: ${conexoes.google.email || 'Conta Google'}`
                                        : oauthDisponivel.google
                                          ? 'Sincronize automaticamente novos eventos.'
                                          : 'Use o link direto "Google" ou arquivo .ICS em cada evento.'}
                                </p>
                            </div>
                            {conexoes.google.conectado ? (
                                <button
                                    type="button"
                                    onClick={() => router.delete('/portal/agenda/oauth/google')}
                                    className="shrink-0 rounded-lg border border-rose-200 px-3 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-50"
                                >
                                    Desconectar
                                </button>
                            ) : oauthDisponivel.google ? (
                                <a
                                    href="/portal/agenda/oauth/google/connect"
                                    className="shrink-0 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
                                >
                                    Conectar Google
                                </a>
                            ) : (
                                <span className="shrink-0 rounded-full bg-slate-100 px-2.5 py-1 text-[10px] font-medium text-slate-600">
                                    Link direto ativo
                                </span>
                            )}
                        </div>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs lg:col-span-5">
                        <div className="flex items-center justify-between gap-3">
                            <div>
                                <p className="text-xs font-semibold text-slate-900">Outlook / Microsoft 365</p>
                                <p className="text-[11px] text-slate-500">
                                    {conexoes.outlook.conectado
                                        ? `Conectado: ${conexoes.outlook.email || 'Conta Microsoft'}`
                                        : oauthDisponivel.outlook
                                          ? 'Sincronize automaticamente com seu calendário Outlook.'
                                          : 'Use o link direto "Outlook" ou arquivo .ICS em cada evento.'}
                                </p>
                            </div>
                            {conexoes.outlook.conectado ? (
                                <button
                                    type="button"
                                    onClick={() => router.delete('/portal/agenda/oauth/outlook')}
                                    className="shrink-0 rounded-lg border border-rose-200 px-3 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-50"
                                >
                                    Desconectar
                                </button>
                            ) : oauthDisponivel.outlook ? (
                                <a
                                    href="/portal/agenda/oauth/outlook/connect"
                                    className="shrink-0 rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-500"
                                >
                                    Conectar Outlook
                                </a>
                            ) : (
                                <span className="shrink-0 rounded-full bg-slate-100 px-2.5 py-1 text-[10px] font-medium text-slate-600">
                                    Link direto ativo
                                </span>
                            )}
                        </div>
                    </div>

                    <div className="flex items-center justify-end lg:col-span-2">
                        <button
                            type="button"
                            onClick={openNew}
                            className="w-full rounded-xl bg-slate-900 px-4 py-3 text-xs font-semibold text-white shadow-xs hover:bg-slate-800"
                        >
                            + Novo Compromisso
                        </button>
                    </div>
                </div>

                {/* Tabela de Compromissos */}
                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar título, processo CNJ, local ou descrição..."
                        filters={[
                            {
                                key: 'tipo',
                                label: 'Tipo',
                                value: tipoFilter,
                                onChange: setTipoFilter,
                                options: [
                                    { value: 'audiencia', label: 'Audiência' },
                                    { value: 'prazo', label: 'Prazo' },
                                    { value: 'reuniao', label: 'Reunião' },
                                    { value: 'diligencia', label: 'Diligência' },
                                    { value: 'outro', label: 'Outro' },
                                ],
                            },
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: 'agendado', label: 'Agendado' },
                                    { value: 'concluido', label: 'Concluído' },
                                    { value: 'cancelado', label: 'Cancelado' },
                                ],
                            },
                            ...(multiColaboradores && colaboradores.length > 0
                                ? [
                                      {
                                          key: 'colaborador',
                                          label: 'Agenda',
                                          value: colabFilter,
                                          onChange: setColabFilter,
                                          options: colaboradores.map((c) => ({
                                              value: String(c.id),
                                              label: c.name,
                                          })),
                                      },
                                  ]
                                : []),
                        ]}
                        totalCount={eventos.length}
                        filteredCount={filtered.length}
                    />

                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Data / Hora</th>
                                    <th className="px-4 py-3 font-semibold">Compromisso</th>
                                    <th className="px-4 py-3 font-semibold">Tipo / Status</th>
                                    {multiColaboradores && (
                                        <th className="px-4 py-3 font-semibold">Responsável</th>
                                    )}
                                    <th className="px-4 py-3 font-semibold">Calendário Externo</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td
                                            colSpan={multiColaboradores ? 6 : 5}
                                            className="px-4 py-8 text-center text-slate-500"
                                        >
                                            Nenhum compromisso encontrado na agenda.
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((ev) => {
                                        const tipoMeta = TIPO_LABEL[ev.tipo] ?? TIPO_LABEL.outro;
                                        const stMeta = STATUS_LABEL[ev.status] ?? STATUS_LABEL.agendado;
                                        const resp = ev.responsavel_user_id
                                            ? colabMap.get(ev.responsavel_user_id)
                                            : null;
                                        return (
                                            <tr key={ev.id}>
                                                <td className="px-4 py-3 whitespace-nowrap text-slate-700">
                                                    <p className="font-semibold text-slate-900">
                                                        {new Date(ev.inicio_em).toLocaleDateString('pt-BR')}
                                                    </p>
                                                    <p className="text-[11px] text-slate-500">
                                                        {new Date(ev.inicio_em).toLocaleTimeString('pt-BR', {
                                                            hour: '2-digit',
                                                            minute: '2-digit',
                                                        })}{' '}
                                                        –{' '}
                                                        {new Date(ev.fim_em).toLocaleTimeString('pt-BR', {
                                                            hour: '2-digit',
                                                            minute: '2-digit',
                                                        })}
                                                    </p>
                                                </td>
                                                <td className="px-4 py-3">
                                                    <p className="font-semibold text-slate-900">{ev.titulo}</p>
                                                    {ev.numero_processo && (
                                                        <p className="font-mono text-[11px] text-indigo-700">
                                                            {ev.numero_processo}{' '}
                                                            {ev.tribunal ? `· ${ev.tribunal}` : ''}
                                                        </p>
                                                    )}
                                                    {ev.local_ou_link && (
                                                        <p className="text-[11px] text-slate-500">
                                                            {ev.local_ou_link}
                                                        </p>
                                                    )}
                                                </td>
                                                <td className="px-4 py-3">
                                                    <div className="flex flex-col items-start gap-1">
                                                        <span
                                                            className={`inline-flex rounded-full px-2 py-0.5 text-[10px] font-semibold ${tipoMeta.badge}`}
                                                        >
                                                            {tipoMeta.label}
                                                        </span>
                                                        <span
                                                            className={`inline-flex rounded-full px-2 py-0.5 text-[10px] font-medium ${stMeta.badge}`}
                                                        >
                                                            {stMeta.label}
                                                        </span>
                                                    </div>
                                                </td>
                                                {multiColaboradores && (
                                                    <td className="px-4 py-3 text-slate-700">
                                                        {resp ? resp.name : 'Agenda Geral'}
                                                    </td>
                                                )}
                                                <td className="px-4 py-3">
                                                    <div className="flex flex-wrap gap-1">
                                                        <a
                                                            href={googleCalendarLink(ev)}
                                                            target="_blank"
                                                            rel="noreferrer"
                                                            className="rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Google
                                                        </a>
                                                        <a
                                                            href={outlookCalendarLink(ev)}
                                                            target="_blank"
                                                            rel="noreferrer"
                                                            className="rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Outlook
                                                        </a>
                                                        <a
                                                            href={`/portal/agenda/${ev.id}/ics`}
                                                            className="rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            .ICS
                                                        </a>
                                                    </div>
                                                </td>
                                                <td className="px-4 py-3 text-right">
                                                    <div className="flex flex-wrap justify-end gap-1">
                                                        <button
                                                            type="button"
                                                            onClick={() => handleToggleConcluido(ev)}
                                                            className="rounded-lg border border-emerald-200 px-2 py-1 text-[11px] font-medium text-emerald-700 hover:bg-emerald-50"
                                                        >
                                                            {ev.status === 'concluido' ? 'Reabrir' : 'Concluir'}
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => openEdit(ev)}
                                                            className="rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                        >
                                                            Editar
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => handleDelete(ev)}
                                                            className="rounded-lg border border-rose-200 px-2 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                                        >
                                                            Excluir
                                                        </button>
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

                {/* Modal Criar / Editar Compromisso */}
                {modalOpen && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                        <form
                            onSubmit={handleSubmit}
                            className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl bg-white p-6 shadow-xl"
                        >
                            <h2 className="text-base font-semibold text-slate-900">
                                {editId ? 'Editar Compromisso' : 'Novo Compromisso na Agenda'}
                            </h2>
                            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">Título *</label>
                                    <input
                                        type="text"
                                        required
                                        value={form.data.titulo}
                                        onChange={(e) => form.setData('titulo', e.target.value)}
                                        placeholder="Ex: Audiência de Conciliação"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Tipo</label>
                                    <select
                                        value={form.data.tipo}
                                        onChange={(e) => form.setData('tipo', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    >
                                        <option value="audiencia">Audiência</option>
                                        <option value="prazo">Prazo</option>
                                        <option value="reuniao">Reunião</option>
                                        <option value="diligencia">Diligência</option>
                                        <option value="outro">Outro</option>
                                    </select>
                                </div>
                                {multiColaboradores && colaboradores.length > 0 && (
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Agenda do Colaborador
                                        </label>
                                        <select
                                            value={form.data.responsavel_user_id}
                                            onChange={(e) => form.setData('responsavel_user_id', e.target.value)}
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                        >
                                            <option value="">Agenda Geral do Escritório</option>
                                            {colaboradores.map((c) => (
                                                <option key={c.id} value={c.id}>
                                                    {c.name}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                )}
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Início *</label>
                                    <input
                                        type="datetime-local"
                                        required
                                        value={form.data.inicio_em}
                                        onChange={(e) => form.setData('inicio_em', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Término</label>
                                    <input
                                        type="datetime-local"
                                        value={form.data.fim_em}
                                        onChange={(e) => form.setData('fim_em', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Processo CNJ
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.numero_processo}
                                        onChange={(e) => form.setData('numero_processo', e.target.value)}
                                        placeholder="0000000-00.0000.0.00.0000"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Tribunal</label>
                                    <input
                                        type="text"
                                        value={form.data.tribunal}
                                        onChange={(e) => form.setData('tribunal', e.target.value)}
                                        placeholder="Ex: TJSP"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">
                                        Local ou Link da Videoconferência
                                    </label>
                                    <input
                                        type="text"
                                        value={form.data.local_ou_link}
                                        onChange={(e) => form.setData('local_ou_link', e.target.value)}
                                        placeholder="Fórum / Sala Teams / Google Meet"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-medium text-slate-700">Descrição</label>
                                    <textarea
                                        rows={3}
                                        value={form.data.descricao}
                                        onChange={(e) => form.setData('descricao', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                            </div>
                            <div className="mt-5 flex justify-end gap-2">
                                <button
                                    type="button"
                                    onClick={() => setModalOpen(false)}
                                    className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    Cancelar
                                </button>
                                <button
                                    type="submit"
                                    className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                                >
                                    Salvar na Agenda
                                </button>
                            </div>
                        </form>
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
