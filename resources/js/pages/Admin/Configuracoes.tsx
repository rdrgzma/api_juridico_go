import { Head, router, useForm } from '@inertiajs/react';
import { useEffect, useState, type FormEvent } from 'react';
import AdminLayout from '../../layouts/AdminLayout';

interface ConfigSistema {
    timezone: string;
    formato_data: string;
    formato_hora: string;
    exibir_sigla_fuso: boolean;
    offset_minutos_ajuste: number;
    smtp_ativo?: boolean;
    smtp_host?: string;
    smtp_port?: number;
    smtp_usuario?: string;
    smtp_criptografia?: string;
    smtp_remetente_email?: string;
    smtp_remetente_nome?: string;
}

interface TimezoneOption {
    id: string;
    label: string;
}

interface Props {
    config: ConfigSistema;
    temSmtpSenha?: boolean;
    timezones: TimezoneOption[];
    previewAgora: string;
    horaServidor: string;
}

function formatClientPreview(
    now: Date,
    tz: string,
    formatoData: string,
    formatoHora: string,
    exibirSiglaFuso: boolean,
    offsetMinutos: number,
): string {
    try {
        const adjusted = new Date(now.getTime() + offsetMinutos * 60_000);
        const parts = new Intl.DateTimeFormat('en-US', {
            timeZone: tz || 'America/Sao_Paulo',
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit',
            hour12: formatoHora === '03:04 PM',
            timeZoneName: 'short',
        }).formatToParts(adjusted);

        const get = (type: string) => parts.find((p) => p.type === type)?.value ?? '';
        const dd = get('day');
        const mm = get('month');
        const yyyy = get('year');
        const hh = get('hour');
        const min = get('minute');
        const sec = get('second');
        const dayPeriod = get('dayPeriod');
        const tzName = get('timeZoneName');

        let dataStr = `${dd}/${mm}/${yyyy}`;
        if (formatoData === '2006-01-02') dataStr = `${yyyy}-${mm}-${dd}`;
        else if (formatoData === '01/02/2006') dataStr = `${mm}/${dd}/${yyyy}`;

        let horaStr = `${hh}:${min}`;
        if (formatoHora === '15:04:05') horaStr = `${hh}:${min}:${sec}`;
        else if (formatoHora === '03:04 PM') horaStr = `${hh}:${min} ${dayPeriod}`.trim();

        let suffix = '';
        if (exibirSiglaFuso) {
            suffix = offsetMinutos === 0 && tzName ? ` (${tzName})` : ` (${tz})`;
        }
        return `${dataStr} ${horaStr}${suffix}`;
    } catch {
        return now.toLocaleString('pt-BR');
    }
}

