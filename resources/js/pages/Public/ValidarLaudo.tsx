import { Head, Link } from '@inertiajs/react';
import { formatBRL, formatDateBR } from '../../lib/csrf';
import type { CalculoSalvoRecord } from '../../types/calculo';

interface Props {
    valido: boolean;
    motivo?: string;
    calculo?: CalculoSalvoRecord | null;
    hashValidacao: string;
    dataEmissao: string;
    uuidBuscado: string;
}

export default function ValidarLaudo({
    valido,
    motivo,
    calculo,
    hashValidacao,
    dataEmissao,
    uuidBuscado,
}: Props) {
    return (
        <>
            <Head title="Validação de Autenticidade — Robô Jurídico" />

            <div className="flex min-h-screen flex-col items-center justify-center bg-slate-50 px-4 py-12">
                <div className="w-full max-w-xl rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                    <div className="flex items-center gap-3">
                        <div
                            className={`flex h-12 w-12 items-center justify-center rounded-2xl text-xl font-bold ${
                                valido
                                    ? 'bg-emerald-100 text-emerald-700'
                                    : 'bg-rose-100 text-rose-700'
                            }`}
                        >
                            {valido ? '✓' : '✕'}
                        </div>
                        <div>
                            <p className="text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                Selo Público de Integridade Digital
                            </p>
                            <h1 className="text-xl font-bold text-slate-900">
                                {valido ? 'Laudo Autêntico e Íntegro' : 'Validação Inválida ou Não Localizada'}
                            </h1>
                        </div>
                    </div>

                    {valido && calculo ? (
                        <div className="mt-6 space-y-4">
                            <div className="rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-xs text-emerald-900">
                                O hash criptográfico SHA-256 deste laudo confere integralmente com o registro
                                oficial emitido pelo motor de cálculo do Robô Jurídico.
                            </div>

                            <dl className="grid grid-cols-1 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-xs sm:grid-cols-2">
                                <div>
                                    <dt className="text-slate-500">Código UUID</dt>
                                    <dd className="mt-0.5 font-mono font-medium text-slate-900">
                                        {calculo.uuid}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-slate-500">Data de Emissão</dt>
                                    <dd className="mt-0.5 font-medium text-slate-900">{dataEmissao}</dd>
                                </div>
                                <div>
                                    <dt className="text-slate-500">Processo CNJ</dt>
                                    <dd className="mt-0.5 font-medium text-slate-900">
                                        {calculo.numero_processo || 'Não informado'}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-slate-500">Data-Base / Indexador</dt>
                                    <dd className="mt-0.5 font-medium text-slate-900">
                                        {formatDateBR(calculo.data_atualizacao)} · {calculo.indexador_codigo}
                                    </dd>
                                </div>
                                <div className="sm:col-span-2">
                                    <dt className="text-slate-500">Total Geral Certificado</dt>
                                    <dd className="mt-0.5 text-lg font-bold text-slate-900">
                                        {formatBRL(calculo.total_geral)}
                                    </dd>
                                </div>
                                <div className="sm:col-span-2">
                                    <dt className="text-slate-500">Assinatura SHA-256</dt>
                                    <dd className="mt-0.5 break-all font-mono text-[11px] text-slate-700">
                                        {hashValidacao}
                                    </dd>
                                </div>
                            </dl>

                            <div className="flex flex-wrap items-center gap-2 pt-2">
                                <Link
                                    href={`/laudo/${calculo.uuid}/imprimir`}
                                    className="rounded-xl bg-slate-900 px-4 py-2.5 text-xs font-semibold text-white hover:bg-slate-800"
                                >
                                    Visualizar / Imprimir Laudo A4
                                </Link>
                                <a
                                    href={`/laudo/${calculo.uuid}/exportar?formato=xlsx`}
                                    className="rounded-xl border border-slate-300 px-4 py-2.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                >
                                    Baixar Planilha (.xlsx)
                                </a>
                            </div>
                        </div>
                    ) : (
                        <div className="mt-6 space-y-4">
                            <div className="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800">
                                {motivo || 'Não foi possível comprovar a integridade do identificador informado.'}
                            </div>
                            <p className="font-mono text-xs text-slate-500">Identificador consultado: {uuidBuscado}</p>
                        </div>
                    )}

                    <div className="mt-6 border-t border-slate-100 pt-4">
                        <Link href="/calculadora" className="text-xs font-medium text-indigo-600 hover:underline">
                            ← Fazer um novo cálculo judicial gratuito
                        </Link>
                    </div>
                </div>
            </div>
        </>
    );
}
