import { Head, router, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import TabbedModal from '../../../components/TabbedModal';
import WebAreaNav from '../../../components/WebAreaNav';
import PortalLayout from '../../../layouts/PortalLayout';
import { csrfHeaders, formatDateBR } from '../../../lib/csrf';

interface Feriado {
    data: string;
    descricao: string;
    tipo: string;
}

interface DiaEvolucao {
    data: string;
    dia_semana: string;
    util: boolean;
    dia_contado: number;
    motivo: string;
}

interface PrazoResponse {
    sucesso: boolean;
    rito: string;
    dias_prazo_original: number;
    dias_prazo_efetivo: number;
    data_disponibilizacao: string;
    data_publicacao: string;
    data_inicio_contagem: string;
    data_vencimento_fatal: string;
    fundamentacao_legal: string[];
    memoria_contagem: DiaEvolucao[];
}

interface Props {
    anoAtual: number;
    feriados: Feriado[];
}

function toDatetimeLocalFromBR(brOrIso: string): string {
    const br = (brOrIso || '').trim().match(/^(\d{2})\/(\d{2})\/(\d{4})/);
    if (br) return `${br[3]}-${br[2]}-${br[1]}T18:00`;
    const iso = (brOrIso || '').trim().match(/^(\d{4})-(\d{2})-(\d{2})/);
    if (iso) return `${iso[1]}-${iso[2]}-${iso[3]}T18:00`;
    return `${new Date().toISOString().slice(0, 10)}T18:00`;
}

export default function Prazos({ anoAtual, feriados: feriadosIniciais }: Props) {
    const initialParams =
        typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null;
    const initData = initialParams?.get('data') || new Date().toISOString().slice(0, 10);
    const initDias = Number(initialParams?.get('dias')) || 15;
    const initTrib = initialParams?.get('tribunal') || '';
    const initCnj = initialParams?.get('cnj') || '';
    const initDesc = initialParams?.get('descricao') || '';

    const page = usePage<{
        auth?: { user?: { role?: string } | null };
        portalCliente?: { permite_agenda?: boolean } | null;
    }>();
    const permiteAgenda =
        page.props.portalCliente?.permite_agenda ?? page.props.auth?.user?.role === 'admin';

    const [dataDisp, setDataDisp] = useState(initData);
    const [diasPrazo, setDiasPrazo] = useState(initDias > 0 ? initDias : 15);
    const [rito, setRito] = useState('CPC_UTEIS');
    const [tipoIntimacao, setTipoIntimacao] = useState('DIARIO_ELETRONICO');
    const [prazoEmDobro, setPrazoEmDobro] = useState(false);
    const [suspenderRecesso, setSuspenderRecesso] = useState(true);
    const [tribunal, setTribunal] = useState(initTrib);
    const [feriadosLocaisText, setFeriadosLocaisText] = useState('');
    const [agendaConfirm, setAgendaConfirm] = useState<{
        titulo: string;
        numero_processo: string;
        tribunal: string;
        inicio_em: string;
        descricao: string;
    } | null>(null);

    const [loading, setLoading] = useState(false);
    const [erro, setErro] = useState<string | null>(null);
    const [resultado, setResultado] = useState<PrazoResponse | null>(null);

    const [anoFeriados, setAnoFeriados] = useState(anoAtual);
    const [feriados, setFeriados] = useState<Feriado[]>(feriadosIniciais);
    const [loadingFeriados, setLoadingFeriados] = useState(false);

    async function handleCalcular(e: FormEvent) {
        e.preventDefault();
        setErro(null);
        setLoading(true);
        try {
            const feriadosLocais = feriadosLocaisText
                .split(/[\n,;]+/)
                .map((s) => s.trim())
                .filter(Boolean);

            const res = await fetch('/portal/web/prazos/calcular', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({
                    data_disponibilizacao: dataDisp,
                    dias_prazo: diasPrazo,
                    rito,
                    tipo_intimacao: tipoIntimacao,
                    prazo_em_dobro: prazoEmDobro,
                    suspender_recesso: suspenderRecesso,
                    tribunal,
                    feriados_locais: feriadosLocais,
                }),
            });
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Não foi possível calcular o prazo.');
                return;
            }
            setResultado(data);
        } catch {
            setErro('Erro de comunicação ao calcular prazo.');
        } finally {
            setLoading(false);
        }
    }

    async function handleTrocarAno(novoAno: number) {
        setAnoFeriados(novoAno);
        setLoadingFeriados(true);
        try {
            const res = await fetch(`/portal/web/prazos/feriados?ano=${novoAno}`, {
                headers: csrfHeaders(),
            });
            if (res.ok) {
                const data = await res.json();
                setFeriados(data.feriados ?? []);
            }
        } finally {
            setLoadingFeriados(false);
        }
    }

    return (
        <>
            <Head title="Prazos Processuais & Feriados — Área Web" />

            <PortalLayout
                title="Prazos Processuais Fatais & Feriados Forenses"
                subtitle="Contagem auditável conforme CPC/2015 (Arts. 219, 220 e 224) e CLT (Art. 775) com memória dia a dia."
            >
                <WebAreaNav />

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                    <div className="lg:col-span-8">
                        <form
                            onSubmit={handleCalcular}
                            className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                        >
                            <h2 className="text-sm font-semibold text-slate-900">
                                Parâmetros da Intimação / Prazo
                            </h2>

                            <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Data Disponibilização / Intimação *
                                    </label>
                                    <input
                                        type="date"
                                        required
                                        value={dataDisp}
                                        onChange={(e) => setDataDisp(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Prazo (dias) *
                                    </label>
                                    <input
                                        type="number"
                                        min={1}
                                        max={365}
                                        required
                                        value={diasPrazo}
                                        onChange={(e) => setDiasPrazo(Number(e.target.value))}
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Rito</label>
                                    <select
                                        value={rito}
                                        onChange={(e) => setRito(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="CPC_UTEIS">CPC/2015 — Dias Úteis</option>
                                        <option value="CLT_UTEIS">CLT — Dias Úteis</option>
                                        <option value="CORRIDOS">Dias Corridos (Penal / MS)</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Tipo de Intimação
                                    </label>
                                    <select
                                        value={tipoIntimacao}
                                        onChange={(e) => setTipoIntimacao(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                                    >
                                        <option value="DIARIO_ELETRONICO">Diário Eletrônico (DJe / DJEN)</option>
                                        <option value="DIRETA">Intimação Direta / Mandado</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Tribunal (opcional)
                                    </label>
                                    <input
                                        type="text"
                                        value={tribunal}
                                        onChange={(e) => setTribunal(e.target.value)}
                                        placeholder="Ex: TJSP"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>

                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Feriados Locais (opcional)
                                    </label>
                                    <input
                                        type="text"
                                        value={feriadosLocaisText}
                                        onChange={(e) => setFeriadosLocaisText(e.target.value)}
                                        placeholder="DD/MM/AAAA, DD/MM/AAAA"
                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                            </div>

                            <div className="mt-4 flex flex-wrap items-center gap-5 text-xs text-slate-700">
                                <label className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={suspenderRecesso}
                                        onChange={(e) => setSuspenderRecesso(e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Suspender Recesso Forense (Art. 220 CPC · 20/dez a 20/jan)
                                </label>
                                <label className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={prazoEmDobro}
                                        onChange={(e) => setPrazoEmDobro(e.target.checked)}
                                        className="rounded border-slate-300"
                                    />
                                    Prazo em Dobro (Fazenda / MP / Defensoria)
                                </label>
                            </div>

                            <div className="mt-4">
                                <button
                                    type="submit"
                                    disabled={loading}
                                    className="rounded-xl bg-indigo-600 px-5 py-2.5 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                                >
                                    {loading ? 'Calculando...' : 'Calcular Prazo Fatal'}
                                </button>
                            </div>
                        </form>

                        {erro && (
                            <div
                                role="alert"
                                className="mt-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-900"
                            >
                                {erro}
                            </div>
                        )}

                        {resultado && (
                            <div className="mt-6 space-y-5">
                                <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                                        <p className="text-[11px] text-slate-500">Disponibilização</p>
                                        <p className="mt-1 text-base font-bold text-slate-900">
                                            {resultado.data_disponibilizacao}
                                        </p>
                                    </div>
                                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                                        <p className="text-[11px] text-slate-500">Publicação Legal</p>
                                        <p className="mt-1 text-base font-bold text-slate-900">
                                            {resultado.data_publicacao}
                                        </p>
                                    </div>
                                    <div className="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
                                        <p className="text-[11px] text-slate-500">Início da Contagem</p>
                                        <p className="mt-1 text-base font-bold text-slate-900">
                                            {resultado.data_inicio_contagem}
                                        </p>
                                    </div>
                                    <div className="rounded-2xl border border-emerald-300 bg-emerald-50 p-4 shadow-xs">
                                        <p className="text-[11px] font-semibold text-emerald-800">
                                            Vencimento Fatal ({resultado.dias_prazo_efetivo}d)
                                        </p>
                                        <p className="mt-1 text-lg font-extrabold text-emerald-950">
                                            {resultado.data_vencimento_fatal}
                                        </p>
                                        {permiteAgenda && (
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    setAgendaConfirm({
                                                        titulo: initCnj
                                                            ? `Prazo fatal (${resultado.dias_prazo_efetivo}d) — ${initCnj}`
                                                            : `Prazo fatal (${resultado.dias_prazo_efetivo}d)`,
                                                        numero_processo: initCnj,
                                                        tribunal,
                                                        inicio_em: toDatetimeLocalFromBR(
                                                            resultado.data_vencimento_fatal,
                                                        ),
                                                        descricao: [
                                                            initDesc ? `Ato de origem: ${initDesc}` : '',
                                                            `Disponibilização: ${resultado.data_disponibilizacao}`,
                                                            `Início contagem: ${resultado.data_inicio_contagem}`,
                                                            `Vencimento fatal: ${resultado.data_vencimento_fatal}`,
                                                        ]
                                                            .filter(Boolean)
                                                            .join('\n'),
                                                    })
                                                }
                                                className="mt-2 rounded-lg bg-emerald-700 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-emerald-600"
                                            >
                                                Agendar vencimento...
                                            </button>
                                        )}
                                    </div>
                                </div>

                                <TabbedModal
                                    open={Boolean(agendaConfirm)}
                                    onClose={() => setAgendaConfirm(null)}
                                    title="Confirmar Agendamento de Prazo"
                                    subtitle="Revise os dados calculados antes de criar o compromisso na Agenda."
                                    maxWidthClass="max-w-lg"
                                    submitLabel="Confirmar e Criar Compromisso"
                                    onSubmit={(e) => {
                                        e.preventDefault();
                                        if (!agendaConfirm) return;
                                        router.post(
                                            '/portal/agenda',
                                            {
                                                ...agendaConfirm,
                                                tipo: 'prazo',
                                                origem: 'calculador_prazos',
                                            },
                                            { onSuccess: () => setAgendaConfirm(null) },
                                        );
                                    }}
                                >
                                    {agendaConfirm && (
                                        <div className="space-y-3 text-xs">
                                            <div>
                                                <label className="block font-medium text-slate-700">Título *</label>
                                                <input
                                                    type="text"
                                                    required
                                                    value={agendaConfirm.titulo}
                                                    onChange={(e) =>
                                                        setAgendaConfirm({
                                                            ...agendaConfirm,
                                                            titulo: e.target.value,
                                                        })
                                                    }
                                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2"
                                                />
                                            </div>
                                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                                <div>
                                                    <label className="block font-medium text-slate-700">
                                                        Processo CNJ
                                                    </label>
                                                    <input
                                                        type="text"
                                                        value={agendaConfirm.numero_processo}
                                                        onChange={(e) =>
                                                            setAgendaConfirm({
                                                                ...agendaConfirm,
                                                                numero_processo: e.target.value,
                                                            })
                                                        }
                                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono"
                                                    />
                                                </div>
                                                <div>
                                                    <label className="block font-medium text-slate-700">
                                                        Data e Hora *
                                                    </label>
                                                    <input
                                                        type="datetime-local"
                                                        required
                                                        value={agendaConfirm.inicio_em}
                                                        onChange={(e) =>
                                                            setAgendaConfirm({
                                                                ...agendaConfirm,
                                                                inicio_em: e.target.value,
                                                            })
                                                        }
                                                        className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2"
                                                    />
                                                </div>
                                            </div>
                                            <div>
                                                <label className="block font-medium text-slate-700">
                                                    Observações / Memória
                                                </label>
                                                <textarea
                                                    rows={3}
                                                    value={agendaConfirm.descricao}
                                                    onChange={(e) =>
                                                        setAgendaConfirm({
                                                            ...agendaConfirm,
                                                            descricao: e.target.value,
                                                        })
                                                    }
                                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2"
                                                />
                                            </div>
                                        </div>
                                    )}
                                </TabbedModal>

                                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                    <h3 className="text-xs font-semibold text-slate-900 uppercase">
                                        Fundamentação Legal
                                    </h3>
                                    <ul className="mt-2 list-disc space-y-1 pl-4 text-xs text-slate-600">
                                        {resultado.fundamentacao_legal.map((f, i) => (
                                            <li key={i}>{f}</li>
                                        ))}
                                    </ul>
                                </div>

                                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                    <h3 className="text-sm font-semibold text-slate-900">
                                        Memória de Contagem Dia a Dia
                                    </h3>
                                    <div className="mt-3 max-h-96 overflow-y-auto">
                                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                                            <thead className="bg-slate-50 text-slate-600">
                                                <tr>
                                                    <th className="px-3 py-2 font-semibold">Data</th>
                                                    <th className="px-3 py-2 font-semibold">Dia</th>
                                                    <th className="px-3 py-2 font-semibold">Contagem</th>
                                                    <th className="px-3 py-2 font-semibold">Motivo</th>
                                                </tr>
                                            </thead>
                                            <tbody className="divide-y divide-slate-100">
                                                {resultado.memoria_contagem.map((d, i) => (
                                                    <tr key={i} className={d.util ? '' : 'bg-slate-50/70 text-slate-400'}>
                                                        <td className="px-3 py-2 font-mono">{d.data}</td>
                                                        <td className="px-3 py-2">{d.dia_semana}</td>
                                                        <td className="px-3 py-2 font-semibold">
                                                            {d.dia_contado > 0 ? `${d.dia_contado}º` : '—'}
                                                        </td>
                                                        <td className="px-3 py-2">{d.motivo}</td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                </div>
                            </div>
                        )}
                    </div>

                    {/* Calendário de Feriados Forenses */}
                    <aside className="lg:col-span-4">
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <div className="flex items-center justify-between gap-2">
                                <h2 className="text-sm font-semibold text-slate-900">
                                    Feriados Forenses ({anoFeriados})
                                </h2>
                                <select
                                    value={anoFeriados}
                                    onChange={(e) => handleTrocarAno(Number(e.target.value))}
                                    className="rounded-lg border border-slate-300 bg-white px-2.5 py-1 text-xs"
                                >
                                    {[anoAtual - 1, anoAtual, anoAtual + 1, anoAtual + 2].map((a) => (
                                        <option key={a} value={a}>
                                            {a}
                                        </option>
                                    ))}
                                </select>
                            </div>

                            {loadingFeriados ? (
                                <p className="mt-4 text-xs text-slate-500">Carregando feriados...</p>
                            ) : (
                                <ul className="mt-3 max-h-[540px] space-y-2 overflow-y-auto pr-1 text-xs">
                                    {feriados.map((f, i) => (
                                        <li
                                            key={i}
                                            className="rounded-xl border border-slate-100 bg-slate-50 px-3 py-2"
                                        >
                                            <div className="flex items-center justify-between gap-2">
                                                <span className="font-mono font-semibold text-slate-900">
                                                    {formatDateBR(f.data)}
                                                </span>
                                                <span
                                                    className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                        f.tipo === 'NACIONAL'
                                                            ? 'bg-emerald-100 text-emerald-800'
                                                            : 'bg-indigo-100 text-indigo-800'
                                                    }`}
                                                >
                                                    {f.tipo}
                                                </span>
                                            </div>
                                            <p className="mt-0.5 text-[11px] text-slate-600">{f.descricao}</p>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </div>
                    </aside>
                </div>
            </PortalLayout>
        </>
    );
}
