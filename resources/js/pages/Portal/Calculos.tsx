import { Head, Link, router } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import TableToolbar, { matchesSearch } from '../../components/TableToolbar';
import PortalLayout from '../../layouts/PortalLayout';
import { formatBRL, formatDateBR } from '../../lib/csrf';
import type { CalculoSalvoRecord } from '../../types/calculo';

interface ProcessoOption {
    id: number;
    numero_cnj: string;
    titulo: string;
    tribunal: string;
}

interface Props {
    calculos: CalculoSalvoRecord[];
    processosOpts?: ProcessoOption[];
}

export default function Calculos({ calculos, processosOpts = [] }: Props) {
    const [updatingId, setUpdatingId] = useState<number | null>(null);
    const [linkingId, setLinkingId] = useState<number | null>(null);
    const [search, setSearch] = useState('');
    const [indexadorFilter, setIndexadorFilter] = useState('');

    function handleVincularProcesso(calcId: number, processoId: string) {
        setLinkingId(calcId);
        router.post(
            `/portal/calculos/${calcId}/vincular-processo`,
            { processo_juridico_id: processoId ? Number(processoId) : null },
            { onFinish: () => setLinkingId(null) },
        );
    }

    const indexadorOptions = useMemo(() => {
        const uniq = Array.from(new Set(calculos.map((c) => c.indexador_codigo).filter(Boolean)));
        return uniq.map((i) => ({ value: i, label: i }));
    }, [calculos]);

    const filtered = useMemo(
        () =>
            calculos.filter((c) => {
                if (indexadorFilter && c.indexador_codigo !== indexadorFilter) return false;
                return matchesSearch(search, [
                    c.numero_processo,
                    c.uuid,
                    c.indexador_codigo,
                    c.data_atualizacao,
                    c.total_geral,
                ]);
            }),
        [calculos, search, indexadorFilter],
    );

    function handleAtualizarHoje(id: number) {
        setUpdatingId(id);
        router.post(
            `/portal/calculos/${id}/atualizar`,
            {},
            {
                onFinish: () => setUpdatingId(null),
            },
        );
    }

    return (
        <>
            <Head title="Meus Cálculos Salvos — Portal do Cliente" />

            <PortalLayout
                title="Meus Cálculos Salvos"
                subtitle="Histórico de laudos do escritório com atualização para hoje em 1 clique."
            >
                <div className="mb-4 flex justify-end">
                    <Link
                        href="/portal/calculadora"
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Nova Liquidação Judicial
                    </Link>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                    <TableToolbar
                        search={search}
                        onSearchChange={setSearch}
                        placeholder="Pesquisar processo CNJ, UUID, indexador..."
                        filters={[
                            {
                                key: 'indexador',
                                label: 'Indexador',
                                value: indexadorFilter,
                                onChange: setIndexadorFilter,
                                options: indexadorOptions,
                            },
                        ]}
                        totalCount={calculos.length}
                        filteredCount={filtered.length}
                    />
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                            <thead className="bg-slate-50 text-slate-600">
                                <tr>
                                    <th className="px-4 py-3 font-semibold">Processo / UUID</th>
                                    <th className="px-4 py-3 font-semibold">Data-Base</th>
                                    <th className="px-4 py-3 font-semibold">Indexador</th>
                                    <th className="px-4 py-3 text-right font-semibold">Total Geral</th>
                                    <th className="px-4 py-3 text-right font-semibold">Ações</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {filtered.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            {calculos.length === 0
                                                ? 'Nenhum cálculo salvo ainda. Emita um laudo na Calculadora para vê-lo aqui.'
                                                : 'Nenhum cálculo corresponde aos filtros aplicados.'}
                                        </td>
                                    </tr>
                                ) : (
                                    filtered.map((c) => (
                                        <tr key={c.id}>
                                            <td className="px-4 py-3">
                                                <div className="flex flex-wrap items-center gap-1.5">
                                                    <p className="font-medium text-slate-900">
                                                        {c.processo_cnj || c.numero_processo || 'Sem número CNJ'}
                                                    </p>
                                                    {c.processo_juridico_id && (
                                                        <Link
                                                            href={`/portal/processos/${c.processo_juridico_id}`}
                                                            className="rounded-full bg-indigo-50 px-2 py-0.5 text-[10px] font-semibold text-indigo-700 hover:bg-indigo-100"
                                                        >
                                                            Ver Processo ↗
                                                        </Link>
                                                    )}
                                                </div>
                                                {c.processo_titulo && (
                                                    <p className="text-[11px] text-slate-600">{c.processo_titulo}</p>
                                                )}
                                                <p className="font-mono text-[10px] text-slate-400">
                                                    {c.uuid.slice(0, 13)}...
                                                    {c.criado_em_formatado ? ` · ${c.criado_em_formatado}` : ''}
                                                </p>
                                                {processosOpts.length > 0 && (
                                                    <select
                                                        value={c.processo_juridico_id ? String(c.processo_juridico_id) : ''}
                                                        disabled={linkingId === c.id}
                                                        onChange={(e) => handleVincularProcesso(c.id, e.target.value)}
                                                        className="mt-1.5 max-w-xs rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] text-slate-700"
                                                    >
                                                        <option value="">Sem vínculo com carteira</option>
                                                        {processosOpts.map((p) => (
                                                            <option key={p.id} value={p.id}>
                                                                {p.numero_cnj}
                                                                {p.titulo ? ` — ${p.titulo.slice(0, 28)}` : ''}
                                                            </option>
                                                        ))}
                                                    </select>
                                                )}
                                            </td>
                                            <td className="px-4 py-3 text-slate-600">
                                                {formatDateBR(c.data_atualizacao)}
                                            </td>
                                            <td className="px-4 py-3 font-medium text-slate-700">
                                                {c.indexador_codigo}
                                            </td>
                                            <td className="px-4 py-3 text-right font-semibold text-slate-900">
                                                {formatBRL(c.total_geral)}
                                            </td>
                                            <td className="px-4 py-3 text-right">
                                                <div className="flex flex-wrap justify-end gap-1.5">
                                                    <button
                                                        type="button"
                                                        disabled={updatingId === c.id}
                                                        onClick={() => handleAtualizarHoje(c.id)}
                                                        className="rounded-lg bg-emerald-600 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-emerald-500 disabled:opacity-50"
                                                    >
                                                        {updatingId === c.id
                                                            ? 'Atualizando...'
                                                            : 'Atualizar p/ Hoje'}
                                                    </button>
                                                    <Link
                                                        href={`/laudo/${c.uuid}/imprimir`}
                                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Laudo A4
                                                    </Link>
                                                    <a
                                                        href={`/laudo/${c.uuid}/exportar?formato=xlsx`}
                                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Excel
                                                    </a>
                                                    <Link
                                                        href={`/validar/${c.uuid}`}
                                                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                                    >
                                                        Validar
                                                    </Link>
                                                </div>
                                            </td>
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>
            </PortalLayout>
        </>
    );
}
