import { Head } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import WebAreaNav from '../../../components/WebAreaNav';
import PortalLayout from '../../../layouts/PortalLayout';
import { csrfHeaders } from '../../../lib/csrf';

const UFS = [
    'AC', 'AL', 'AM', 'AP', 'BA', 'CE', 'DF', 'ES', 'GO', 'MA', 'MG', 'MS', 'MT',
    'PA', 'PB', 'PE', 'PI', 'PR', 'RJ', 'RN', 'RO', 'RR', 'RS', 'SC', 'SE', 'SP', 'TO',
];

interface Cota {
    usado_mes: number;
    limite_mensal: number;
    restante: number;
    reinicia_em: string;
}

interface ResumoProcesso {
    numero: string;
    titulo: string;
    tribunal: string;
    classe: string;
    orgao_julgador: string;
    data_ultima_movimentacao_formatada: string;
    publicacoes: number;
}

interface Publicacao {
    id: string;
    data_formatada: string;
    tipo_comunicacao: string;
    orgao: string;
    numero_processo: string;
    classe: string;
    texto: string;
    link?: string;
}

interface Props {
    cota: Cota;
}

export default function OAB({ cota: cotaInicial }: Props) {
    const [cota, setCota] = useState<Cota>(cotaInicial);
    const [aba, setAba] = useState<'processos' | 'publicacoes'>('processos');
    const [uf, setUf] = useState('SP');
    const [numero, setNumero] = useState('');
    const [dias, setDias] = useState(30);
    const [tribunal, setTribunal] = useState('');
    const [paginas, setPaginas] = useState(1);
    const [loading, setLoading] = useState(false);
    const [erro, setErro] = useState<string | null>(null);

    const [processosResp, setProcessosResp] = useState<{
        oab: string;
        total: number;
        processos: ResumoProcesso[];
    } | null>(null);

    const [pubsResp, setPubsResp] = useState<{
        oab: string;
        inicio: string;
        fim: string;
        total: number;
        publicacoes: Publicacao[];
    } | null>(null);

    function syncCota(res: Response) {
        const lim = Number(res.headers.get('X-Cota-Limite'));
        const usada = Number(res.headers.get('X-Cota-Usada'));
        const rest = Number(res.headers.get('X-Cota-Restante'));
        if (!Number.isNaN(lim) && lim > 0 && !Number.isNaN(usada) && !Number.isNaN(rest)) {
            setCota((prev) => ({ ...prev, limite_mensal: lim, usado_mes: usada, restante: rest }));
        }
    }

    async function handleBuscar(e: FormEvent) {
        e.preventDefault();
        setErro(null);
        setLoading(true);
        try {
            const url =
                aba === 'processos' ? '/portal/web/oab/processos' : '/portal/web/oab/publicacoes';
            const payload =
                aba === 'processos'
                    ? { uf, numero, dias, tribunal }
                    : { uf, numero, dias: Math.min(90, dias), paginas };

            const res = await fetch(url, {
                method: 'POST',
                headers: csrfHeaders({ 'Content-Type': 'application/json' }),
                body: JSON.stringify(payload),
            });
            syncCota(res);
            const data = await res.json();
            if (!res.ok) {
                setErro(data?.erro?.mensagem || 'Não foi possível concluir a busca por OAB.');
                return;
            }
            if (aba === 'processos') {
                setProcessosResp(data);
            } else {
                setPubsResp(data);
            }
        } catch {
            setErro('Erro de comunicação ao consultar a base do DJEN.');
        } finally {
            setLoading(false);
        }
    }

    return (
        <>
            <Head title="OAB & Publicações DJEN — Área Web" />

            <PortalLayout
                title="Consulta por OAB & Publicações DJEN"
                subtitle={`Localize processos e intimações por inscrição OAB · Cota restante: ${cota.restante.toLocaleString('pt-BR')} / ${cota.limite_mensal.toLocaleString('pt-BR')}`}
            >
                <WebAreaNav />

                <div className="mb-4 flex gap-2">
                    <button
                        type="button"
                        onClick={() => setAba('processos')}
                        className={`rounded-xl px-4 py-2 text-xs font-semibold ${
                            aba === 'processos'
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        }`}
                    >
                        Processos por OAB (-1 cota)
                    </button>
                    <button
                        type="button"
                        onClick={() => {
                            setAba('publicacoes');
                            if (dias > 90) setDias(7);
                        }}
                        className={`rounded-xl px-4 py-2 text-xs font-semibold ${
                            aba === 'publicacoes'
                                ? 'bg-slate-900 text-white'
                                : 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
                        }`}
                    >
                        Publicações / Intimações DJEN (-1 cota)
                    </button>
                </div>

                <form
                    onSubmit={handleBuscar}
                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                >
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
                        <div>
                            <label className="block text-xs font-medium text-slate-700">UF da OAB</label>
                            <select
                                value={uf}
                                onChange={(e) => setUf(e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
                            >
                                {UFS.map((sigla) => (
                                    <option key={sigla} value={sigla}>
                                        {sigla}
                                    </option>
                                ))}
                            </select>
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-slate-700">Número OAB *</label>
                            <input
                                type="text"
                                required
                                value={numero}
                                onChange={(e) => setNumero(e.target.value)}
                                placeholder="Ex: 123456"
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                            />
                        </div>

                        <div>
                            <label className="block text-xs font-medium text-slate-700">
                                Período (dias {aba === 'processos' ? '1–365' : '1–90'})
                            </label>
                            <input
                                type="number"
                                min={1}
                                max={aba === 'processos' ? 365 : 90}
                                value={dias}
                                onChange={(e) => setDias(Number(e.target.value))}
                                className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                            />
                        </div>

                        {aba === 'processos' ? (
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
                        ) : (
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Páginas (1–20)
                                </label>
                                <input
                                    type="number"
                                    min={1}
                                    max={20}
                                    value={paginas}
                                    onChange={(e) => setPaginas(Number(e.target.value))}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                        )}

                        <div className="flex items-end">
                            <button
                                type="submit"
                                disabled={loading || !numero.trim()}
                                className="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-50"
                            >
                                {loading ? 'Buscando...' : 'Pesquisar (-1 cota)'}
                            </button>
                        </div>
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

                {aba === 'processos' && processosResp && (
                    <div className="mt-6 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
                        <div className="flex items-center justify-between">
                            <h2 className="text-sm font-semibold text-slate-900">
                                {processosResp.oab} — {processosResp.total} processo(s) encontrado(s)
                            </h2>
                        </div>
                        {processosResp.processos.length === 0 ? (
                            <p className="mt-3 text-xs text-slate-500">
                                Nenhum processo encontrado no período informado.
                            </p>
                        ) : (
                            <div className="mt-3 overflow-x-auto">
                                <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                                    <thead className="bg-slate-50 text-slate-600">
                                        <tr>
                                            <th className="px-3 py-2 font-semibold">Processo CNJ</th>
                                            <th className="px-3 py-2 font-semibold">Tribunal / Órgão</th>
                                            <th className="px-3 py-2 font-semibold">Classe</th>
                                            <th className="px-3 py-2 font-semibold">Última Mov.</th>
                                            <th className="px-3 py-2 font-semibold">Pubs</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-slate-100">
                                        {processosResp.processos.map((p) => (
                                            <tr key={p.numero}>
                                                <td className="px-3 py-2.5 font-mono font-semibold text-slate-900">
                                                    {p.numero}
                                                </td>
                                                <td className="px-3 py-2.5 text-slate-700">
                                                    <span className="font-semibold">{p.tribunal}</span>{' '}
                                                    {p.orgao_julgador ? `· ${p.orgao_julgador}` : ''}
                                                </td>
                                                <td className="px-3 py-2.5 text-slate-600">{p.classe || '—'}</td>
                                                <td className="px-3 py-2.5 text-slate-600">
                                                    {p.data_ultima_movimentacao_formatada || '—'}
                                                </td>
                                                <td className="px-3 py-2.5 font-semibold text-indigo-700">
                                                    {p.publicacoes}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </div>
                )}

                {aba === 'publicacoes' && pubsResp && (
                    <div className="mt-6 space-y-3">
                        <div className="rounded-2xl border border-slate-200 bg-white px-5 py-3 text-xs text-slate-700 shadow-xs">
                            <strong>{pubsResp.oab}</strong> · Período {pubsResp.inicio} a {pubsResp.fim} ·{' '}
                            <strong>{pubsResp.total} publicação(ões)</strong>
                        </div>
                        {pubsResp.publicacoes.length === 0 ? (
                            <div className="rounded-2xl border border-slate-200 bg-white p-5 text-xs text-slate-500">
                                Nenhuma publicação encontrada neste intervalo.
                            </div>
                        ) : (
                            pubsResp.publicacoes.map((pub, idx) => (
                                <div
                                    key={pub.id || idx}
                                    className="rounded-2xl border border-slate-200 bg-white p-5 text-xs shadow-xs"
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <div>
                                            <span className="font-mono font-bold text-slate-900">
                                                {pub.numero_processo}
                                            </span>
                                            <span className="ml-2 rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800">
                                                {pub.tipo_comunicacao || 'Publicação'}
                                            </span>
                                        </div>
                                        <span className="text-slate-500">
                                            {pub.data_formatada} · {pub.orgao}
                                        </span>
                                    </div>
                                    <p className="mt-2 whitespace-pre-wrap leading-relaxed text-slate-700">
                                        {pub.texto}
                                    </p>
                                </div>
                            ))
                        )}
                    </div>
                )}
            </PortalLayout>
        </>
    );
}
