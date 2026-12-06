import { Head } from '@inertiajs/react';
import { useState } from 'react';
import PortalLayout from '../../layouts/PortalLayout';

interface Props {
    baseUrl: string;
    prefixoExemplo: string;
}

const ENDPOINTS = [
    { method: 'GET', path: '/saude', custo: 'Grátis (Público)', desc: 'Healthcheck e versão da API' },
    { method: 'GET', path: '/v1/cnj/{numero}', custo: 'Grátis', desc: 'Valida Módulo 97 e identifica tribunal' },
    { method: 'GET', path: '/v1/processos/{numero}/existe', custo: 'Grátis', desc: 'Checagem rápida no DataJud/DJEN' },
    { method: 'GET', path: '/v1/processos/{numero}', custo: '1 cota', desc: 'Consulta consolidada DataJud + DJEN' },
    { method: 'POST', path: '/v1/processos/consultar', custo: '1 cota', desc: 'Consulta de processo via JSON' },
    { method: 'GET', path: '/v1/oab/{uf}/{numero}/processos', custo: '1 cota', desc: 'Processos com publicações da OAB' },
    { method: 'GET', path: '/v1/oab/{uf}/{numero}/publicacoes', custo: '1 cota', desc: 'Publicações do DJEN por OAB' },
    { method: 'GET', path: '/v1/conta', custo: 'Grátis', desc: 'Extrato de cota mensal e renovação' },
    { method: 'GET', path: '/v1/calculos/indices', custo: 'Grátis', desc: 'Lista os 27 indexadores oficiais' },
    { method: 'POST', path: '/v1/calculos/judicial', custo: 'Grátis', desc: 'Liquidação judicial completa (Lei 14.905)' },
    { method: 'POST', path: '/v1/calculos/financiamento', custo: 'Grátis', desc: 'Revisão bancária PRICE / SAC / GAUSS' },
    { method: 'POST', path: '/v1/prazos/calcular', custo: 'Grátis', desc: 'Calculadora de prazos fatais CPC / CLT' },
    { method: 'GET/POST', path: '/v1/webhooks', custo: 'Grátis', desc: 'Monitoramento push assinado HMAC-SHA256' },
];

export default function Documentacao({ baseUrl, prefixoExemplo }: Props) {
    const [tab, setTab] = useState<'curl' | 'node' | 'python'>('curl');
    const [copiado, setCopiado] = useState(false);

    const apiKeyPlaceholder = prefixoExemplo || 'rj_live_sua_chave_aqui';

    const snippets: Record<'curl' | 'node' | 'python', string> = {
        curl: `curl -X GET "${baseUrl}/v1/processos/0000832-35.2018.4.01.3202" \\
  -H "X-API-Key: ${apiKeyPlaceholder}" \\
  -H "Accept: application/json"`,
        node: `const res = await fetch("${baseUrl}/v1/processos/0000832-35.2018.4.01.3202", {
  headers: {
    "X-API-Key": "${apiKeyPlaceholder}",
    "Accept": "application/json",
  },
});
const data = await res.json();
console.log(data.processo);`,
        python: `import requests

resp = requests.get(
    "${baseUrl}/v1/processos/0000832-35.2018.4.01.3202",
    headers={"X-API-Key": "${apiKeyPlaceholder}"},
    timeout=30,
)
print(resp.json())`,
    };

    async function handleCopy() {
        await navigator.clipboard.writeText(snippets[tab]);
        setCopiado(true);
        setTimeout(() => setCopiado(false), 2000);
    }

    return (
        <>
            <Head title="Documentação da API — Portal do Cliente" />

            <PortalLayout
                title="Documentação & Quickstart da API"
                subtitle="Autentique enviando sua chave no cabeçalho X-API-Key ou Authorization: Bearer <chave>."
            >
                <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                    <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-5">
                        <div className="flex items-center justify-between">
                            <h2 className="text-sm font-semibold text-slate-900">Exemplo Rápido</h2>
                            <a
                                href="/docs"
                                target="_blank"
                                rel="noreferrer"
                                className="text-xs font-medium text-indigo-600 hover:underline"
                            >
                                Abrir Swagger UI ↗
                            </a>
                        </div>

                        <div className="mt-4 flex gap-1.5">
                            {(['curl', 'node', 'python'] as const).map((lang) => (
                                <button
                                    key={lang}
                                    type="button"
                                    onClick={() => setTab(lang)}
                                    className={`rounded-lg px-3 py-1 text-xs font-medium uppercase ${
                                        tab === lang
                                            ? 'bg-slate-900 text-white'
                                            : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                                    }`}
                                >
                                    {lang}
                                </button>
                            ))}
                        </div>

                        <pre className="mt-3 overflow-x-auto rounded-xl bg-slate-950 p-4 font-mono text-xs text-slate-100">
                            <code>{snippets[tab]}</code>
                        </pre>

                        <button
                            type="button"
                            onClick={handleCopy}
                            className="mt-3 rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                        >
                            {copiado ? 'Copiado!' : 'Copiar snippet'}
                        </button>
                    </div>

                    <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs lg:col-span-7">
                        <div className="border-b border-slate-100 px-5 py-4">
                            <h2 className="text-sm font-semibold text-slate-900">Catálogo de Endpoints v1</h2>
                        </div>
                        <div className="overflow-x-auto">
                            <table className="min-w-full divide-y divide-slate-200 text-left text-xs">
                                <thead className="bg-slate-50 text-slate-600">
                                    <tr>
                                        <th className="px-4 py-2.5 font-semibold">Rota</th>
                                        <th className="px-4 py-2.5 font-semibold">Cota</th>
                                        <th className="px-4 py-2.5 font-semibold">Descrição</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {ENDPOINTS.map((ep) => (
                                        <tr key={ep.path}>
                                            <td className="px-4 py-2 font-mono text-[11px] text-slate-900">
                                                <span className="mr-1.5 font-bold text-indigo-700">
                                                    {ep.method}
                                                </span>
                                                {ep.path}
                                            </td>
                                            <td className="px-4 py-2 whitespace-nowrap text-slate-600">
                                                {ep.custo}
                                            </td>
                                            <td className="px-4 py-2 text-slate-600">{ep.desc}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </div>
                </div>
            </PortalLayout>
        </>
    );
}
