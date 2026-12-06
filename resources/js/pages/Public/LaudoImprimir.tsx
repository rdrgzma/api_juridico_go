import { Head, Link } from '@inertiajs/react';
import { formatBRL, formatDateBR } from '../../lib/csrf';
import type { CalculoJudicialResponse, CalculoSalvoRecord } from '../../types/calculo';

interface Props {
    calculo: CalculoSalvoRecord;
    urlValidacao: string;
    qrCodeDataUri: string;
    resultado: CalculoJudicialResponse;
    dataEmissaoFormatada?: string;
}

export default function LaudoImprimir({ calculo, urlValidacao, qrCodeDataUri, resultado, dataEmissaoFormatada }: Props) {
    const itens = resultado?.itens_liquidados ?? resultado?.itens ?? [];
    const resumo = resultado?.resumo;

    return (
        <>
            <Head title={`Laudo Pericial ${calculo.uuid.slice(0, 8)}`} />

            <div className="min-h-screen bg-slate-100 py-8 print:bg-white print:py-0">
                {/* Barra de Ações (oculta na impressão) */}
                <div className="no-print mx-auto mb-6 flex max-w-4xl flex-wrap items-center justify-between gap-3 px-4">
                    <Link
                        href="/calculadora"
                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                    >
                        ← Voltar para Calculadora
                    </Link>

                    <div className="flex flex-wrap items-center gap-2">
                        <a
                            href={`/laudo/${calculo.uuid}/exportar?formato=xlsx`}
                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            Exportar Excel (.xlsx)
                        </a>
                        <a
                            href={`/laudo/${calculo.uuid}/exportar?formato=csv`}
                            className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            CSV
                        </a>
                        <Link
                            href={`/validar/${calculo.uuid}`}
                            className="rounded-lg border border-emerald-300 bg-emerald-50 px-3 py-2 text-xs font-medium text-emerald-800 hover:bg-emerald-100"
                        >
                            Selo de Autenticidade
                        </Link>
                        <button
                            type="button"
                            onClick={() => window.print()}
                            className="rounded-lg bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                        >
                            Imprimir / Salvar PDF (A4)
                        </button>
                    </div>
                </div>

                {/* Folha A4 do Laudo */}
                <article className="mx-auto max-w-4xl rounded-2xl border border-slate-200 bg-white p-8 shadow-sm print:max-w-none print:rounded-none print:border-0 print:p-0 print:shadow-none">
                    <header className="flex items-start justify-between gap-6 border-b-2 border-slate-900 pb-6">
                        <div>
                            <p className="text-xs font-semibold tracking-widest text-slate-500 uppercase">
                                Memória Discriminada de Cálculo Judicial
                            </p>
                            <h1 className="mt-1 text-2xl font-bold tracking-tight text-slate-900">
                                Laudo Pericial de Atualização Monetária
                            </h1>
                            <div className="mt-3 space-y-1 text-xs text-slate-600">
                                {calculo.numero_processo && (
                                    <p>
                                        <span className="font-semibold text-slate-900">Processo CNJ:</span>{' '}
                                        {calculo.numero_processo}
                                    </p>
                                )}
                                <p>
                                    <span className="font-semibold text-slate-900">Data-Base de Atualização:</span>{' '}
                                    {formatDateBR(calculo.data_atualizacao)}
                                </p>
                                {dataEmissaoFormatada && (
                                    <p>
                                        <span className="font-semibold text-slate-900">Emitido em:</span>{' '}
                                        {dataEmissaoFormatada}
                                    </p>
                                )}
                                <p>
                                    <span className="font-semibold text-slate-900">Indexador Oficial:</span>{' '}
                                    {calculo.indexador_codigo}{' '}
                                    {resumo?.indexador_nome ? `(${resumo.indexador_nome})` : ''}
                                </p>
                                {calculo.lead_nome && (
                                    <p>
                                        <span className="font-semibold text-slate-900">Responsável / Solicitante:</span>{' '}
                                        {calculo.lead_nome}
                                        {calculo.lead_oab ? ` — ${calculo.lead_oab}` : ''}
                                    </p>
                                )}
                            </div>
                        </div>

                        <div className="flex shrink-0 flex-col items-center rounded-xl border border-slate-200 bg-slate-50 p-3 text-center">
                            <img
                                src={qrCodeDataUri}
                                alt="QR Code de Autenticidade Digital"
                                className="h-28 w-28"
                            />
                            <span className="mt-1 text-[10px] font-semibold tracking-wide text-slate-600 uppercase">
                                Autenticidade Digital
                            </span>
                            <span className="font-mono text-[9px] text-slate-500">
                                {calculo.uuid.slice(0, 13)}
                            </span>
                        </div>
                    </header>

                    {/* Quadro Resumo */}
                    {resumo && (
                        <section className="mt-6">
                            <h2 className="text-xs font-bold tracking-wider text-slate-700 uppercase">
                                1. Resumo Consolidado da Liquidação
                            </h2>
                            <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4">
                                <div className="rounded-lg border border-slate-200 p-3">
                                    <p className="text-[11px] text-slate-500">Principal Original</p>
                                    <p className="mt-1 text-sm font-semibold text-slate-900">
                                        {formatBRL(resumo.total_principal_original)}
                                    </p>
                                </div>
                                <div className="rounded-lg border border-slate-200 p-3">
                                    <p className="text-[11px] text-slate-500">Principal Corrigido</p>
                                    <p className="mt-1 text-sm font-semibold text-slate-900">
                                        {formatBRL(resumo.total_principal_corrigido)}
                                    </p>
                                </div>
                                <div className="rounded-lg border border-slate-200 p-3">
                                    <p className="text-[11px] text-slate-500">Juros Acumulados</p>
                                    <p className="mt-1 text-sm font-semibold text-slate-900">
                                        {formatBRL(resumo.total_juros)}
                                    </p>
                                </div>
                                <div className="rounded-lg border border-slate-900 bg-slate-900 p-3 text-white">
                                    <p className="text-[11px] text-slate-300">Total Geral Devido</p>
                                    <p className="mt-1 text-base font-bold">
                                        {formatBRL(resumo.total_geral_devido)}
                                    </p>
                                </div>
                            </div>

                            <div className="mt-3 grid grid-cols-2 gap-x-6 gap-y-1 rounded-lg bg-slate-50 p-3 text-xs text-slate-700 sm:grid-cols-3">
                                <p>
                                    Correção Monetária: <strong>{formatBRL(resumo.total_correcao_monetaria)}</strong>
                                </p>
                                <p>
                                    Custas e Despesas: <strong>{formatBRL(resumo.total_custas_e_despesas)}</strong>
                                </p>
                                <p>
                                    Abatimentos: <strong>{formatBRL(resumo.total_abatimentos)}</strong>
                                </p>
                                <p>
                                    Multa Art. 523 CPC: <strong>{formatBRL(resumo.multa_art_523_cpc)}</strong>
                                </p>
                                <p>
                                    Honorários Art. 523: <strong>{formatBRL(resumo.honorarios_art_523_cpc)}</strong>
                                </p>
                                <p>
                                    Honorários Sucumb.: <strong>{formatBRL(resumo.honorarios_sucumbenciais)}</strong>
                                </p>
                            </div>
                        </section>
                    )}

                    {/* Tabela Analítica */}
                    <section className="mt-6">
                        <h2 className="text-xs font-bold tracking-wider text-slate-700 uppercase">
                            2. Demonstrativo Analítico por Parcela
                        </h2>
                        <div className="mt-3 overflow-x-auto">
                            <table className="min-w-full border-collapse border border-slate-200 text-left text-xs">
                                <thead className="bg-slate-100 text-slate-700">
                                    <tr>
                                        <th className="border border-slate-200 px-2.5 py-2">#</th>
                                        <th className="border border-slate-200 px-2.5 py-2">Descrição</th>
                                        <th className="border border-slate-200 px-2.5 py-2">Vencimento</th>
                                        <th className="border border-slate-200 px-2.5 py-2 text-right">Original</th>
                                        <th className="border border-slate-200 px-2.5 py-2 text-right">Fator</th>
                                        <th className="border border-slate-200 px-2.5 py-2 text-right">Corrigido</th>
                                        <th className="border border-slate-200 px-2.5 py-2 text-right">Juros</th>
                                        <th className="border border-slate-200 px-2.5 py-2 text-right">Subtotal</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {itens.map((item) => (
                                        <tr key={item.numero_item}>
                                            <td className="border border-slate-200 px-2.5 py-1.5 text-slate-600">
                                                {item.numero_item}
                                            </td>
                                            <td className="border border-slate-200 px-2.5 py-1.5 font-medium text-slate-900">
                                                {item.descricao}
                                            </td>
                                            <td className="border border-slate-200 px-2.5 py-1.5 text-slate-600">
                                                {formatDateBR(item.data_vencimento)}
                                            </td>
                                            <td className="border border-slate-200 px-2.5 py-1.5 text-right">
                                                {formatBRL(item.valor_original)}
                                            </td>
                                            <td className="border border-slate-200 px-2.5 py-1.5 text-right font-mono text-[11px]">
                                                {Number(item.fator_correcao).toFixed(6)}
                                            </td>
                                            <td className="border border-slate-200 px-2.5 py-1.5 text-right">
                                                {formatBRL(item.valor_corrigido)}
                                            </td>
                                            <td className="border border-slate-200 px-2.5 py-1.5 text-right">
                                                {formatBRL(item.valor_juros_mora)}
                                            </td>
                                            <td className="border border-slate-200 px-2.5 py-1.5 text-right font-semibold">
                                                {formatBRL(item.total_item)}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </section>

                    {/* Notas Metodológicas */}
                    {resultado?.notas_metodologicas?.length > 0 && (
                        <section className="mt-6">
                            <h2 className="text-xs font-bold tracking-wider text-slate-700 uppercase">
                                3. Fundamentação Legal e Metodologia
                            </h2>
                            <ul className="mt-2 list-disc space-y-1 pl-5 text-xs text-slate-600">
                                {resultado.notas_metodologicas.map((nota, idx) => (
                                    <li key={idx}>{nota}</li>
                                ))}
                            </ul>
                        </section>
                    )}

                    {/* Selo Criptográfico */}
                    <footer className="mt-8 border-t border-slate-200 pt-4 text-[11px] text-slate-500">
                        <p className="font-semibold text-slate-700">
                            Certificação de Integridade Digital (SHA-256)
                        </p>
                        <p className="mt-1 break-all font-mono text-[10px] text-slate-600">
                            Hash: {calculo.hash_validacao}
                        </p>
                        <p className="mt-1">
                            Verifique a autenticidade deste demonstrativo em:{' '}
                            <span className="font-mono text-slate-700">{urlValidacao}</span>
                        </p>
                    </footer>
                </article>
            </div>
        </>
    );
}
