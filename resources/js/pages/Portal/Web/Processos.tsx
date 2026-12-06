import { Head } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import WebAreaNav from '../../../components/WebAreaNav';
import PortalLayout from '../../../layouts/PortalLayout';
import { csrfHeaders } from '../../../lib/csrf';

interface Cota {
    usado_mes: number;
    limite_mensal: number;
    restante: number;
    reinicia_em: string;
}

interface CNJResult {
    ok: boolean;
    numero: string;
    numero_digitos: string;
    valido: boolean;
    tribunal?: string;
    segmento?: string;
    ano?: number;
    origem_codigo?: number;
}

interface ExisteResult {
    ok: boolean;
    numero: string;
    existe: boolean;
    fonte: string;
}

interface Parte {
    nome: string;
    polo: string;
    advogados?: { nome: string; oab: string }[];
}

interface Movimentacao {
    data_formatada: string;
    tipo: string;
    descricao: string;
    complemento?: string;
    orgao?: string;
    fonte?: string;
    link?: string;
}

interface Publicacao {
    id: string;
    data_formatada: string;
    tipo_comunicacao: string;
    orgao: string;
    texto: string;
    link?: string;
}

interface ProcessoDetalhado {
    numero: string;
    titulo: string;
    tribunal: string;
    segmento: string;
    grau: string;
    classe: string;
    assunto: string;
    orgao_julgador: string;
    comarca: string;
    link?: string;
    valor_causa_formatado?: string;
    data_ajuizamento_formatada?: string;
    data_ultima_movimentacao_formatada?: string;
    polos: {
        ativo: Parte[];
        passivo: Parte[];
        terceiros: Parte[];
    };
    advogados: { nome: string; oab: string }[];
    movimentacoes: Movimentacao[];
    publicacoes: Publicacao[];
    fontes: string[];
}

interface Props {
    cota: Cota;
}

