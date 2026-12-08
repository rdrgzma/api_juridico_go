import { Head, Link, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import PortalLayout from '../../layouts/PortalLayout';

interface ClienteAlertaCfg {
    id: number;
    nome: string;
    email: string;
    alerta_email_ativo: boolean;
    alerta_email_destino: string;
    alerta_janela_inicio: string;
    alerta_janela_fim: string;
    alerta_smtp_proprio?: boolean;
    alerta_smtp_host?: string;
    alerta_smtp_port?: number;
    alerta_smtp_usuario?: string;
    alerta_smtp_criptografia?: string;
    alerta_smtp_remetente_email?: string;
    alerta_smtp_remetente_nome?: string;
}

interface ProcessoAlertaItem {
    id: number;
    numero_cnj: string;
    tribunal: string;
    titulo: string;
    notificar_advogado: boolean;
    notificar_cliente: boolean;
    cliente_adv_nome: string;
    cliente_adv_email: string;
}

interface AlertaHistoricoItem {
    id: number;
    numero_cnj: string;
    canal: string;
    destinatario_tipo: string;
    destinatario_nome: string;
    destinatario_contato: string;
    resumo: string;
    data_movimentacao: string;
    status: string;
    tentativas: number;
    agendado_para: string;
    enviado_em?: string | null;
    erro_msg: string;
}

interface Props {
    cliente: ClienteAlertaCfg;
    temSmtpSenha?: boolean;
    processos: ProcessoAlertaItem[];
    historico: AlertaHistoricoItem[];
}

export default function Alertas({
    cliente,
    temSmtpSenha = false,
    processos = [],
    historico = [],
}: Props) {
    const [salvandoProcId, setSalvandoProcId] = useState<number | null>(null);
    const [processandoFila, setProcessandoFila] = useState(false);
    const [testandoEmail, setTestandoEmail] = useState(false);

    const [modalManualProc, setModalManualProc] = useState<ProcessoAlertaItem | null>(null);
    const [manualAdv, setManualAdv] = useState(true);
    const [manualCli, setManualCli] = useState(false);
    const [manualMsg, setManualMsg] = useState('');
    const [enviandoManual, setEnviandoManual] = useState(false);

    const form = useForm({
        alerta_email_ativo: Boolean(cliente?.alerta_email_ativo ?? true),
        alerta_email_destino: cliente?.alerta_email_destino || '',
        alerta_janela_inicio: cliente?.alerta_janela_inicio || '08:00',
        alerta_janela_fim: cliente?.alerta_janela_fim || '20:00',
        alerta_smtp_proprio: Boolean(cliente?.alerta_smtp_proprio),
        alerta_smtp_host: cliente?.alerta_smtp_host || '',
        alerta_smtp_port: cliente?.alerta_smtp_port || 587,
        alerta_smtp_usuario: cliente?.alerta_smtp_usuario || '',
        alerta_smtp_senha: '',
        alerta_smtp_criptografia: cliente?.alerta_smtp_criptografia || 'starttls',
        alerta_smtp_remetente_email: cliente?.alerta_smtp_remetente_email || '',
        alerta_smtp_remetente_nome: cliente?.alerta_smtp_remetente_nome || '',
    });

    function handleSaveConfig(e: FormEvent) {
        e.preventDefault();
        form.put('/portal/alertas/config', {
            preserveScroll: true,
            onSuccess: () => form.setData('alerta_smtp_senha', ''),
        });
    }

    function toggleProcesso(p: ProcessoAlertaItem, field: 'notificar_advogado' | 'notificar_cliente') {
        setSalvandoProcId(p.id);
        router.post(
            `/portal/alertas/processos/${p.id}`,
            {
                notificar_advogado:
                    field === 'notificar_advogado' ? !p.notificar_advogado : p.notificar_advogado,
                notificar_cliente:
                    field === 'notificar_cliente' ? !p.notificar_cliente : p.notificar_cliente,
            },
            {
                preserveScroll: true,
                onFinish: () => setSalvandoProcId(null),
            },
        );
    }

    function abrirModalManual(p: ProcessoAlertaItem) {
        setModalManualProc(p);
        setManualAdv(true);
        setManualCli(Boolean(p.cliente_adv_email && p.notificar_cliente));
        setManualMsg('');
    }

    function handleDispararManual(e: FormEvent) {
        e.preventDefault();
        if (!modalManualProc) return;
        setEnviandoManual(true);
        router.post(
            `/portal/alertas/processos/${modalManualProc.id}/disparar`,
            {
                enviar_advogado: manualAdv,
                enviar_cliente: manualCli,
                mensagem: manualMsg,
            },
            {
                preserveScroll: true,
                onSuccess: () => setModalManualProc(null),
                onFinish: () => setEnviandoManual(false),
            },
        );
    }

    function handleTestarEmail() {
        setTestandoEmail(true);
        router.post(
            '/portal/alertas/testar-email',
            { email_destino: form.data.alerta_email_destino || cliente.email },
            {
                preserveScroll: true,
                onFinish: () => setTestandoEmail(false),
            },
        );
    }

    function handleProcessarAgora() {
        setProcessandoFila(true);
        router.post(
            '/portal/alertas/processar-agora',
            {},
            {
                preserveScroll: true,
                onFinish: () => setProcessandoFila(false),
            },
        );
    }

    const pendentesCount = historico.filter((h) => h.status === 'pendente').length;

    return (
        <>
            <Head title="Alertas & Notificações — Portal do Cliente" />

            <PortalLayout
                title="Alertas de Andamento Processual"
                subtitle="Disparo automático na sincronização ou manual a qualquer momento, usando o e-mail do sistema ou o SMTP próprio do seu escritório."
            >
                <div className="space-y-6">
                    <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                        {/* Configurações Globais + SMTP Próprio */}
                        <form
                            onSubmit={handleSaveConfig}
                            className="space-y-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-5"
                        >
                            <div className="flex items-center justify-between border-b border-slate-100 pb-3">
                                <h2 className="text-sm font-semibold text-slate-900">
                                    Canal E-mail, Janela &amp; SMTP
                                </h2>
                                <span className="rounded-full bg-emerald-50 px-2.5 py-0.5 text-[10px] font-semibold text-emerald-700">
                                    Automático + Manual
                                </span>
                            </div>

                            <label className="flex items-center gap-2.5 rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs font-semibold text-slate-900">
                                <input
                                    type="checkbox"
                                    checked={form.data.alerta_email_ativo}
                                    onChange={(e) => form.setData('alerta_email_ativo', e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Enviar alertas automáticos por E-mail quando houver novas movimentações
                            </label>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    E-mail Principal do Escritório (Advogado)
                                </label>
                                <input
                                    type="email"
                                    value={form.data.alerta_email_destino}
                                    onChange={(e) => form.setData('alerta_email_destino', e.target.value)}
                                    placeholder={cliente?.email || 'advogado@escritorio.com.br'}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                                <p className="mt-1 text-[11px] text-slate-500">
                                    Se vazio, usa o e-mail da conta ({cliente?.email}).
                                </p>
                            </div>

                            <div className="grid grid-cols-2 gap-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Início da Janela
                                    </label>
                                    <input
                                        type="time"
                                        value={form.data.alerta_janela_inicio}
                                        onChange={(e) => form.setData('alerta_janela_inicio', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Fim da Janela
                                    </label>
                                    <input
                                        type="time"
                                        value={form.data.alerta_janela_fim}
                                        onChange={(e) => form.setData('alerta_janela_fim', e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                    />
                                </div>
                            </div>

                            {/* SMTP Próprio do Escritório */}
                            <div className="space-y-3 rounded-xl border border-indigo-100 bg-indigo-50/40 p-3.5">
                                <label className="flex items-center gap-2 text-xs font-semibold text-slate-900">
                                    <input
                                        type="checkbox"
                                        checked={form.data.alerta_smtp_proprio}
                                        onChange={(e) => form.setData('alerta_smtp_proprio', e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Usar servidor SMTP próprio do escritório (senão usa o SMTP padrão do sistema)
                                </label>

                                {form.data.alerta_smtp_proprio && (
                                    <div className="grid grid-cols-2 gap-2.5 pt-1">
                                        <div className="col-span-2">
                                            <label className="block text-[11px] font-medium text-slate-700">
                                                Host SMTP
                                            </label>
                                            <input
                                                type="text"
                                                value={form.data.alerta_smtp_host}
                                                onChange={(e) => form.setData('alerta_smtp_host', e.target.value)}
                                                placeholder="smtp.seuescritorio.com.br"
                                                className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-[11px] font-medium text-slate-700">
                                                Porta
                                            </label>
                                            <input
                                                type="number"
                                                value={form.data.alerta_smtp_port}
                                                onChange={(e) =>
                                                    form.setData('alerta_smtp_port', Number(e.target.value) || 587)
                                                }
                                                className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-[11px] font-medium text-slate-700">
                                                Criptografia
                                            </label>
                                            <select
                                                value={form.data.alerta_smtp_criptografia}
                                                onChange={(e) =>
                                                    form.setData('alerta_smtp_criptografia', e.target.value)
                                                }
                                                className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            >
                                                <option value="starttls">STARTTLS (587)</option>
                                                <option value="tls">SSL / TLS (465)</option>
                                                <option value="none">Sem TLS</option>
                                            </select>
                                        </div>
                                        <div>
                                            <label className="block text-[11px] font-medium text-slate-700">
                                                Usuário SMTP
                                            </label>
                                            <input
                                                type="text"
                                                value={form.data.alerta_smtp_usuario}
                                                onChange={(e) => form.setData('alerta_smtp_usuario', e.target.value)}
                                                className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-[11px] font-medium text-slate-700">
                                                Senha SMTP{' '}
                                                {temSmtpSenha && (
                                                    <span className="text-emerald-700">(salva)</span>
                                                )}
                                            </label>
                                            <input
                                                type="password"
                                                value={form.data.alerta_smtp_senha}
                                                onChange={(e) => form.setData('alerta_smtp_senha', e.target.value)}
                                                placeholder={temSmtpSenha ? 'Manter atual' : 'Senha SMTP'}
                                                className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-[11px] font-medium text-slate-700">
                                                E-mail Remetente
                                            </label>
                                            <input
                                                type="email"
                                                value={form.data.alerta_smtp_remetente_email}
                                                onChange={(e) =>
                                                    form.setData('alerta_smtp_remetente_email', e.target.value)
                                                }
                                                className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-[11px] font-medium text-slate-700">
                                                Nome Remetente
                                            </label>
                                            <input
                                                type="text"
                                                value={form.data.alerta_smtp_remetente_nome}
                                                onChange={(e) =>
                                                    form.setData('alerta_smtp_remetente_nome', e.target.value)
                                                }
                                                className="mt-0.5 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
                                            />
                                        </div>
                                    </div>
                                )}
                            </div>

                            <div className="flex flex-wrap gap-2 pt-1">
                                <button
                                    type="submit"
                                    disabled={form.processing}
                                    className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-700 disabled:opacity-50"
                                >
                                    {form.processing ? 'Salvando...' : 'Salvar Configurações'}
                                </button>
                                <button
                                    type="button"
                                    disabled={testandoEmail}
                                    onClick={handleTestarEmail}
                                    className="rounded-xl border border-indigo-200 bg-indigo-50 px-3 py-2 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-50"
                                >
                                    {testandoEmail ? 'Enviando teste...' : 'Enviar E-mail de Teste'}
                                </button>
                            </div>
                        </form>

                        {/* Regras Automáticas + Disparo Manual por Processo */}
                        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-7">
                            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
                                <div>
                                    <h2 className="text-sm font-semibold text-slate-900">
                                        Processos Monitorados ({processos.length})
                                    </h2>
                                    <p className="text-xs text-slate-500">
                                        Configure o envio automático ou clique em <strong>Disparar Alerta</strong>{' '}
                                        para notificar manualmente agora.
                                    </p>
                                </div>
                                <Link
                                    href="/portal/processos"
                                    className="text-xs font-medium text-indigo-600 hover:underline"
                                >
                                    Gerenciar Carteira →
                                </Link>
                            </div>

                            {processos.length === 0 ? (
                                <div className="mt-6 rounded-xl border border-dashed border-slate-200 bg-slate-50 p-6 text-center text-xs text-slate-500">
                                    Nenhum processo cadastrado na carteira ainda.
                                </div>
                            ) : (
                                <div className="mt-4 max-h-[420px] divide-y divide-slate-100 overflow-y-auto">
                                    {processos.map((p) => (
                                        <div
                                            key={p.id}
                                            className="flex flex-wrap items-center justify-between gap-3 py-3 text-xs"
                                        >
                                            <div className="min-w-0 flex-1">
                                                <div className="flex items-center gap-2">
                                                    <Link
                                                        href={`/portal/processos/${p.id}`}
                                                        className="font-mono font-semibold text-slate-900 hover:text-indigo-600"
                                                    >
                                                        {p.numero_cnj}
                                                    </Link>
                                                    {p.tribunal && (
                                                        <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-700">
                                                            {p.tribunal}
                                                        </span>
                                                    )}
                                                </div>
                                                <p className="truncate text-[11px] text-slate-500">
                                                    {p.titulo || 'Sem título'}
                                                    {p.cliente_adv_nome
                                                        ? ` · Cliente: ${p.cliente_adv_nome}${p.cliente_adv_email ? ` (${p.cliente_adv_email})` : ' (sem e-mail)'}`
                                                        : ' · Sem cliente vinculado'}
                                                </p>
                                            </div>

                                            <div className="flex flex-wrap items-center gap-3">
                                                <label className="flex cursor-pointer items-center gap-1.5 text-[11px] font-medium text-slate-700">
                                                    <input
                                                        type="checkbox"
                                                        disabled={salvandoProcId === p.id}
                                                        checked={Boolean(p.notificar_advogado)}
                                                        onChange={() => toggleProcesso(p, 'notificar_advogado')}
                                                        className="rounded border-slate-300"
                                                    />
                                                    Advogado
                                                </label>
                                                <label
                                                    title={
                                                        p.cliente_adv_email
                                                            ? `Enviar para ${p.cliente_adv_email}`
                                                            : 'Vincule um cliente com e-mail ao processo para ativar'
                                                    }
                                                    className={`flex items-center gap-1.5 text-[11px] font-medium ${
                                                        p.cliente_adv_email
                                                            ? 'cursor-pointer text-slate-700'
                                                            : 'cursor-not-allowed text-slate-400'
                                                    }`}
                                                >
                                                    <input
                                                        type="checkbox"
                                                        disabled={salvandoProcId === p.id || !p.cliente_adv_email}
                                                        checked={Boolean(p.notificar_cliente)}
                                                        onChange={() => toggleProcesso(p, 'notificar_cliente')}
                                                        className="rounded border-slate-300"
                                                    />
                                                    Cliente Final
                                                </label>
                                                <button
                                                    type="button"
                                                    onClick={() => abrirModalManual(p)}
                                                    className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-semibold text-indigo-700 hover:bg-indigo-100"
                                                >
                                                    Disparar Alerta
                                                </button>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>

                    {/* Fila & Histórico de Disparos */}
                    <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-3">
                            <div>
                                <h2 className="text-sm font-semibold text-slate-900">
                                    Fila &amp; Histórico de Alertas ({historico.length})
                                </h2>
                                <p className="text-xs text-slate-500">
                                    {pendentesCount > 0
                                        ? `${pendentesCount} alerta(s) pendente(s) aguardando janela de envio ou próximo ciclo (a cada 5 min).`
                                        : 'Nenhuma pendência na fila no momento.'}
                                </p>
                            </div>
                            <button
                                type="button"
                                disabled={processandoFila}
                                onClick={handleProcessarAgora}
                                className="rounded-xl border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                            >
                                {processandoFila ? 'Processando...' : 'Despachar Vencidos Agora'}
                            </button>
                        </div>

                        {historico.length === 0 ? (
                            <p className="py-8 text-center text-xs text-slate-500">
                                Os alertas automáticos ou manuais aparecerão aqui assim que forem registrados.
                            </p>
                        ) : (
                            <div className="mt-4 overflow-x-auto">
                                <table className="w-full text-left text-xs">
                                    <thead>
                                        <tr className="border-b border-slate-200 text-[11px] font-semibold text-slate-500 uppercase">
                                            <th className="py-2 pr-3">Processo</th>
                                            <th className="py-2 pr-3">Destinatário</th>
                                            <th className="py-2 pr-3">Movimentação</th>
                                            <th className="py-2 pr-3">Status</th>
                                            <th className="py-2">Agendado / Enviado (UTC)</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-slate-100">
                                        {historico.map((h) => (
                                            <tr key={h.id}>
                                                <td className="py-2.5 pr-3 font-mono font-medium text-slate-900">
                                                    {h.numero_cnj || '—'}
                                                </td>
                                                <td className="py-2.5 pr-3">
                                                    <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-700 uppercase">
                                                        {h.destinatario_tipo}
                                                    </span>{' '}
                                                    <span className="text-slate-700">{h.destinatario_contato}</span>
                                                </td>
                                                <td className="max-w-md py-2.5 pr-3 text-slate-700">
                                                    {h.data_movimentacao && (
                                                        <span className="mr-1.5 font-semibold text-indigo-700">
                                                            [{h.data_movimentacao}]
                                                        </span>
                                                    )}
                                                    {h.resumo}
                                                </td>
                                                <td className="py-2.5 pr-3">
                                                    <span
                                                        className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                            h.status === 'enviado'
                                                                ? 'bg-emerald-100 text-emerald-800'
                                                                : h.status === 'falhou'
                                                                  ? 'bg-rose-100 text-rose-800'
                                                                  : h.status === 'ignorado'
                                                                    ? 'bg-slate-200 text-slate-700'
                                                                    : 'bg-amber-100 text-amber-800'
                                                        }`}
                                                    >
                                                        {h.status}
                                                    </span>
                                                    {h.erro_msg && (
                                                        <p className="mt-0.5 max-w-xs truncate text-[10px] text-rose-600">
                                                            {h.erro_msg}
                                                        </p>
                                                    )}
                                                </td>
                                                <td className="py-2.5 text-[11px] text-slate-500">
                                                    {h.enviado_em || h.agendado_para}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </div>
                </div>

                {/* Modal de Disparo Manual Imediato */}
                {modalManualProc && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/50 p-4 backdrop-blur-xs">
                        <form
                            onSubmit={handleDispararManual}
                            className="w-full max-w-md space-y-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xl"
                        >
                            <div className="flex items-start justify-between gap-2 border-b border-slate-100 pb-3">
                                <div>
                                    <h3 className="text-sm font-bold text-slate-900">
                                        Disparar Alerta Manual Agora
                                    </h3>
                                    <p className="mt-0.5 font-mono text-xs text-slate-500">
                                        {modalManualProc.numero_cnj}
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => setModalManualProc(null)}
                                    className="rounded-lg px-2 py-1 text-xs text-slate-500 hover:bg-slate-100"
                                >
                                    ✕
                                </button>
                            </div>

                            <div className="space-y-2 text-xs">
                                <label className="flex items-center gap-2 rounded-xl border border-slate-200 p-2.5 font-medium text-slate-800">
                                    <input
                                        type="checkbox"
                                        checked={manualAdv}
                                        onChange={(e) => setManualAdv(e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Enviar para Advogado ({form.data.alerta_email_destino || cliente.email})
                                </label>
                                <label
                                    className={`flex items-center gap-2 rounded-xl border border-slate-200 p-2.5 font-medium ${
                                        modalManualProc.cliente_adv_email
                                            ? 'text-slate-800'
                                            : 'bg-slate-50 text-slate-400'
                                    }`}
                                >
                                    <input
                                        type="checkbox"
                                        disabled={!modalManualProc.cliente_adv_email}
                                        checked={manualCli}
                                        onChange={(e) => setManualCli(e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Enviar para Cliente Final (
                                    {modalManualProc.cliente_adv_email || 'sem e-mail vinculado'})
                                </label>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Mensagem complementar (opcional)
                                </label>
                                <textarea
                                    rows={3}
                                    value={manualMsg}
                                    onChange={(e) => setManualMsg(e.target.value)}
                                    placeholder="Ex.: Processo concluído para sentença. Favor acompanhar os próximos passos."
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                                <p className="mt-1 text-[11px] text-slate-500">
                                    Inclui automaticamente os últimos andamentos registrados do processo.
                                </p>
                            </div>

                            <div className="flex justify-end gap-2 border-t border-slate-100 pt-3">
                                <button
                                    type="button"
                                    onClick={() => setModalManualProc(null)}
                                    className="rounded-xl border border-slate-200 px-3.5 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    Cancelar
                                </button>
                                <button
                                    type="submit"
                                    disabled={enviandoManual || (!manualAdv && !manualCli)}
                                    className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                                >
                                    {enviandoManual ? 'Enviando...' : 'Enviar Alerta Agora'}
                                </button>
                            </div>
                        </form>
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
