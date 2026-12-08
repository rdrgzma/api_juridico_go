import { Head, Link, router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';
import TabbedModal from '../../components/TabbedModal';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import AdminLayout from '../../layouts/AdminLayout';
import { formatBRL } from '../../lib/csrf';

type PerfilCliente = 'api' | 'web' | 'ambos';
type PeriodicidadeRel = 'diario' | 'semanal' | 'quinzenal' | 'mensal' | 'sob_demanda';
type AbaModalCliente = 'dados' | 'plano' | 'limites' | 'recursos';

interface PlanoOption {
    id: number;
    slug: string;
    nome: string;
    perfil_padrao: PerfilCliente;
    valor_mensal_centavos: number;
    limite_mensal: number;
    limite_por_minuto: number;
    inclui_relatorios: boolean;
    limite_relatorios_mes: number;
    periodicidade_relatorio_padrao: PeriodicidadeRel;
    inclui_equipe_whitelabel: boolean;
    inclui_agenda: boolean;
    agenda_multiplos_colaboradores: boolean;
    inclui_cadastros_juridicos: boolean;
    inclui_ged: boolean;
    inclui_faturamento_cliente: boolean;
    inclui_calculadora: boolean;
    inclui_mni: boolean;
    inclui_alertas: boolean;
    inclui_acompanhamento: boolean;
    ativo: boolean;
}

interface ClienteRow {
    id: number;
    nome: string;
    email: string;
    empresa: string;
    plano: string;
    perfil: PerfilCliente;
    valor_mensal_centavos: number;
    limite_mensal: number;
    limite_por_minuto: number;
    relatorios_habilitados: boolean;
    limite_relatorios_mes: number;
    relatorio_periodicidade: PeriodicidadeRel;
    relatorio_horario: string;
    equipe_whitelabel_habilitado: boolean;
    agenda_habilitada: boolean;
    agenda_multiplos_colaboradores: boolean;
    cadastros_juridicos_habilitado: boolean;
    ged_habilitado: boolean;
    faturamento_cliente_habilitado: boolean;
    calculadora_habilitada: boolean;
    mni_habilitado: boolean;
    alertas_habilitados: boolean;
    acompanhamento_habilitado: boolean;
    ativo: boolean;
    observacoes: string | null;
    chaves_ativas: number;
    usado_mes: number;
    relatorios_usados_mes: number;
}

interface Props {
    clientes: ClienteRow[];
    planos: PlanoOption[];
    busca: string;
    perfilFiltro?: string;
}

const PERFIL_META: Record<PerfilCliente, { label: string; badge: string; hint: string }> = {
    api: {
        label: 'API',
        badge: 'bg-slate-100 text-slate-700 border border-slate-200',
        hint: 'Acesso via chaves X-API-Key e documentação técnica',
    },
    web: {
        label: 'Cliente Web',
        badge: 'bg-indigo-100 text-indigo-800 border border-indigo-200',
        hint: 'Todos os recursos da API integrados no painel visual (sem API externa)',
    },
    ambos: {
        label: 'Web + API',
        badge: 'bg-emerald-100 text-emerald-800 border border-emerald-200',
        hint: 'Acesso completo ao painel Web interativo e às chaves da API REST',
    },
};

export default function Clientes({ clientes, planos, busca, perfilFiltro = '' }: Props) {
    const [termo, setTermo] = useState(busca);
    const [editandoId, setEditandoId] = useState<number | null>(null);
    const [modalAberto, setModalAberto] = useState(false);
    const [abaModal, setAbaModal] = useState<AbaModalCliente>('dados');
    const [erroValidacao, setErroValidacao] = useState<string | null>(null);

    const [transferCliente, setTransferCliente] = useState<ClienteRow | null>(null);
    const [transferSlug, setTransferSlug] = useState('');
    const [sincLimites, setSincLimites] = useState(true);
    const [sincPerfil, setSincPerfil] = useState(true);
    const [transferindo, setTransferindo] = useState(false);
    const [tableSearch, setTableSearch] = useState('');
    const [planoFilter, setPlanoFilter] = useState('');
    const [statusFilter, setStatusFilter] = useState('');

    const filteredClientes = useMemo(
        () =>
            clientes.filter((c) => {
                if (planoFilter && c.plano !== planoFilter) return false;
                if (statusFilter === 'ativo' && !c.ativo) return false;
                if (statusFilter === 'inativo' && c.ativo) return false;
                return matchesSearch(tableSearch, [c.nome, c.email, c.empresa, c.plano, c.perfil]);
            }),
        [clientes, tableSearch, planoFilter, statusFilter],
    );

    const planoDefault = planos[0] ?? {
        slug: 'basico',
        nome: 'Básico',
        perfil_padrao: 'api' as PerfilCliente,
        valor_mensal_centavos: 19900,
        limite_mensal: 1000,
        limite_por_minuto: 60,
        inclui_relatorios: false,
        limite_relatorios_mes: 0,
        periodicidade_relatorio_padrao: 'diario' as PeriodicidadeRel,
        inclui_equipe_whitelabel: false,
        inclui_agenda: false,
        agenda_multiplos_colaboradores: false,
        inclui_cadastros_juridicos: false,
        inclui_ged: false,
        inclui_faturamento_cliente: false,
        inclui_calculadora: false,
        inclui_mni: false,
        inclui_alertas: false,
        inclui_acompanhamento: false,
    };

    const form = useForm({
        nome: '',
        email: '',
        empresa: '',
        plano: planoDefault.slug,
        perfil: planoDefault.perfil_padrao as PerfilCliente,
        valor_mensal_centavos: planoDefault.valor_mensal_centavos,
        limite_mensal: planoDefault.limite_mensal,
        limite_por_minuto: planoDefault.limite_por_minuto,
        relatorios_habilitados: Boolean(planoDefault.inclui_relatorios),
        limite_relatorios_mes: planoDefault.limite_relatorios_mes ?? 0,
        relatorio_periodicidade: (planoDefault.periodicidade_relatorio_padrao || 'diario') as PeriodicidadeRel,
        relatorio_horario: '08:00',
        equipe_whitelabel_habilitado: Boolean(planoDefault.inclui_equipe_whitelabel),
        agenda_habilitada: Boolean(planoDefault.inclui_agenda),
        agenda_multiplos_colaboradores: Boolean(planoDefault.agenda_multiplos_colaboradores),
        cadastros_juridicos_habilitado: Boolean(planoDefault.inclui_cadastros_juridicos),
        ged_habilitado: Boolean(planoDefault.inclui_ged),
        faturamento_cliente_habilitado: Boolean(planoDefault.inclui_faturamento_cliente),
        calculadora_habilitada: Boolean(planoDefault.inclui_calculadora),
        mni_habilitado: Boolean(planoDefault.inclui_mni),
        alertas_habilitados: Boolean(planoDefault.inclui_alertas),
        acompanhamento_habilitado: Boolean(planoDefault.inclui_acompanhamento),
        ativo: true,
        observacoes: '',
        senha_portal: '',
    });

    function abrirNovo() {
        setEditandoId(null);
        setErroValidacao(null);
        setAbaModal('dados');
        form.setData({
            nome: '',
            email: '',
            empresa: '',
            plano: planoDefault.slug,
            perfil: planoDefault.perfil_padrao,
            valor_mensal_centavos: planoDefault.valor_mensal_centavos,
            limite_mensal: planoDefault.limite_mensal,
            limite_por_minuto: planoDefault.limite_por_minuto,
            relatorios_habilitados: Boolean(planoDefault.inclui_relatorios),
            limite_relatorios_mes: planoDefault.limite_relatorios_mes ?? 0,
            relatorio_periodicidade: (planoDefault.periodicidade_relatorio_padrao || 'diario') as PeriodicidadeRel,
            relatorio_horario: '08:00',
            equipe_whitelabel_habilitado: Boolean(planoDefault.inclui_equipe_whitelabel),
            agenda_habilitada: Boolean(planoDefault.inclui_agenda),
            agenda_multiplos_colaboradores: Boolean(planoDefault.agenda_multiplos_colaboradores),
            cadastros_juridicos_habilitado: Boolean(planoDefault.inclui_cadastros_juridicos),
            ged_habilitado: Boolean(planoDefault.inclui_ged),
            faturamento_cliente_habilitado: Boolean(planoDefault.inclui_faturamento_cliente),
            calculadora_habilitada: Boolean(planoDefault.inclui_calculadora),
            mni_habilitado: Boolean(planoDefault.inclui_mni),
            alertas_habilitados: Boolean(planoDefault.inclui_alertas),
            acompanhamento_habilitado: Boolean(planoDefault.inclui_acompanhamento),
            ativo: true,
            observacoes: '',
            senha_portal: '',
        });
        setModalAberto(true);
    }

    function abrirEditar(c: ClienteRow) {
        setEditandoId(c.id);
        setErroValidacao(null);
        setAbaModal('dados');
        form.setData({
            nome: c.nome,
            email: c.email,
            empresa: c.empresa,
            plano: c.plano,
            perfil: (c.perfil || 'api') as PerfilCliente,
            valor_mensal_centavos: c.valor_mensal_centavos,
            limite_mensal: c.limite_mensal,
            limite_por_minuto: c.limite_por_minuto,
            relatorios_habilitados: Boolean(c.relatorios_habilitados),
            limite_relatorios_mes: c.limite_relatorios_mes ?? 0,
            relatorio_periodicidade: (c.relatorio_periodicidade || 'diario') as PeriodicidadeRel,
            relatorio_horario: c.relatorio_horario || '08:00',
            equipe_whitelabel_habilitado: Boolean(c.equipe_whitelabel_habilitado),
            agenda_habilitada: Boolean(c.agenda_habilitada),
            agenda_multiplos_colaboradores: Boolean(c.agenda_multiplos_colaboradores),
            cadastros_juridicos_habilitado: Boolean(c.cadastros_juridicos_habilitado),
            ged_habilitado: Boolean(c.ged_habilitado),
            faturamento_cliente_habilitado: Boolean(c.faturamento_cliente_habilitado),
            calculadora_habilitada: Boolean(c.calculadora_habilitada),
            mni_habilitado: Boolean(c.mni_habilitado),
            alertas_habilitados: Boolean(c.alertas_habilitados),
            acompanhamento_habilitado: Boolean(c.acompanhamento_habilitado),
            ativo: c.ativo,
            observacoes: c.observacoes ?? '',
            senha_portal: '',
        });
        setModalAberto(true);
    }

    function aplicarPadroesDoPlano(slug: string) {
        const encontrado = planos.find((p) => p.slug === slug);
        if (!encontrado) {
            form.setData('plano', slug);
            return;
        }
        form.setData((prev) => ({
            ...prev,
            plano: encontrado.slug,
            perfil: encontrado.perfil_padrao || prev.perfil,
            valor_mensal_centavos: encontrado.valor_mensal_centavos,
            limite_mensal: encontrado.limite_mensal,
            limite_por_minuto: encontrado.limite_por_minuto,
            relatorios_habilitados: Boolean(encontrado.inclui_relatorios),
            limite_relatorios_mes: encontrado.limite_relatorios_mes ?? 0,
            relatorio_periodicidade: (encontrado.periodicidade_relatorio_padrao || 'diario') as PeriodicidadeRel,
            equipe_whitelabel_habilitado: Boolean(encontrado.inclui_equipe_whitelabel),
            agenda_habilitada: Boolean(encontrado.inclui_agenda),
            agenda_multiplos_colaboradores: Boolean(encontrado.agenda_multiplos_colaboradores),
            cadastros_juridicos_habilitado: Boolean(encontrado.inclui_cadastros_juridicos),
            ged_habilitado: Boolean(encontrado.inclui_ged),
            faturamento_cliente_habilitado: Boolean(encontrado.inclui_faturamento_cliente),
            calculadora_habilitada: Boolean(encontrado.inclui_calculadora),
            mni_habilitado: Boolean(encontrado.inclui_mni),
            alertas_habilitados: Boolean(encontrado.inclui_alertas),
            acompanhamento_habilitado: Boolean(encontrado.inclui_acompanhamento),
        }));
    }

    function handleSelectPlano(slug: string) {
        if (!editandoId || slug !== form.data.plano) {
            aplicarPadroesDoPlano(slug);
            return;
        }
        form.setData('plano', slug);
    }

    function handleSalvar(e: FormEvent) {
        e.preventDefault();
        if (!form.data.nome.trim() || !form.data.email.trim()) {
            setAbaModal('dados');
            setErroValidacao('Informe o Nome e o E-mail do cliente antes de salvar.');
            return;
        }
        setErroValidacao(null);
        if (editandoId) {
            form.put(`/admin/clientes/${editandoId}`, {
                onSuccess: () => setModalAberto(false),
            });
        } else {
            form.post('/admin/clientes', {
                onSuccess: () => setModalAberto(false),
            });
        }
    }

    function abrirTransferir(c: ClienteRow) {
        setTransferCliente(c);
        const outro = planos.find((p) => p.slug !== c.plano) ?? planos[0];
        setTransferSlug(outro?.slug ?? c.plano);
        setSincLimites(true);
        setSincPerfil(true);
    }

    function handleTransferir(e: FormEvent) {
        e.preventDefault();
        if (!transferCliente || !transferSlug) return;
        setTransferindo(true);
        router.post(
            `/admin/clientes/${transferCliente.id}/transferir-plano`,
            {
                plano_slug: transferSlug,
                sincronizar_limites: sincLimites,
                sincronizar_perfil: sincPerfil,
            },
            {
                onFinish: () => setTransferindo(false),
                onSuccess: () => setTransferCliente(null),
            },
        );
    }

    function handleExcluir(c: ClienteRow) {
        if (!window.confirm(`Remover cliente "${c.nome}" e todas as suas chaves?`)) {
            return;
        }
        router.delete(`/admin/clientes/${c.id}`);
    }

    function handleBuscar(e: FormEvent) {
        e.preventDefault();
        router.get('/admin/clientes', { q: termo, perfil: perfilFiltro || undefined }, { preserveState: true });
    }

    function handleFiltrarPerfil(perfil: string) {
        router.get('/admin/clientes', { q: termo || undefined, perfil: perfil || undefined }, { preserveState: true });
    }

    function nomePlano(slug: string) {
        return planos.find((p) => p.slug === slug)?.nome ?? slug.toUpperCase();
    }

    return (
        <>
            <Head title="Clientes — Painel Admin" />

            <AdminLayout
                title="Clientes, Perfis, Planos e Cotas"
                subtitle="Gerencie assinantes, transfira planos, defina o perfil (Web, API ou Ambos) e limites de consumo."
            >
                <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                    <div className="flex flex-wrap items-center gap-2">
                        <form onSubmit={handleBuscar} className="flex gap-2">
                            <input
                                type="text"
                                value={termo}
                                onChange={(e) => setTermo(e.target.value)}
                                placeholder="Buscar por nome, e-mail ou empresa..."
                                className="w-64 rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs"
                            />
                            <button
                                type="submit"
                                className="rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                            >
                                Filtrar
                            </button>
                        </form>

                        <div className="flex items-center gap-1 rounded-xl border border-slate-200 bg-white p-1">
                            {[
                                { value: '', label: 'Todos' },
                                { value: 'web', label: 'Web' },
                                { value: 'api', label: 'API' },
                                { value: 'ambos', label: 'Web + API' },
                            ].map((opt) => (
                                <button
                                    key={opt.value}
                                    type="button"
                                    onClick={() => handleFiltrarPerfil(opt.value)}
                                    className={`rounded-lg px-2.5 py-1 text-[11px] font-medium transition ${
                                        perfilFiltro === opt.value
                                            ? 'bg-slate-900 text-white'
                                            : 'text-slate-600 hover:bg-slate-100'
                                    }`}
                                >
                                    {opt.label}
                                </button>
                            ))}
                        </div>
                    </div>

                    <div className="flex items-center gap-2">
                        <Link
                            href="/admin/planos"
                            className="rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Gerenciar Planos
                        </Link>
                        <button
                            type="button"
                            onClick={abrirNovo}
                            className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                        >
                            + Novo Cliente
                        </button>
                    </div>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={tableSearch}
                        onSearchChange={setTableSearch}
                        placeholder="Pesquisa rápida por nome, e-mail ou empresa..."
                        filters={[
                            {
                                key: 'plano',
                                label: 'Plano',
                                value: planoFilter,
                                onChange: setPlanoFilter,
                                options: planos.map((p) => ({ value: p.slug, label: p.nome })),
                            },
                            {
                                key: 'status',
                                label: 'Status',
                                value: statusFilter,
                                onChange: setStatusFilter,
                                options: [
                                    { value: 'ativo', label: 'Ativo' },
                                    { value: 'inativo', label: 'Inativo' },
                                ],
                            },
                        ]}
                        totalCount={clientes.length}
                        filteredCount={filteredClientes.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Cliente / Empresa</th>
                                    <th className="px-4 py-3 font-semibold">Perfil</th>
                                    <th className="px-4 py-3 font-semibold">Plano / MRR</th>
                                    <th className="px-4 py-3 font-semibold">Cota Mensal</th>
                                    <th className="px-4 py-3 font-semibold">Chaves</th>
                                    <th className="px-4 py-3 font-semibold">Status</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filteredClientes.length === 0 ? (
                                    <tr>
                                        <td colSpan={7} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum cliente encontrado para este filtro.
                                        </td>
                                    </tr>
                                ) : (
                                    filteredClientes.map((c) => {
                                    const perfil = (c.perfil || 'api') as PerfilCliente;
                                    const meta = PERFIL_META[perfil] ?? PERFIL_META.api;
                                    return (
                                        <tr key={c.id}>
                                            <td className="px-4 py-3">
                                                <p className="font-semibold text-slate-900">{c.nome}</p>
                                                <p className="text-[11px] text-slate-500">
                                                    {c.email} {c.empresa ? `· ${c.empresa}` : ''}
                                                </p>
                                            </td>
                                            <td className="px-4 py-3">
                                                <span
                                                    title={meta.hint}
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${meta.badge}`}
                                                >
                                                    {meta.label}
                                                </span>
                                            </td>
                                            <td className="px-4 py-3">
                                                <span className="font-semibold text-slate-900">
                                                    {nomePlano(c.plano)}
                                                </span>
                                                <p className="text-[11px] text-emerald-700">
                                                    {formatBRL(c.valor_mensal_centavos / 100)}/mês
                                                </p>
                                            </td>
                                            <td className="px-4 py-3 text-slate-700">
                                                {c.usado_mes.toLocaleString('pt-BR')} /{' '}
                                                {c.limite_mensal.toLocaleString('pt-BR')}
                                                <p className="text-[10px] text-slate-400">
                                                    {c.limite_por_minuto} req/min
                                                </p>
                                                {c.relatorios_habilitados && (
                                                    <p className="text-[10px] font-medium text-indigo-700">
                                                        Relatórios: {c.relatorios_usados_mes}/{c.limite_relatorios_mes} ({c.relatorio_periodicidade})
                                                    </p>
                                                )}
                                            </td>
                                            <td className="px-4 py-3 text-slate-700">
                                                {perfil === 'web' ? (
                                                    <span className="text-slate-400">—</span>
                                                ) : (
                                                    c.chaves_ativas
                                                )}
                                            </td>
                                            <td className="px-4 py-3">
                                                <span
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                                                        c.ativo
                                                            ? 'bg-emerald-100 text-emerald-800'
                                                            : 'bg-rose-100 text-rose-700'
                                                    }`}
                                                >
                                                    {c.ativo ? 'Ativo' : 'Suspenso'}
                                                </span>
                                            </td>
                                            <td className="px-4 py-3 text-right">
                                                <div className="flex justify-end gap-1.5">
                                                    <button
                                                        type="button"
                                                        onClick={() => abrirTransferir(c)}
                                                        className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-medium text-indigo-700 hover:bg-indigo-100"
                                                    >
                                                        Transferir Plano
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => abrirEditar(c)}
                                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Editar
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => handleExcluir(c)}
                                                        className="rounded-lg border border-rose-200 px-2.5 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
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

                {/* Modal Novo / Editar Cliente com Abas */}
                {(() => {
                    const recursosClienteCount = [
                        form.data.relatorios_habilitados,
                        form.data.equipe_whitelabel_habilitado,
                        form.data.agenda_habilitada,
                        form.data.cadastros_juridicos_habilitado,
                        form.data.ged_habilitado,
                        form.data.faturamento_cliente_habilitado,
                        form.data.calculadora_habilitada,
                        form.data.mni_habilitado,
                        form.data.alertas_habilitados,
                        form.data.acompanhamento_habilitado,
                    ].filter(Boolean).length;

                    return (
                        <TabbedModal
                            open={modalAberto}
                            onClose={() => setModalAberto(false)}
                            title={editandoId ? `Editar Cliente — ${form.data.nome || 'Conta'}` : 'Novo Cliente'}
                            subtitle="Gerencie dados cadastrais, assinatura, limites operacionais e módulos individuais."
                            tabs={[
                                { id: 'dados', label: 'Dados Gerais' },
                                { id: 'plano', label: 'Plano & Perfil' },
                                { id: 'limites', label: 'Limites' },
                                { id: 'recursos', label: 'Recursos', badge: `${recursosClienteCount}/10` },
                            ]}
                            activeTab={abaModal}
                            onTabChange={(id) => setAbaModal(id as AbaModalCliente)}
                            onSubmit={handleSalvar}
                            errorBanner={erroValidacao}
                            processing={form.processing}
                            submitLabel="Salvar Cliente"
                            submitProcessingLabel="Salvando..."
                        >
                            {abaModal === 'dados' && (
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs font-medium text-slate-700">Nome *</label>
                                        <input
                                            type="text"
                                            value={form.data.nome}
                                            onChange={(e) => {
                                                form.setData('nome', e.target.value);
                                                if (erroValidacao) setErroValidacao(null);
                                            }}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">E-mail *</label>
                                        <input
                                            type="email"
                                            value={form.data.email}
                                            onChange={(e) => {
                                                form.setData('email', e.target.value);
                                                if (erroValidacao) setErroValidacao(null);
                                            }}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">Empresa / Escritório</label>
                                        <input
                                            type="text"
                                            value={form.data.empresa}
                                            onChange={(e) => form.setData('empresa', e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs font-medium text-slate-700">
                                            Senha do Portal (opcional — mín. 6 caracteres)
                                        </label>
                                        <input
                                            type="password"
                                            value={form.data.senha_portal}
                                            onChange={(e) => form.setData('senha_portal', e.target.value)}
                                            placeholder={
                                                editandoId ? 'Deixe vazio para manter atual' : 'Criar acesso ao /portal'
                                            }
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs font-medium text-slate-700">Observações</label>
                                        <textarea
                                            rows={2}
                                            value={form.data.observacoes}
                                            onChange={(e) => form.setData('observacoes', e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                        />
                                    </div>
                                    <div className="rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-3 sm:col-span-2">
                                        <label className="flex items-center gap-2 text-xs font-medium text-slate-800">
                                            <input
                                                type="checkbox"
                                                checked={form.data.ativo}
                                                onChange={(e) => form.setData('ativo', e.target.checked)}
                                                className="rounded border-slate-300"
                                            />
                                            Cliente ativo (desmarque para suspender API e portal)
                                        </label>
                                    </div>
                                </div>
                            )}

                            {abaModal === 'plano' && (
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">Plano</label>
                                        <select
                                            value={form.data.plano}
                                            onChange={(e) => handleSelectPlano(e.target.value)}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            {planos.map((p) => (
                                                <option key={p.slug} value={p.slug}>
                                                    {p.nome} ({formatBRL(p.valor_mensal_centavos / 100)}/mês)
                                                </option>
                                            ))}
                                        </select>
                                        <button
                                            type="button"
                                            onClick={() => aplicarPadroesDoPlano(form.data.plano)}
                                            className="mt-1.5 text-[11px] font-semibold text-indigo-600 hover:underline"
                                        >
                                            ↺ Puxar perfil, limites e recursos deste plano
                                        </button>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Perfil de Acesso *
                                        </label>
                                        <select
                                            value={form.data.perfil}
                                            onChange={(e) => {
                                                const novoPerfil = e.target.value as PerfilCliente;
                                                if (novoPerfil === 'api' && form.data.perfil !== 'api') {
                                                    form.setData((prev) => ({
                                                        ...prev,
                                                        perfil: novoPerfil,
                                                        relatorios_habilitados: false,
                                                        equipe_whitelabel_habilitado: false,
                                                        agenda_habilitada: false,
                                                        agenda_multiplos_colaboradores: false,
                                                        cadastros_juridicos_habilitado: false,
                                                        ged_habilitado: false,
                                                        calculadora_habilitada: false,
                                                    }));
                                                } else {
                                                    form.setData('perfil', novoPerfil);
                                                }
                                            }}
                                            className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                        >
                                            <option value="api">Somente API (chaves e endpoints REST)</option>
                                            <option value="web">Cliente Web (recursos no painel visual)</option>
                                            <option value="ambos">Ambos (Web + API)</option>
                                        </select>
                                        <p className="mt-1 text-[11px] text-slate-500">
                                            {PERFIL_META[form.data.perfil].hint}
                                        </p>
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Valor Mensal (centavos)
                                        </label>
                                        <input
                                            type="number"
                                            min="0"
                                            value={form.data.valor_mensal_centavos}
                                            onChange={(e) =>
                                                form.setData(
                                                    'valor_mensal_centavos',
                                                    Math.max(0, Number(e.target.value) || 0),
                                                )
                                            }
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Valor Mensal (Reais)
                                        </label>
                                        <input
                                            type="number"
                                            min="0"
                                            step="0.01"
                                            value={(form.data.valor_mensal_centavos / 100).toFixed(2)}
                                            onChange={(e) => {
                                                const v = Number(e.target.value);
                                                if (!Number.isNaN(v) && v >= 0) {
                                                    form.setData('valor_mensal_centavos', Math.round(v * 100));
                                                }
                                            }}
                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                        />
                                        <p className="mt-1 text-[11px] text-emerald-700">
                                            Cobrança atual: {formatBRL(form.data.valor_mensal_centavos / 100)}/mês
                                        </p>
                                    </div>
                                </div>
                            )}

                            {abaModal === 'limites' && (
                                <div className="space-y-4">
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Limite Mensal (consultas)
                                            </label>
                                            <input
                                                type="number"
                                                min="1"
                                                value={form.data.limite_mensal}
                                                onChange={(e) =>
                                                    form.setData('limite_mensal', Number(e.target.value))
                                                }
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-slate-700">
                                                Rate Limit (req/min)
                                            </label>
                                            <input
                                                type="number"
                                                min="1"
                                                value={form.data.limite_por_minuto}
                                                onChange={(e) =>
                                                    form.setData('limite_por_minuto', Number(e.target.value))
                                                }
                                                className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                            />
                                        </div>
                                    </div>

                                    <div className="rounded-xl border border-indigo-200 bg-indigo-50/40 p-4">
                                        <div className="flex items-center justify-between gap-2">
                                            <p className="text-xs font-semibold text-indigo-950">
                                                Franquia e Agendamento de Relatórios
                                            </p>
                                            {!form.data.relatorios_habilitados && (
                                                <button
                                                    type="button"
                                                    onClick={() => setAbaModal('recursos')}
                                                    className="rounded-lg border border-indigo-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-indigo-700"
                                                >
                                                    Ativar em Recursos
                                                </button>
                                            )}
                                        </div>
                                        <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
                                            <div>
                                                <label className="block text-[11px] font-medium text-slate-700">
                                                    Relatórios / Mês
                                                </label>
                                                <input
                                                    type="number"
                                                    min="0"
                                                    disabled={!form.data.relatorios_habilitados}
                                                    value={form.data.limite_relatorios_mes}
                                                    onChange={(e) =>
                                                        form.setData(
                                                            'limite_relatorios_mes',
                                                            Number(e.target.value),
                                                        )
                                                    }
                                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs disabled:bg-slate-100"
                                                />
                                            </div>
                                            <div>
                                                <label className="block text-[11px] font-medium text-slate-700">
                                                    Periodicidade
                                                </label>
                                                <select
                                                    disabled={!form.data.relatorios_habilitados}
                                                    value={form.data.relatorio_periodicidade}
                                                    onChange={(e) =>
                                                        form.setData(
                                                            'relatorio_periodicidade',
                                                            e.target.value as PeriodicidadeRel,
                                                        )
                                                    }
                                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs disabled:bg-slate-100"
                                                >
                                                    <option value="diario">Diário</option>
                                                    <option value="semanal">Semanal</option>
                                                    <option value="quinzenal">Quinzenal</option>
                                                    <option value="mensal">Mensal</option>
                                                    <option value="sob_demanda">Sob Demanda</option>
                                                </select>
                                            </div>
                                            <div>
                                                <label className="block text-[11px] font-medium text-slate-700">
                                                    Horário
                                                </label>
                                                <input
                                                    type="time"
                                                    disabled={!form.data.relatorios_habilitados}
                                                    value={form.data.relatorio_horario}
                                                    onChange={(e) =>
                                                        form.setData('relatorio_horario', e.target.value)
                                                    }
                                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs disabled:bg-slate-100"
                                                />
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            )}

                            {abaModal === 'recursos' && (
                                <div className="space-y-2.5">
                                    {form.data.perfil === 'api' && (
                                        <div className="rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-900">
                                            <strong>Perfil Somente API:</strong> por padrão apenas a parte de API fica visível. Marque abaixo somente os módulos extras que você deseja liberar manualmente para este cliente API.
                                        </div>
                                    )}
                                    <div className="rounded-xl border border-indigo-200 bg-indigo-50/40 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-indigo-950">
                                            <input
                                                type="checkbox"
                                                checked={form.data.relatorios_habilitados}
                                                onChange={(e) =>
                                                    form.setData('relatorios_habilitados', e.target.checked)
                                                }
                                                className="rounded border-indigo-300"
                                            />
                                            Habilitar Relatórios de Processos (PDF / JSON / Agendado)
                                        </label>
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.equipe_whitelabel_habilitado}
                                                onChange={(e) =>
                                                    form.setData('equipe_whitelabel_habilitado', e.target.checked)
                                                }
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Equipe (sub-contas) &amp; White-Label para este cliente
                                        </label>
                                    </div>

                                    <div className="space-y-2 rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.agenda_habilitada}
                                                onChange={(e) =>
                                                    form.setData('agenda_habilitada', e.target.checked)
                                                }
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Agenda Jurídica para este cliente
                                        </label>
                                        {form.data.agenda_habilitada && (
                                            <label className="ml-6 flex items-center gap-2 text-xs text-slate-700">
                                                <input
                                                    type="checkbox"
                                                    checked={form.data.agenda_multiplos_colaboradores}
                                                    onChange={(e) =>
                                                        form.setData(
                                                            'agenda_multiplos_colaboradores',
                                                            e.target.checked,
                                                        )
                                                    }
                                                    className="rounded border-slate-300"
                                                />
                                                Várias agendas por colaborador (desmarcado = apenas 1 agenda na conta)
                                            </label>
                                        )}
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.cadastros_juridicos_habilitado}
                                                onChange={(e) =>
                                                    form.setData(
                                                        'cadastros_juridicos_habilitado',
                                                        e.target.checked,
                                                    )
                                                }
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Cadastros Jurídicos (Clientes do Escritório, Processos por CPF/CNPJ e Comentários)
                                        </label>
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.ged_habilitado}
                                                onChange={(e) =>
                                                    form.setData('ged_habilitado', e.target.checked)
                                                }
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar GED (Gestão Eletrônica de Documentos para este cliente)
                                        </label>
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.faturamento_cliente_habilitado}
                                                onChange={(e) =>
                                                    form.setData(
                                                        'faturamento_cliente_habilitado',
                                                        e.target.checked,
                                                    )
                                                }
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Autoatendimento de Faturas (Cliente pode gerar e pagar sua fatura no portal)
                                        </label>
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.calculadora_habilitada}
                                                onChange={(e) =>
                                                    form.setData('calculadora_habilitada', e.target.checked)
                                                }
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Calculadora Judicial &amp; Histórico de Laudos no Painel
                                        </label>
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.mni_habilitado}
                                                onChange={(e) => form.setData('mni_habilitado', e.target.checked)}
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Cofre MNI 2.2.2 &amp; Certificado A1 (consulta em tempo real eproc/PJe)
                                        </label>
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.alertas_habilitados}
                                                onChange={(e) => form.setData('alertas_habilitados', e.target.checked)}
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Alertas Automáticos de Movimentações por E-mail
                                        </label>
                                    </div>

                                    <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                        <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                            <input
                                                type="checkbox"
                                                checked={form.data.acompanhamento_habilitado}
                                                onChange={(e) => form.setData('acompanhamento_habilitado', e.target.checked)}
                                                className="rounded border-slate-300"
                                            />
                                            Habilitar Acompanhamento Contínuo de Processos na Ficha
                                        </label>
                                    </div>
                                </div>
                            )}
                        </TabbedModal>
                    );
                })()}

                {/* Modal Transferir Plano Individual */}
                <TabbedModal
                    open={Boolean(transferCliente)}
                    onClose={() => setTransferCliente(null)}
                    title={transferCliente ? `Transferir Plano — ${transferCliente.nome}` : 'Transferir Plano'}
                    subtitle={
                        transferCliente ? `Plano atual: ${nomePlano(transferCliente.plano)}` : undefined
                    }
                    maxWidthClass="max-w-md"
                    onSubmit={handleTransferir}
                    processing={transferindo}
                    submitLabel="Confirmar Transferência"
                    submitProcessingLabel="Transferindo..."
                    submitTone="indigo"
                >
                    {transferCliente && (
                        <div className="space-y-3">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">Novo Plano *</label>
                                <select
                                    required
                                    value={transferSlug}
                                    onChange={(e) => setTransferSlug(e.target.value)}
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    {planos.map((p) => (
                                        <option key={p.slug} value={p.slug}>
                                            {p.nome} ({formatBRL(p.valor_mensal_centavos / 100)}/mês ·{' '}
                                            {p.limite_mensal.toLocaleString('pt-BR')} consultas)
                                        </option>
                                    ))}
                                </select>
                            </div>

                            <label className="flex items-center gap-2 text-xs text-slate-700">
                                <input
                                    type="checkbox"
                                    checked={sincLimites}
                                    onChange={(e) => setSincLimites(e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Aplicar valor mensal, cota mensal, rate limit e recursos do novo plano
                            </label>

                            <label className="flex items-center gap-2 text-xs text-slate-700">
                                <input
                                    type="checkbox"
                                    checked={sincPerfil}
                                    onChange={(e) => setSincPerfil(e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Aplicar perfil padrão (Web/API/Ambos) do novo plano
                            </label>
                        </div>
                    )}
                </TabbedModal>
            </AdminLayout>
        </>
    );
}