export default function Processos({ cota: cotaInicial }: Props) {
    const [cota, setCota] = useState<Cota>(cotaInicial);
    const [numero, setNumero] = useState('');
    const [modo, setModo] = useState<'completo' | 'rapido'>('completo');
    const [comPublicacoes, setComPublicacoes] = useState(true);
    const [loading, setLoading] = useState<'cnj' | 'existe' | 'consultar' | null>(null);
    const [erro, setErro] = useState<string | null>(null);

    const [cnjResp, setCnjResp] = useState<CNJResult | null>(null);
    const [existeResp, setExisteResp] = useState<ExisteResult | null>(null);
    const [procResp, setProcResp] = useState<{
        consultado_em: string;
        tempo_ms: number;
        avisos?: string[];
        processo: ProcessoDetalhado;
    } | null>(null);

    function syncCota(res: Response) {
        const lim = Number(res.headers.get('X-Cota-Limite'));
        const usada = Number(res.headers.get('X-Cota-Usada'));
        const rest = Number(res.headers.get('X-Cota-Restante'));
        if (!Number.isNaN(lim) && lim > 0 && !Number.isNaN(usada) && !Number.isNaN(rest)) {
            setCota((prev) => ({ ...prev, limite_mensal: lim, usado_mes: usada, restante: rest }));
        }
    }

    async function handleValidarCNJ() {
        setErro(null);
        setLoading('cnj');
        try {
            const res = await fetch('/portal/web/processos/validar-cnj', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero }),
            });
            syncCota(res);
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Falha ao validar CNJ.');
                return;
            }
            setCnjResp(data);
        } catch {
            setErro('Erro de comunicação ao validar CNJ.');
        } finally {
            setLoading(null);
        }
    }

    async function handleExiste() {
        setErro(null);
        setLoading('existe');
        try {
            const res = await fetch('/portal/web/processos/existe', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero }),
            });
            syncCota(res);
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Falha ao verificar existência.');
                return;
            }
            setExisteResp(data);
        } catch {
            setErro('Erro de comunicação ao verificar existência.');
        } finally {
            setLoading(null);
        }
    }

    async function handleConsultar(e: FormEvent) {
        e.preventDefault();
        setErro(null);
        setLoading('consultar');
        try {
            const res = await fetch('/portal/web/processos/consultar', {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify({ numero, modo, publicacoes: comPublicacoes }),
            });
            syncCota(res);
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Não foi possível consultar o processo.');
                setProcResp(null);
                return;
            }
            setProcResp(data);
        } catch {
            setErro('Erro de comunicação ao consultar processo.');
        } finally {
            setLoading(null);
        }
    }

    const proc = procResp?.processo;

    return (
        <>
            <Head title="Processos & CNJ — Área Web" />

            <PortalLayout
                title="Consulta de Processos & Validador CNJ"
                subtitle={`Pesquisa unificada no DataJud (CNJ) e DJEN · Cota restante: ${cota.restante.toLocaleString('pt-BR')} / ${cota.limite_mensal.toLocaleString('pt-BR')}`}
            >
                <WebAreaNav />

                <form
                    onSubmit={handleConsultar}
                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                >
                    <div className="grid grid-cols-1 gap-4 md:grid-cols-12">
                        <div className="md:col-span-6">
                            <label className="block text-xs font-medium text-slate-700">
                                Número do Processo (padrão CNJ)
                            </label>
                            <input
                                type="text"
                                required
                                value={numero}
                                onChange={(e) => setNumero(e.target.value)}
                                placeholder="0000001-23.2024.8.26.0100"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 font-mono text-sm"
                            />
                        </div>

                        <div className="md:col-span-3">
                            <label className="block text-xs font-medium text-slate-700">Modo de Consulta</label>
                            <select
                                value={modo}
                                onChange={(e) => setModo(e.target.value as 'completo' | 'rapido')}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2.5 text-sm"
                            >
                                <option value="completo">Completo (DataJud + DJEN)</option>
                                <option value="rapido">Rápido (capa e andamentos)</option>
                            </select>
                        </div>

                        <div className="flex items-end md:col-span-3">
                            <label className="flex items-center gap-2 pb-2.5 text-xs text-slate-700">
                                <input
                                    type="checkbox"
                                    checked={comPublicacoes}
                                    onChange={(e) => setComPublicacoes(e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Incluir publicações do DJEN
                            </label>
                        </div>
                    </div>

                    <div className="mt-4 flex flex-wrap items-center gap-2">
                        <button
                            type="submit"
                            disabled={loading !== null || !numero.trim()}
                            className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                        >
                            {loading === 'consultar' ? 'Consultando...' : 'Consultar Processo (-1 cota)'}
                        </button>
                        <button
                            type="button"
                            onClick={handleValidarCNJ}
                            disabled={loading !== null || !numero.trim()}
                            className="rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                        >
                            {loading === 'cnj' ? 'Validando...' : 'Validar CNJ (Grátis)'}
                        </button>
                        <button
                            type="button"
                            onClick={handleExiste}
                            disabled={loading !== null || !numero.trim()}
                            className="rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                        >
                            {loading === 'existe' ? 'Verificando...' : 'Verificar Existência (Grátis)'}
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

                {/* Resultado Validação CNJ */}
                {cnjResp && (
                    <div className="mt-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <div className="flex items-center justify-between">
                            <h2 className="text-sm font-semibold text-slate-900">Validação Estrutural CNJ</h2>
                            <span
                                className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                                    cnjResp.valido
                                        ? 'bg-emerald-100 text-emerald-800'
                                        : 'bg-rose-100 text-rose-800'
                                }`}
                            >
                                {cnjResp.valido ? 'CNJ Válido' : 'Dígito / Formato Inválido'}
                            </span>
                        </div>
                        <div className="mt-3 grid grid-cols-2 gap-3 text-xs sm:grid-cols-5">
                            <div>
                                <p className="text-slate-400">Formatado</p>
                                <p className="font-mono font-semibold text-slate-900">{cnjResp.numero || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Tribunal</p>
                                <p className="font-semibold text-slate-900">{cnjResp.tribunal || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Segmento</p>
                                <p className="font-semibold text-slate-900">{cnjResp.segmento || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Ano</p>
                                <p className="font-semibold text-slate-900">{cnjResp.ano || '—'}</p>
                            </div>
                            <div>
                                <p className="text-slate-400">Código Origem</p>
                                <p className="font-semibold text-slate-900">{cnjResp.origem_codigo ?? '—'}</p>
                            </div>
                        </div>
                    </div>
                )}

                {/* Resultado Existência */}
                {existeResp && (
                    <div className="mt-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <div className="flex items-center justify-between text-xs">
                            <div>
                                <p className="font-semibold text-slate-900">
                                    Existência de <span className="font-mono">{existeResp.numero}</span>
                                </p>
                                <p className="text-slate-500">Fonte consultada: {existeResp.fonte || 'CNJ'}</p>
                            </div>
                            <span
                                className={`rounded-full px-3 py-1 font-semibold ${
                                    existeResp.existe
                                        ? 'bg-emerald-100 text-emerald-800'
                                        : 'bg-amber-100 text-amber-800'
                                }`}
                            >
                                {existeResp.existe ? 'Encontrado nas bases públicas' : 'Não encontrado'}
                            </span>
                        </div>
                    </div>
                )}

                {/* Resultado Processo Detalhado */}
                {proc && (
                    <div className="mt-6 space-y-5">
                        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                            <div className="flex flex-wrap items-start justify-between gap-4">
                                <div>
                                    <div className="flex flex-wrap items-center gap-2">
                                        <span className="rounded-full bg-indigo-100 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-800">
                                            {proc.tribunal} {proc.grau ? `· ${proc.grau}` : ''}
                                        </span>
                                        {proc.fontes?.map((f) => (
                                            <span
                                                key={f}
                                                className="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-medium text-slate-600 uppercase"
                                            >
                                                {f}
                                            </span>
                                        ))}
                                    </div>
                                    <h2 className="mt-2 font-mono text-lg font-bold text-slate-900">
                                        {proc.numero}
                                    </h2>
                                    {proc.titulo && <p className="text-sm text-slate-600">{proc.titulo}</p>}
                                </div>
                                <div className="text-right text-xs text-slate-500">
                                    <p>Tempo de consulta: {procResp?.tempo_ms} ms</p>
                                    {proc.link && (
                                        <a
                                            href={proc.link}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="mt-1 inline-block font-semibold text-indigo-600 hover:underline"
                                        >
                                            Abrir no tribunal ↗
                                        </a>
                                    )}
                                </div>
                            </div>

                            <div className="mt-4 grid grid-cols-2 gap-4 border-t border-slate-100 pt-4 text-xs sm:grid-cols-4">
                                <div>
                                    <p className="text-slate-400">Classe</p>
                                    <p className="font-medium text-slate-900">{proc.classe || '—'}</p>
                                </div>
                                <div>
                                    <p className="text-slate-400">Assunto</p>
                                    <p className="font-medium text-slate-900">{proc.assunto || '—'}</p>
                                </div>
                                <div>
                                    <p className="text-slate-400">Órgão Julgador / Comarca</p>
                                    <p className="font-medium text-slate-900">
                                        {proc.orgao_julgador || '—'} {proc.comarca ? `(${proc.comarca})` : ''}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-slate-400">Valor da Causa / Ajuizamento</p>
                                    <p className="font-medium text-slate-900">
                                        {proc.valor_causa_formatado || '—'} ·{' '}
                                        {proc.data_ajuizamento_formatada || '—'}
                                    </p>
                                </div>
                            </div>
                        </div>

                        {/* Polos e Advogados */}
                        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
                                    Polo Ativo ({proc.polos?.ativo?.length ?? 0})
                                </h3>
                                <ul className="mt-3 space-y-2 text-xs">
                                    {(proc.polos?.ativo ?? []).length === 0 ? (
                                        <li className="text-slate-400">Não informado nas bases públicas.</li>
                                    ) : (
                                        proc.polos.ativo.map((p, idx) => (
                                            <li key={idx} className="rounded-lg bg-slate-50 p-2.5">
                                                <p className="font-semibold text-slate-900">{p.nome}</p>
                                            </li>
                                        ))
                                    )}
                                </ul>
                            </div>
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
                                    Polo Passivo ({proc.polos?.passivo?.length ?? 0})
                                </h3>
                                <ul className="mt-3 space-y-2 text-xs">
                                    {(proc.polos?.passivo ?? []).length === 0 ? (
                                        <li className="text-slate-400">Não informado nas bases públicas.</li>
                                    ) : (
                                        proc.polos.passivo.map((p, idx) => (
                                            <li key={idx} className="rounded-lg bg-slate-50 p-2.5">
                                                <p className="font-semibold text-slate-900">{p.nome}</p>
                                            </li>
                                        ))
                                    )}
                                </ul>
                            </div>
                        </div>

                        {/* Movimentações */}
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                            <h3 className="text-sm font-semibold text-slate-900">
                                Movimentações ({proc.movimentacoes?.length ?? 0})
                            </h3>
                            <div className="mt-3 max-h-96 space-y-2 overflow-y-auto pr-1">
                                {(proc.movimentacoes ?? []).map((m, idx) => (
                                    <div
                                        key={idx}
                                        className="rounded-xl border border-slate-100 bg-slate-50 p-3 text-xs"
                                    >
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <span className="font-semibold text-slate-900">
                                                {m.data_formatada} · {m.descricao}
                                            </span>
                                            <span className="rounded-full bg-white px-2 py-0.5 text-[10px] font-medium text-slate-600 uppercase">
                                                {m.tipo} {m.fonte ? `(${m.fonte})` : ''}
                                            </span>
                                        </div>
                                        {m.complemento && (
                                            <p className="mt-1 whitespace-pre-wrap text-slate-600">
                                                {m.complemento}
                                            </p>
                                        )}
                                    </div>
                                ))}
                            </div>
                        </div>

                        {/* Publicações DJEN */}
                        {(proc.publicacoes?.length ?? 0) > 0 && (
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                                <h3 className="text-sm font-semibold text-slate-900">
                                    Publicações no DJEN ({proc.publicacoes.length})
                                </h3>
                                <div className="mt-3 space-y-3">
                                    {proc.publicacoes.map((pub, idx) => (
                                        <div
                                            key={pub.id || idx}
                                            className="rounded-xl border border-indigo-100 bg-indigo-50/40 p-4 text-xs"
                                        >
                                            <div className="flex flex-wrap items-center justify-between gap-2 font-semibold text-slate-900">
                                                <span>
                                                    {pub.data_formatada} · {pub.tipo_comunicacao}
                                                </span>
                                                <span className="text-slate-500">{pub.orgao}</span>
                                            </div>
                                            <p className="mt-2 whitespace-pre-wrap leading-relaxed text-slate-700">
                                                {pub.texto}
                                            </p>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        )}
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
