import { Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import PortalLayout from '../../layouts/PortalLayout';
import { formatBRL, formatDateBR } from '../../lib/csrf';
import type { CalculoSalvoRecord } from '../../types/calculo';

interface Props {
    calculos: CalculoSalvoRecord[];
}

export default function Calculos({ calculos }: Props) {
    const [updatingId, setUpdatingId] = useState<number | null>(null);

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
                        href="/calculadora"
                        className="rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                    >
                        + Nova Liquidação Judicial
                    </Link>
                </div>

                <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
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
                                {calculos.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                                            Nenhum cálculo salvo ainda. Emita um laudo na Calculadora para vê-lo aqui.
                                        </td>
                                    </tr>
                                ) : (
                                    calculos.map((c) => (
                                        <tr key={c.id}>
                                            <td className="px-4 py-3">
                                                <p className="font-medium text-slate-900">
                                                    {c.numero_processo || 'Sem número CNJ'}
                                                </p>
                                                <p className="font-mono text-[10px] text-slate-400">
                                                    {c.uuid.slice(0, 13)}...
                                                </p>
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