export default function Configuracoes({ config, temSmtpSenha = false, timezones, previewAgora }: Props) {
    const form = useForm<ConfigSistema>({
        timezone: config?.timezone || 'America/Sao_Paulo',
        formato_data: config?.formato_data || '02/01/2006',
        formato_hora: config?.formato_hora || '15:04',
        exibir_sigla_fuso: config?.exibir_sigla_fuso ?? true,
        offset_minutos_ajuste: config?.offset_minutos_ajuste ?? 0,
    });

    const smtpForm = useForm({
        smtp_ativo: Boolean(config?.smtp_ativo),
        smtp_host: config?.smtp_host || '',
        smtp_port: config?.smtp_port || 587,
        smtp_usuario: config?.smtp_usuario || '',
        smtp_senha: '',
        smtp_criptografia: config?.smtp_criptografia || 'starttls',
        smtp_remetente_email: config?.smtp_remetente_email || '',
        smtp_remetente_nome: config?.smtp_remetente_nome || 'Robô Jurídico',
    });
    const [emailTeste, setEmailTeste] = useState('');
    const [testandoSmtp, setTestandoSmtp] = useState(false);

    const [agora, setAgora] = useState<Date>(() => new Date());

    useEffect(() => {
        const timer = setInterval(() => setAgora(new Date()), 1000);
        return () => clearInterval(timer);
    }, []);

    function handleSave(e: FormEvent) {
        e.preventDefault();
        form.put('/admin/configuracoes');
    }

    function handleSaveSMTP(e: FormEvent) {
        e.preventDefault();
        smtpForm.put('/admin/configuracoes/smtp', {
            preserveScroll: true,
            onSuccess: () => smtpForm.setData('smtp_senha', ''),
        });
    }

    function handleTestSMTP() {
        setTestandoSmtp(true);
        router.post(
            '/admin/configuracoes/testar-smtp',
            { email_destino: emailTeste },
            {
                preserveScroll: true,
                onFinish: () => setTestandoSmtp(false),
            },
        );
    }

    const previewVivo = formatClientPreview(
        agora,
        form.data.timezone,
        form.data.formato_data,
        form.data.formato_hora,
        form.data.exibir_sigla_fuso,
        form.data.offset_minutos_ajuste,
    );

    return (
        <>
            <Head title="Ajustes de Data e Hora — Painel Admin" />

            <AdminLayout
                title="Ajustes de Data, Hora e Fuso Horário"
                subtitle="Configure o horário local do administrador aplicado aos relatórios em PDF, JSON, exportações e laudos."
            >
                <div className="mb-6 grid grid-cols-1 gap-4 md:grid-cols-2">
                    <div className="rounded-2xl border border-indigo-200 bg-indigo-50/70 p-5 shadow-xs">
                        <p className="text-[11px] font-semibold tracking-wide text-indigo-700 uppercase">
                            Prévia em Tempo Real nos Relatórios
                        </p>
                        <p className="mt-1.5 font-mono text-xl font-bold text-indigo-950">{previewVivo}</p>
                        <p className="mt-1 text-xs text-indigo-800">
                            Fuso selecionado: <strong>{form.data.timezone}</strong>
                            {form.data.offset_minutos_ajuste !== 0 &&
                                ` · Ajuste fino: ${form.data.offset_minutos_ajuste > 0 ? '+' : ''}${form.data.offset_minutos_ajuste} min`}
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <p className="text-[11px] font-semibold tracking-wide text-slate-500 uppercase">
                            Horário Salvo Atualmente no Servidor
                        </p>
                        <p className="mt-1.5 font-mono text-lg font-bold text-slate-900">{previewAgora}</p>
                        <p className="mt-1 text-xs text-slate-500">
                            Todos os novos PDFs de processos e validações de laudos passam a usar esta configuração imediatamente ao salvar.
                        </p>
                    </div>
                </div>

                <form
                    onSubmit={handleSave}
                    className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs"
                >
                    <h2 className="text-sm font-semibold text-slate-900">Parâmetros Regionais do Administrador</h2>
                    <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
                        <div className="sm:col-span-2">
                            <label className="block text-xs font-medium text-slate-700">
                                Fuso Horário Local (IANA) *
                            </label>
                            <select
                                value={form.data.timezone}
                                onChange={(e) => form.setData('timezone', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2.5 text-sm"
                            >
                                {timezones.map((tz) => (
                                    <option key={tz.id} value={tz.id}>
                                        {tz.label} ({tz.id})
                                    </option>
                                ))}
                            </select>
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-slate-700">Formato da Data</label>
                            <select
                                value={form.data.formato_data}
                                onChange={(e) => form.setData('formato_data', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                <option value="02/01/2006">Brasileiro — DD/MM/AAAA (06/12/2026)</option>
                                <option value="2006-01-02">ISO — AAAA-MM-DD (2026-12-06)</option>
                                <option value="01/02/2006">Americano — MM/DD/AAAA (12/06/2026)</option>
                            </select>
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-slate-700">Formato da Hora</label>
                            <select
                                value={form.data.formato_hora}
                                onChange={(e) => form.setData('formato_hora', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                <option value="15:04">24 horas — HH:MM (13:45)</option>
                                <option value="15:04:05">24 horas c/ segundos — HH:MM:SS (13:45:09)</option>
                                <option value="03:04 PM">12 horas — AM/PM (01:45 PM)</option>
                            </select>
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-slate-700">
                                Ajuste Fino Manual (minutos)
                            </label>
                            <input
                                type="number"
                                min={-720}
                                max={720}
                                step={1}
                                value={form.data.offset_minutos_ajuste}
                                onChange={(e) =>
                                    form.setData(
                                        'offset_minutos_ajuste',
                                        Math.max(-720, Math.min(720, Number(e.target.value) || 0)),
                                    )
                                }
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                            />
                            <p className="mt-1 text-[11px] text-slate-500">
                                Use 0 para o horário oficial do fuso; ou informe -60 / +60 min para compensação manual (ex.: horário de verão).
                            </p>
                        </div>

                        <div className="flex items-center">
                            <label className="flex items-center gap-2.5 rounded-xl border border-slate-200 bg-slate-50 px-4 py-3 text-xs font-medium text-slate-800">
                                <input
                                    type="checkbox"
                                    checked={form.data.exibir_sigla_fuso}
                                    onChange={(e) => form.setData('exibir_sigla_fuso', e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Exibir sigla do fuso horário nos rodapés e cabeçalhos dos relatórios (ex.: -03 / BRT)
                            </label>
                        </div>
                    </div>

                    <div className="mt-6 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-4">
                        <button
                            type="button"
                            onClick={() =>
                                form.setData({
                                    timezone: 'America/Sao_Paulo',
                                    formato_data: '02/01/2006',
                                    formato_hora: '15:04',
                                    exibir_sigla_fuso: true,
                                    offset_minutos_ajuste: 0,
                                })
                            }
                            className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            Restaurar Padrão Brasília (UTC-03)
                        </button>

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="inline-flex items-center gap-2 rounded-xl bg-slate-900 px-5 py-2.5 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
                        >
                            {form.processing && (
                                <span className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent" />
                            )}
                            <span>{form.processing ? 'Salvando ajustes...' : 'Salvar Ajustes de Data e Hora'}</span>
                        </button>
                    </div>
                </form>

                {/* Servidor SMTP Global do Sistema */}
                <form
                    onSubmit={handleSaveSMTP}
                    className="mt-6 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs"
                >
                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-4">
                        <div>
                            <h2 className="text-sm font-semibold text-slate-900">
                                E-mail / SMTP Padrão do Sistema
                            </h2>
                            <p className="text-xs text-slate-500">
                                Usado em e-mails do sistema (recuperação de senha) e como padrão para alertas de
                                clientes que não configurarem SMTP próprio. Senha cifrada em AES-256-GCM.
                            </p>
                        </div>
                        <label className="flex items-center gap-2 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs font-semibold text-slate-900">
                            <input
                                type="checkbox"
                                checked={smtpForm.data.smtp_ativo}
                                onChange={(e) => smtpForm.setData('smtp_ativo', e.target.checked)}
                                className="rounded border-slate-300"
                            />
                            SMTP Global Ativo
                        </label>
                    </div>

                    {!config?.smtp_ativo && (
                        <div className="mt-4 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-2.5 text-xs text-amber-900">
                            <strong>SMTP Global desativado:</strong> marque a opção{' '}
                            <strong>SMTP Global Ativo</strong> acima e clique em{' '}
                            <strong>Salvar Configurações SMTP</strong> antes de testar o envio real.
                        </div>
                    )}

                    <div className="mt-5 grid grid-cols-1 gap-4 md:grid-cols-4">
                        <div className="md:col-span-2">
                            <label className="block text-xs font-medium text-slate-700">Servidor SMTP (Host)</label>
                            <input
                                type="text"
                                value={smtpForm.data.smtp_host}
                                onChange={(e) => smtpForm.setData('smtp_host', e.target.value)}
                                placeholder="smtp.resend.com ou smtp.office365.com"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-medium text-slate-700">Porta</label>
                            <input
                                type="number"
                                value={smtpForm.data.smtp_port}
                                onChange={(e) => smtpForm.setData('smtp_port', Number(e.target.value) || 587)}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-medium text-slate-700">Criptografia</label>
                            <select
                                value={smtpForm.data.smtp_criptografia}
                                onChange={(e) => {
                                    const val = e.target.value;
                                    const portaAtual = Number(smtpForm.data.smtp_port);
                                    let novaPorta = portaAtual;
                                    if (val === 'tls' && portaAtual === 587) novaPorta = 465;
                                    else if (val === 'starttls' && portaAtual === 465) novaPorta = 587;
                                    smtpForm.setData((prev) => ({
                                        ...prev,
                                        smtp_criptografia: val,
                                        smtp_port: novaPorta,
                                    }));
                                }}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                            >
                                <option value="starttls">STARTTLS (587)</option>
                                <option value="tls">SSL / TLS Direto (465)</option>
                                <option value="none">Sem TLS (Relay Interno)</option>
                            </select>
                        </div>

                        <div className="md:col-span-2">
                            <label className="block text-xs font-medium text-slate-700">Usuário / Login SMTP</label>
                            <input
                                type="text"
                                value={smtpForm.data.smtp_usuario}
                                onChange={(e) => smtpForm.setData('smtp_usuario', e.target.value)}
                                placeholder="resend ou usuario@dominio.com.br"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                        <div className="md:col-span-2">
                            <label className="block text-xs font-medium text-slate-700">
                                Senha / API Key SMTP{' '}
                                {temSmtpSenha && (
                                    <span className="font-normal text-emerald-700">(salva no cofre)</span>
                                )}
                            </label>
                            <input
                                type="password"
                                value={smtpForm.data.smtp_senha}
                                onChange={(e) => smtpForm.setData('smtp_senha', e.target.value)}
                                placeholder={
                                    temSmtpSenha ? 'Deixe vazio para manter a senha atual' : 'Digite a senha SMTP'
                                }
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>

                        <div className="md:col-span-2">
                            <label className="block text-xs font-medium text-slate-700">E-mail do Remetente</label>
                            <input
                                type="email"
                                value={smtpForm.data.smtp_remetente_email}
                                onChange={(e) => smtpForm.setData('smtp_remetente_email', e.target.value)}
                                placeholder="alertas@seudominio.com.br"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                        <div className="md:col-span-2">
                            <label className="block text-xs font-medium text-slate-700">Nome do Remetente</label>
                            <input
                                type="text"
                                value={smtpForm.data.smtp_remetente_nome}
                                onChange={(e) => smtpForm.setData('smtp_remetente_nome', e.target.value)}
                                placeholder="Robô Jurídico"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                        </div>
                    </div>

                    <div className="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-4">
                        <div className="flex flex-wrap items-center gap-2">
                            <input
                                type="email"
                                value={emailTeste}
                                onChange={(e) => setEmailTeste(e.target.value)}
                                placeholder="E-mail para teste (opcional)"
                                className="rounded-xl border border-slate-300 px-3 py-2 text-xs"
                            />
                            <button
                                type="button"
                                disabled={testandoSmtp}
                                onClick={handleTestSMTP}
                                className="rounded-xl border border-indigo-200 bg-indigo-50 px-3.5 py-2 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-50"
                            >
                                {testandoSmtp ? 'Enviando teste...' : 'Testar SMTP do Sistema'}
                            </button>
                        </div>

                        <button
                            type="submit"
                            disabled={smtpForm.processing}
                            className="rounded-xl bg-slate-900 px-5 py-2.5 text-xs font-semibold text-white hover:bg-indigo-700 disabled:opacity-60"
                        >
                            {smtpForm.processing ? 'Salvando SMTP...' : 'Salvar SMTP do Sistema'}
                        </button>
                    </div>
                </form>
            </AdminLayout>
        </>
    );
}
