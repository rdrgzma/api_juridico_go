import { Head, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import TabbedModal from '../../components/TabbedModal';
import AdminLayout from '../../layouts/AdminLayout';
import { formatBRL } from '../../lib/csrf';

type PerfilPadrao = 'api' | 'web' | 'ambos';
type PeriodicidadeRel = 'diario' | 'semanal' | 'quinzenal' | 'mensal' | 'sob_demanda';

interface PlanoRow {
    id: number;
    slug: string;
    nome: string;
    descricao: string | null;
    perfil_padrao: PerfilPadrao;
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
    ordem: number;
    total_clientes: number;
    clientes_ativos: number;
    mrr_centavos: number;
}

interface Props {
    planos: PlanoRow[];
}

type AbaModalPlano = 'cadastro' | 'valores' | 'limites' | 'recursos';

const PERFIL_LABELS: Record<PerfilPadrao, { label: string; cls: string }> = {
    api: { label: 'Somente API', cls: 'bg-slate-100 text-slate-700' },
    web: { label: 'Cliente Web', cls: 'bg-indigo-100 text-indigo-800' },
    ambos: { label: 'Web + API', cls: 'bg-emerald-100 text-emerald-800' },
};

export default function Planos({ planos }: Props) {
    const [modalPlano, setModalPlano] = useState(false);
    const [abaModal, setAbaModal] = useState<AbaModalPlano>('cadastro');
    const [erroValidacao, setErroValidacao] = useState<string | null>(null);
    const [editando, setEditando] = useState<PlanoRow | null>(null);

    const [transferOrigem, setTransferOrigem] = useState<PlanoRow | null>(null);
    const [destinoId, setDestinoId] = useState<number>(0);
    const [sincLimites, setSincLimites] = useState(true);
    const [sincPerfil, setSincPerfil] = useState(true);
    const [transferindo, setTransferindo] = useState(false);

    const form = useForm({
        nome: '',
        slug: '',
        descricao: '',
        perfil_padrao: 'ambos' as PerfilPadrao,
        valor_mensal_centavos: 29900,
        limite_mensal: 2500,
        limite_por_minuto: 90,
        inclui_relatorios: true,
        limite_relatorios_mes: 30,
        periodicidade_relatorio_padrao: 'diario' as PeriodicidadeRel,
        inclui_equipe_whitelabel: true,
        inclui_agenda: true,
        agenda_multiplos_colaboradores: false,
        inclui_cadastros_juridicos: true,
        inclui_ged: true,
        inclui_faturamento_cliente: true,
        inclui_calculadora: true,
        inclui_mni: true,
        inclui_alertas: true,
        inclui_acompanhamento: true,
        ordem: planos.length + 1,
        ativo: true,
        aplicar_aos_clientes: false,
        aplicar_perfil_aos_clientes: true,
    });

    function abrirNovo() {
        setEditando(null);
        setErroValidacao(null);
        setAbaModal('cadastro');
        form.setData({
            nome: '',
            slug: '',
            descricao: '',
            perfil_padrao: 'ambos',
            valor_mensal_centavos: 29900,
            limite_mensal: 2500,
            limite_por_minuto: 90,
            inclui_relatorios: true,
            limite_relatorios_mes: 30,
            periodicidade_relatorio_padrao: 'diario',
            inclui_equipe_whitelabel: true,
            inclui_agenda: true,
            agenda_multiplos_colaboradores: false,
            inclui_cadastros_juridicos: true,
            inclui_ged: true,
            inclui_faturamento_cliente: true,
            inclui_calculadora: true,
            inclui_mni: true,
            inclui_alertas: true,
            inclui_acompanhamento: true,
            ordem: planos.length + 1,
            ativo: true,
            aplicar_aos_clientes: false,
            aplicar_perfil_aos_clientes: true,
        });
        setModalPlano(true);
    }

    function abrirEditar(p: PlanoRow) {
        setEditando(p);
        setErroValidacao(null);
        setAbaModal('cadastro');
        form.setData({
            nome: p.nome,
            slug: p.slug,
            descricao: p.descricao ?? '',
            perfil_padrao: p.perfil_padrao || 'api',
            valor_mensal_centavos: p.valor_mensal_centavos,
            limite_mensal: p.limite_mensal,
            limite_por_minuto: p.limite_por_minuto,
            inclui_relatorios: Boolean(p.inclui_relatorios),
            limite_relatorios_mes: p.limite_relatorios_mes ?? 0,
            periodicidade_relatorio_padrao: (p.periodicidade_relatorio_padrao || 'diario') as PeriodicidadeRel,
            inclui_equipe_whitelabel: Boolean(p.inclui_equipe_whitelabel),
            inclui_agenda: Boolean(p.inclui_agenda),
            agenda_multiplos_colaboradores: Boolean(p.agenda_multiplos_colaboradores),
            inclui_cadastros_juridicos: Boolean(p.inclui_cadastros_juridicos),
            inclui_ged: Boolean(p.inclui_ged),
            inclui_faturamento_cliente: Boolean(p.inclui_faturamento_cliente),
            inclui_calculadora: Boolean(p.inclui_calculadora),
            inclui_mni: Boolean(p.inclui_mni),
            inclui_alertas: Boolean(p.inclui_alertas),
            inclui_acompanhamento: Boolean(p.inclui_acompanhamento),
            ordem: p.ordem,
            ativo: p.ativo,
            aplicar_aos_clientes: false,
            aplicar_perfil_aos_clientes: true,
        });
        setModalPlano(true);
    }

    function handleSalvar(e: FormEvent) {
        e.preventDefault();
        if (!form.data.nome.trim()) {
            setAbaModal('cadastro');
            setErroValidacao('Informe o nome do plano antes de salvar.');
            return;
        }
        setErroValidacao(null);
        if (editando) {
            form.put(`/admin/planos/${editando.id}`, {
                onSuccess: () => setModalPlano(false),
            });
        } else {
            form.post('/admin/planos', {
                onSuccess: () => setModalPlano(false),
            });
        }
    }

    function abrirTransferir(p: PlanoRow) {
        setTransferOrigem(p);
        const outro = planos.find((x) => x.id !== p.id);
        setDestinoId(outro?.id ?? 0);
        setSincLimites(true);
        setSincPerfil(true);
    }

    function handleTransferir(e: FormEvent) {
        e.preventDefault();
        if (!transferOrigem || !destinoId) return;
        setTransferindo(true);
        router.post(
            `/admin/planos/${transferOrigem.id}/transferir`,
            {
                destino_plano_id: destinoId,
                sincronizar_limites: sincLimites,
                sincronizar_perfil: sincPerfil,
            },
            {
                onFinish: () => setTransferindo(false),
                onSuccess: () => setTransferOrigem(null),
            },
        );
    }

    function handleExcluir(p: PlanoRow) {
        if (!window.confirm(`Excluir o plano "${p.nome}" (${p.slug})?`)) {
            return;
        }
        router.delete(`/admin/planos/${p.id}`);
    }

    const totalMRR = planos.reduce((acc, p) => acc + p.mrr_centavos, 0);
    const totalClientes = planos.reduce((acc, p) => acc + p.total_clientes, 0);

    return (
        <>
            <Head title="Planos — Painel Admin" />

            <AdminLayout
                title="Gerenciamento de Planos"
                subtitle="Crie novos planos, defina preço, cota mensal, perfil padrão e transfira clientes entre planos em lote."
            >
                <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
                    <div className="flex flex-wrap gap-3 text-xs">
                        <div className="rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-xs">
                            <span className="text-slate-500">Planos cadastrados: </span>
                            <strong className="text-slate-900">{planos.length}</strong>
                        </div>
                        <div className="rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-xs">
                            <span className="text-slate-500">Clientes vinculados: </span>
                            <strong className="text-slate-900">{totalClientes}</strong>
                        </div>
                        <div className="rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-xs">
                            <span className="text-slate-500">MRR consolidado: </span>
                            <strong className="text-emerald-700">{formatBRL(totalMRR / 100)}/mês</strong>
                        </div>
                    </div>

                    <button
                        type="button"
                        onClick={abrirNovo}
                        className="rounded-xl bg-slate-900 px-4 py-2.5 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Novo Plano
                    </button>
                </div>

                <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
                    {planos.map((p) => {
                        const perfilMeta = PERFIL_LABELS[p.perfil_padrao] ?? PERFIL_LABELS.api;
                        return (
                            <div
                                key={p.id}
                                className={`flex flex-col justify-between rounded-2xl border bg-white p-5 shadow-xs ${
                                    p.ativo ? 'border-slate-200' : 'border-rose-200 opacity-80'
                                }`}
                            >
                                <div>
                                    <div className="flex items-start justify-between gap-2">
                                        <div>
                                            <div className="flex items-center gap-2">
                                                <h2 className="text-base font-bold text-slate-900">{p.nome}</h2>
                                                <span className="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600">
                                                    {p.slug}
                                                </span>
                                            </div>
                                            <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${perfilMeta.cls}`}
                                                >
                                                    Padrão: {perfilMeta.label}
                                                </span>
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                        p.ativo
                                                            ? 'bg-emerald-100 text-emerald-800'
                                                            : 'bg-rose-100 text-rose-700'
                                                    }`}
                                                >
                                                    {p.ativo ? 'Ativo' : 'Inativo'}
                                                </span>
                                            </div>
                                        </div>

                                        <div className="text-right">
                                            <p className="text-lg font-extrabold text-slate-900">
                                                {formatBRL(p.valor_mensal_centavos / 100)}
                                            </p>
                                            <p className="text-[10px] text-slate-400">por mês</p>
                                        </div>
                                    </div>

                                    {p.descricao && (
                                        <p className="mt-3 text-xs leading-relaxed text-slate-600">
                                            {p.descricao}
                                        </p>
                                    )}

                                    <div className="mt-4 grid grid-cols-2 gap-2 rounded-xl bg-slate-50 p-3 text-xs">
                                        <div>
                                            <p className="text-[10px] text-slate-400">Cota Mensal</p>
                                            <p className="font-semibold text-slate-900">
                                                {p.limite_mensal.toLocaleString('pt-BR')} consultas
                                            </p>
                                        </div>
                                        <div>
                                            <p className="text-[10px] text-slate-400">Rate Limit</p>
                                            <p className="font-semibold text-slate-900">
                                                {p.limite_por_minuto} req/min
                                            </p>
                                        </div>
                                        <div>
                                            <p className="text-[10px] text-slate-400">Clientes</p>
                                            <p className="font-semibold text-slate-900">
                                                {p.total_clientes} ({p.clientes_ativos} ativos)
                                            </p>
                                        </div>
                                        <div>
                                            <p className="text-[10px] text-slate-400">MRR do Plano</p>
                                            <p className="font-semibold text-emerald-700">
                                                {formatBRL(p.mrr_centavos / 100)}
                                            </p>
                                        </div>
                                        <div className="col-span-2 border-t border-slate-200/70 pt-2">
                                            <p className="text-[10px] text-slate-400">Relatórios de Processos (PDF/JSON)</p>
                                            {p.inclui_relatorios ? (
                                                <p className="font-semibold text-indigo-700">
                                                    Incluído · {p.limite_relatorios_mes} relatório(s)/mês · padrão{' '}
                                                    {p.periodicidade_relatorio_padrao}
                                                </p>
                                            ) : (
                                                <p className="text-slate-500">Não incluído neste plano</p>
                                            )}
                                            <p className="mt-1 text-[11px] font-medium text-slate-700">
                                                Equipe &amp; White-Label:{' '}
                                                <span className={p.inclui_equipe_whitelabel ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_equipe_whitelabel ? 'Incluído' : 'Não incluído'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                Agenda:{' '}
                                                <span className={p.inclui_agenda ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_agenda
                                                        ? p.agenda_multiplos_colaboradores
                                                            ? 'Incluída (multi-colaboradores)'
                                                            : 'Incluída (1 agenda na conta)'
                                                        : 'Não incluída'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                Cadastros (Clientes &amp; Processos):{' '}
                                                <span className={p.inclui_cadastros_juridicos ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_cadastros_juridicos ? 'Incluído' : 'Não incluído'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                GED (Documentos):{' '}
                                                <span className={p.inclui_ged ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_ged ? 'Incluído' : 'Não incluído'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                Autoatendimento de Faturas:{' '}
                                                <span className={p.inclui_faturamento_cliente ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_faturamento_cliente ? 'Incluído' : 'Não incluído'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                Calculadora Judicial:{' '}
                                                <span className={p.inclui_calculadora ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_calculadora ? 'Incluída' : 'Não incluída'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                Cofre MNI &amp; Certificado A1:{' '}
                                                <span className={p.inclui_mni ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_mni ? 'Incluído' : 'Não incluído'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                Alertas Processuais:{' '}
                                                <span className={p.inclui_alertas ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_alertas ? 'Incluído' : 'Não incluído'}
                                                </span>
                                            </p>
                                            <p className="mt-0.5 text-[11px] font-medium text-slate-700">
                                                Acompanhamento de Processos:{' '}
                                                <span className={p.inclui_acompanhamento ? 'text-emerald-700' : 'text-slate-400'}>
                                                    {p.inclui_acompanhamento ? 'Incluído' : 'Não incluído'}
                                                </span>
                                            </p>
                                        </div>
                                    </div>
                                </div>

                                <div className="mt-4 flex flex-wrap items-center justify-end gap-1.5 border-t border-slate-100 pt-3">
                                    <button
                                        type="button"
                                        onClick={() => abrirEditar(p)}
                                        className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                    >
                                        Editar
                                    </button>
                                    <button
                                        type="button"
                                        disabled={planos.length < 2 || p.total_clientes === 0}
                                        onClick={() => abrirTransferir(p)}
                                        className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1.5 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-40"
                                    >
                                        Transferir Clientes
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => handleExcluir(p)}
                                        className="rounded-lg border border-rose-200 px-2.5 py-1.5 text-[11px] font-medium text-rose-700 hover:bg-rose-50"
                                    >
                                        Excluir
                                    </button>
                                </div>
                            </div>
                        );
                    })}
                </div>

                {/* Modal Criar / Editar Plano */}
                {modalPlano && (() => {
                    const recursosAtivosCount = [
                        form.data.inclui_relatorios,
                        form.data.inclui_equipe_whitelabel,
                        form.data.inclui_agenda,
                        form.data.inclui_cadastros_juridicos,
                        form.data.inclui_ged,
                        form.data.inclui_faturamento_cliente,
                        form.data.inclui_calculadora,
                        form.data.inclui_mni,
                        form.data.inclui_alertas,
                        form.data.inclui_acompanhamento,
                    ].filter(Boolean).length;

                    const abas: { id: AbaModalPlano; label: string; badge?: string }[] = [
                        { id: 'cadastro', label: 'Cadastro' },
                        { id: 'valores', label: 'Valores' },
                        { id: 'limites', label: 'Limites' },
                        { id: 'recursos', label: 'Recursos', badge: `${recursosAtivosCount}/10` },
                    ];

                    return (
                        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4">
                            <div className="flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl bg-white shadow-xl">
                                {/* Cabeçalho fixo */}
                                <div className="border-b border-slate-200 px-6 pt-5 pb-0">
                                    <div className="flex items-center justify-between pb-4">
                                        <div>
                                            <h2 className="text-base font-semibold text-slate-900">
                                                {editando ? `Editar Plano — ${editando.nome}` : 'Criar Novo Plano'}
                                            </h2>
                                            <p className="mt-0.5 text-xs text-slate-500">
                                                Organize identificação, precificação, cotas e módulos habilitados neste plano.
                                            </p>
                                        </div>
                                        <button
                                            type="button"
                                            onClick={() => setModalPlano(false)}
                                            className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
                                            aria-label="Fechar modal"
                                        >
                                            ✕
                                        </button>
                                    </div>

                                    {/* Abas */}
                                    <nav className="-mb-px flex gap-1 overflow-x-auto" aria-label="Abas do plano">
                                        {abas.map((aba) => {
                                            const ativa = abaModal === aba.id;
                                            return (
                                                <button
                                                    key={aba.id}
                                                    type="button"
                                                    onClick={() => setAbaModal(aba.id)}
                                                    className={`flex shrink-0 items-center gap-1.5 border-b-2 px-3.5 py-2.5 text-xs font-semibold transition ${
                                                        ativa
                                                            ? 'border-slate-900 text-slate-900'
                                                            : 'border-transparent text-slate-500 hover:border-slate-300 hover:text-slate-800'
                                                    }`}
                                                >
                                                    <span>{aba.label}</span>
                                                    {aba.badge && (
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
                                </div>

                                <form onSubmit={handleSalvar} className="flex min-h-0 flex-1 flex-col">
                                    {/* Corpo rolável */}
                                    <div className="flex-1 overflow-y-auto px-6 py-5">
                                        {erroValidacao && (
                                            <div className="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs font-medium text-rose-800">
                                                {erroValidacao}
                                            </div>
                                        )}

                                        {abaModal === 'cadastro' && (
                                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Nome do Plano *
                                                    </label>
                                                    <input
                                                        type="text"
                                                        value={form.data.nome}
                                                        onChange={(e) => {
                                                            form.setData('nome', e.target.value);
                                                            if (erroValidacao) setErroValidacao(null);
                                                        }}
                                                        placeholder="Ex: Escritório Web"
                                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                    />
                                                </div>

                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Identificador (slug)
                                                    </label>
                                                    <input
                                                        type="text"
                                                        disabled={Boolean(editando)}
                                                        value={form.data.slug}
                                                        onChange={(e) => form.setData('slug', e.target.value)}
                                                        placeholder="Gerado automaticamente"
                                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm disabled:bg-slate-100"
                                                    />
                                                </div>

                                                <div className="sm:col-span-2">
                                                    <label className="block text-xs font-medium text-slate-700">Descrição</label>
                                                    <textarea
                                                        rows={3}
                                                        value={form.data.descricao}
                                                        onChange={(e) => form.setData('descricao', e.target.value)}
                                                        placeholder="Descreva o público ideal e benefícios principais do plano..."
                                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-xs"
                                                    />
                                                </div>

                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Perfil Padrão
                                                    </label>
                                                    <select
                                                        value={form.data.perfil_padrao}
                                                        onChange={(e) =>
                                                            form.setData('perfil_padrao', e.target.value as PerfilPadrao)
                                                        }
                                                        className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                                    >
                                                        <option value="web">Cliente Web</option>
                                                        <option value="api">Somente API</option>
                                                        <option value="ambos">Web + API</option>
                                                    </select>
                                                </div>

                                                <div>
                                                    <label className="block text-xs font-medium text-slate-700">
                                                        Ordem de exibição
                                                    </label>
                                                    <input
                                                        type="number"
                                                        min={0}
                                                        value={form.data.ordem}
                                                        onChange={(e) => form.setData('ordem', Number(e.target.value))}
                                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                    />
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-3 sm:col-span-2">
                                                    <label className="flex items-center gap-2.5 text-xs font-medium text-slate-800">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.ativo}
                                                            onChange={(e) => form.setData('ativo', e.target.checked)}
                                                            className="rounded border-slate-300"
                                                        />
                                                        Plano ativo para novas assinaturas
                                                    </label>
                                                </div>
                                            </div>
                                        )}

                                        {abaModal === 'valores' && (
                                            <div className="space-y-4">
                                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                                    <div>
                                                        <label className="block text-xs font-medium text-slate-700">
                                                            Valor Mensal (em centavos)
                                                        </label>
                                                        <input
                                                            type="number"
                                                            min={0}
                                                            value={form.data.valor_mensal_centavos}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    'valor_mensal_centavos',
                                                                    Math.max(0, Number(e.target.value) || 0),
                                                                )
                                                            }
                                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                        />
                                                        <p className="mt-1 text-[11px] text-slate-500">
                                                            Ex.: 19900 = R$ 199,00 · 29900 = R$ 299,00 · 0 = Gratuito
                                                        </p>
                                                    </div>

                                                    <div>
                                                        <label className="block text-xs font-medium text-slate-700">
                                                            Valor Mensal (em Reais)
                                                        </label>
                                                        <input
                                                            type="number"
                                                            min={0}
                                                            step="0.01"
                                                            value={(form.data.valor_mensal_centavos / 100).toFixed(2)}
                                                            onChange={(e) => {
                                                                const reais = Number(e.target.value);
                                                                if (!Number.isNaN(reais) && reais >= 0) {
                                                                    form.setData(
                                                                        'valor_mensal_centavos',
                                                                        Math.round(reais * 100),
                                                                    );
                                                                }
                                                            }}
                                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                        />
                                                        <p className="mt-1 text-[11px] text-slate-500">
                                                            Sincronizado automaticamente com o campo em centavos.
                                                        </p>
                                                    </div>
                                                </div>

                                                <div className="grid grid-cols-1 gap-3 rounded-xl border border-emerald-200 bg-emerald-50/70 p-4 sm:grid-cols-2">
                                                    <div>
                                                        <p className="text-[11px] font-medium text-emerald-800">
                                                            Cobrança Mensal Exibida
                                                        </p>
                                                        <p className="mt-0.5 text-xl font-extrabold text-emerald-900">
                                                            {formatBRL(form.data.valor_mensal_centavos / 100)}/mês
                                                        </p>
                                                    </div>
                                                    <div>
                                                        <p className="text-[11px] font-medium text-emerald-800">
                                                            Projeção Anual por Cliente
                                                        </p>
                                                        <p className="mt-0.5 text-xl font-extrabold text-emerald-900">
                                                            {formatBRL((form.data.valor_mensal_centavos * 12) / 100)}/ano
                                                        </p>
                                                    </div>
                                                </div>
                                            </div>
                                        )}

                                        {abaModal === 'limites' && (
                                            <div className="space-y-4">
                                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                                    <div>
                                                        <label className="block text-xs font-medium text-slate-700">
                                                            Cota Mensal (consultas)
                                                        </label>
                                                        <input
                                                            type="number"
                                                            min={1}
                                                            value={form.data.limite_mensal}
                                                            onChange={(e) =>
                                                                form.setData('limite_mensal', Number(e.target.value))
                                                            }
                                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                        />
                                                        <p className="mt-1 text-[11px] text-slate-500">
                                                            Total de consultas processuais permitidas por ciclo mensal.
                                                        </p>
                                                    </div>

                                                    <div>
                                                        <label className="block text-xs font-medium text-slate-700">
                                                            Rate Limit (req/min)
                                                        </label>
                                                        <input
                                                            type="number"
                                                            min={1}
                                                            value={form.data.limite_por_minuto}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    'limite_por_minuto',
                                                                    Number(e.target.value),
                                                                )
                                                            }
                                                            className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                                        />
                                                        <p className="mt-1 text-[11px] text-slate-500">
                                                            Máximo de requisições por minuto na API e portal.
                                                        </p>
                                                    </div>
                                                </div>

                                                <div className="rounded-xl border border-indigo-200 bg-indigo-50/50 p-4">
                                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                                        <div>
                                                            <p className="text-xs font-semibold text-indigo-950">
                                                                Limites de Relatórios de Processos
                                                            </p>
                                                            <p className="text-[11px] text-slate-600">
                                                                {form.data.inclui_relatorios
                                                                    ? 'Defina a franquia mensal e a periodicidade padrão.'
                                                                    : 'Relatórios desativados na aba Recursos.'}
                                                            </p>
                                                        </div>
                                                        {!form.data.inclui_relatorios && (
                                                            <button
                                                                type="button"
                                                                onClick={() => setAbaModal('recursos')}
                                                                className="rounded-lg border border-indigo-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-50"
                                                            >
                                                                Ativar em Recursos
                                                            </button>
                                                        )}
                                                    </div>

                                                    <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
                                                        <div>
                                                            <label className="block text-[11px] font-medium text-slate-700">
                                                                Quantidade de Relatórios / Mês
                                                            </label>
                                                            <input
                                                                type="number"
                                                                min={0}
                                                                disabled={!form.data.inclui_relatorios}
                                                                value={form.data.limite_relatorios_mes}
                                                                onChange={(e) =>
                                                                    form.setData(
                                                                        'limite_relatorios_mes',
                                                                        Number(e.target.value),
                                                                    )
                                                                }
                                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs disabled:bg-slate-100 disabled:text-slate-400"
                                                            />
                                                        </div>
                                                        <div>
                                                            <label className="block text-[11px] font-medium text-slate-700">
                                                                Periodicidade Padrão
                                                            </label>
                                                            <select
                                                                disabled={!form.data.inclui_relatorios}
                                                                value={form.data.periodicidade_relatorio_padrao}
                                                                onChange={(e) =>
                                                                    form.setData(
                                                                        'periodicidade_relatorio_padrao',
                                                                        e.target.value as PeriodicidadeRel,
                                                                    )
                                                                }
                                                                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs disabled:bg-slate-100 disabled:text-slate-400"
                                                            >
                                                                <option value="diario">Diário</option>
                                                                <option value="semanal">Semanal</option>
                                                                <option value="quinzenal">Quinzenal</option>
                                                                <option value="mensal">Mensal</option>
                                                                <option value="sob_demanda">Sob Demanda</option>
                                                            </select>
                                                        </div>
                                                    </div>
                                                </div>
                                            </div>
                                        )}

                                        {abaModal === 'recursos' && (
                                            <div className="space-y-2.5">
                                                <div className="rounded-xl border border-indigo-200 bg-indigo-50/50 p-3.5">
                                                    <label className="flex items-start gap-2.5 text-xs font-semibold text-indigo-950">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_relatorios}
                                                            onChange={(e) =>
                                                                form.setData('inclui_relatorios', e.target.checked)
                                                            }
                                                            className="mt-0.5 rounded border-indigo-300"
                                                        />
                                                        <span>
                                                            Incluir Relatórios de Processos (PDF / JSON / Agendado)
                                                            <span className="mt-0.5 block font-normal text-[11px] text-slate-600">
                                                                Configure a cota mensal e periodicidade na aba Limites.
                                                            </span>
                                                        </span>
                                                    </label>
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_equipe_whitelabel}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    'inclui_equipe_whitelabel',
                                                                    e.target.checked,
                                                                )
                                                            }
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir Equipe (sub-contas) &amp; White-Label (marca própria em PDFs/Laudos)
                                                    </label>
                                                </div>

                                                <div className="space-y-2 rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_agenda}
                                                            onChange={(e) =>
                                                                form.setData('inclui_agenda', e.target.checked)
                                                            }
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir Agenda Jurídica (Audiências, Prazos, Google &amp; Outlook)
                                                    </label>
                                                    {form.data.inclui_agenda && (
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
                                                            Permitir várias agendas por colaborador (desmarcado = apenas 1 agenda na conta)
                                                        </label>
                                                    )}
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_cadastros_juridicos}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    'inclui_cadastros_juridicos',
                                                                    e.target.checked,
                                                                )
                                                            }
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir Cadastros Jurídicos (Clientes do Escritório, Processos por CPF/CNPJ, Histórico e Comentários)
                                                    </label>
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_ged}
                                                            onChange={(e) =>
                                                                form.setData('inclui_ged', e.target.checked)
                                                            }
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir GED (Gestão Eletrônica de Documentos — Clientes, Processos, Globais &amp; Privados)
                                                    </label>
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_faturamento_cliente}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    'inclui_faturamento_cliente',
                                                                    e.target.checked,
                                                                )
                                                            }
                                                            className="rounded border-slate-300"
                                                        />
                                                        Permitir que o Cliente Gere e Pague Faturas no Portal (Asaas / Stripe)
                                                    </label>
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_calculadora}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    'inclui_calculadora',
                                                                    e.target.checked,
                                                                )
                                                            }
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir Calculadora Judicial &amp; Histórico de Laudos no Painel
                                                    </label>
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_mni}
                                                            onChange={(e) => form.setData('inclui_mni', e.target.checked)}
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir Cofre MNI 2.2.2 &amp; Certificado Digital A1 (consulta em tempo real eproc/PJe)
                                                    </label>
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_alertas}
                                                            onChange={(e) => form.setData('inclui_alertas', e.target.checked)}
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir Alertas Automáticos de Movimentações por E-mail (Advogado e Cliente)
                                                    </label>
                                                </div>

                                                <div className="rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                                    <label className="flex items-center gap-2.5 text-xs font-semibold text-slate-900">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.inclui_acompanhamento}
                                                            onChange={(e) => form.setData('inclui_acompanhamento', e.target.checked)}
                                                            className="rounded border-slate-300"
                                                        />
                                                        Incluir Acompanhamento Contínuo de Processos na Ficha (Botão Acompanhar &amp; Fila CNJ)
                                                    </label>
                                                </div>
                                            </div>
                                        )}
                                    </div>

                                    {/* Rodapé fixo */}
                                    <div className="border-t border-slate-200 bg-slate-50/70 px-6 py-4">
                                        {editando && editando.total_clientes > 0 && (
                                            <div className="mb-3 space-y-1.5 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-2.5">
                                                <label className="flex items-center gap-2 text-xs font-medium text-amber-900">
                                                    <input
                                                        type="checkbox"
                                                        checked={form.data.aplicar_aos_clientes}
                                                        onChange={(e) =>
                                                            form.setData('aplicar_aos_clientes', e.target.checked)
                                                        }
                                                        className="rounded border-amber-300"
                                                    />
                                                    Aplicar novo valor, limites e recursos aos {editando.total_clientes}{' '}
                                                    cliente(s) atuais deste plano
                                                </label>
                                                {form.data.aplicar_aos_clientes && (
                                                    <label className="ml-6 flex items-center gap-2 text-[11px] text-amber-800">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.aplicar_perfil_aos_clientes}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    'aplicar_perfil_aos_clientes',
                                                                    e.target.checked,
                                                                )
                                                            }
                                                            className="rounded border-amber-300"
                                                        />
                                                        Também atualizar o perfil de acesso ({PERFIL_LABELS[form.data.perfil_padrao]?.label ?? form.data.perfil_padrao}) desses clientes
                                                    </label>
                                                )}
                                            </div>
                                        )}

                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div className="flex items-center gap-1.5 text-[11px] text-slate-500">
                                                {abaModal !== 'cadastro' && (
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            const ordem: AbaModalPlano[] = [
                                                                'cadastro',
                                                                'valores',
                                                                'limites',
                                                                'recursos',
                                                            ];
                                                            const idx = ordem.indexOf(abaModal);
                                                            if (idx > 0) setAbaModal(ordem[idx - 1]);
                                                        }}
                                                        className="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                                                    >
                                                        ← Anterior
                                                    </button>
                                                )}
                                                {abaModal !== 'recursos' && (
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            const ordem: AbaModalPlano[] = [
                                                                'cadastro',
                                                                'valores',
                                                                'limites',
                                                                'recursos',
                                                            ];
                                                            const idx = ordem.indexOf(abaModal);
                                                            if (idx < ordem.length - 1) setAbaModal(ordem[idx + 1]);
                                                        }}
                                                        className="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                                                    >
                                                        Próxima aba →
                                                    </button>
                                                )}
                                            </div>

                                            <div className="flex items-center gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() => setModalPlano(false)}
                                                    className="rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                                >
                                                    Cancelar
                                                </button>
                                                <button
                                                    type="submit"
                                                    disabled={form.processing}
                                                    className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
                                                >
                                                    {form.processing ? 'Salvando...' : 'Salvar Plano'}
                                                </button>
                                            </div>
                                        </div>
                                    </div>
                                </form>
                            </div>
                        </div>
                    );
                })()}

                {/* Modal Transferir Clientes em Lote */}
                <TabbedModal
                    open={Boolean(transferOrigem)}
                    onClose={() => setTransferOrigem(null)}
                    title={transferOrigem ? `Transferir Clientes de “${transferOrigem.nome}”` : 'Transferir Clientes'}
                    subtitle={
                        transferOrigem
                            ? `Move todos os ${transferOrigem.total_clientes} cliente(s) deste plano para outro plano cadastrado.`
                            : undefined
                    }
                    maxWidthClass="max-w-md"
                    onSubmit={handleTransferir}
                    processing={transferindo}
                    submitDisabled={!destinoId}
                    submitLabel="Confirmar Transferência"
                    submitProcessingLabel="Transferindo..."
                    submitTone="indigo"
                >
                    {transferOrigem && (
                        <div className="space-y-3">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Plano de Destino *
                                </label>
                                <select
                                    required
                                    value={destinoId}
                                    onChange={(e) => setDestinoId(Number(e.target.value))}
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                >
                                    {planos
                                        .filter((x) => x.id !== transferOrigem.id)
                                        .map((p) => (
                                            <option key={p.id} value={p.id}>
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
                                Atualizar valor mensal, cota mensal, rate limit e recursos para o plano destino
                            </label>

                            <label className="flex items-center gap-2 text-xs text-slate-700">
                                <input
                                    type="checkbox"
                                    checked={sincPerfil}
                                    onChange={(e) => setSincPerfil(e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Atualizar perfil de acesso (Web/API/Ambos) para o padrão do plano destino
                            </label>
                        </div>
                    )}
                </TabbedModal>
            </AdminLayout>
        </>
    );
}
