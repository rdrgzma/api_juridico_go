import { Head, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import PortalLayout from '../../layouts/PortalLayout';

interface CredencialItem {
    id: number;
    tribunal: string;
    sistema: string;
    endpoint_wsdl: string;
    modo_autenticacao: 'senha' | 'certificado_a1' | 'ambos';
    id_consultante: string;
    tem_senha_mni: boolean;
    tem_certificado_a1: boolean;
    cert_titular: string;
    cert_emissor: string;
    cert_valido_ate?: string | null;
    cert_expirando: boolean;
    ativo: boolean;
    ultimo_teste_em?: string | null;
    ultimo_teste_ok: boolean;
    ultimo_teste_msg: string;
}

interface CatalogoTribunal {
    tribunal: string;
    nome: string;
    sistema: string;
    endpoint_principal: string;
}

interface Props {
    credenciais: CredencialItem[];
    catalogo: CatalogoTribunal[];
}

export default function CredenciaisTribunais({ credenciais = [], catalogo = [] }: Props) {
    const [testandoID, setTestandoID] = useState<number | null>(null);
    const [modoTribunal, setModoTribunal] = useState<'catalogo' | 'custom'>('catalogo');

    const padraoInicial = catalogo[0] || {
        tribunal: 'TJRS',
        sistema: 'eproc',
        endpoint_principal: 'https://eproc1g.tjrs.jus.br/eproc/ws/controlador_ws.php?srv=intercomunicacao2.2',
    };

    const form = useForm({
        tribunal: padraoInicial.tribunal,
        sistema: padraoInicial.sistema,
        endpoint_wsdl: padraoInicial.endpoint_principal,
        modo_autenticacao: 'certificado_a1' as 'senha' | 'certificado_a1' | 'ambos',
        id_consultante: '',
        senha_mni: '',
        pfx_file: null as File | null,
        pfx_senha: '',
    });

    function handleSelectCatalogo(sigla: string) {
        const op = catalogo.find((c) => c.tribunal === sigla);
        form.setData((prev) => ({
            ...prev,
            tribunal: sigla,
            sistema: op?.sistema || prev.sistema,
            endpoint_wsdl: op?.endpoint_principal || prev.endpoint_wsdl,
        }));
    }

    function handleEditar(c: CredencialItem) {
        const noCatalogo = catalogo.some((op) => op.tribunal === c.tribunal);
        setModoTribunal(noCatalogo ? 'catalogo' : 'custom');
        form.setData({
            tribunal: c.tribunal,
            sistema: c.sistema,
            endpoint_wsdl: c.endpoint_wsdl,
            modo_autenticacao: c.modo_autenticacao,
            id_consultante: c.id_consultante,
            senha_mni: '',
            pfx_file: null,
            pfx_senha: '',
        });
        window.scrollTo({ top: 0, behavior: 'smooth' });
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/portal/credenciais-tribunais', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                form.setData((prev) => ({
                    ...prev,
                    senha_mni: '',
                    pfx_file: null,
                    pfx_senha: '',
                }));
            },
        });
    }

    function handleTestar(id: number) {
        setTestandoID(id);
        router.post(
            `/portal/credenciais-tribunais/${id}/testar`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setTestandoID(null),
            },
        );
    }

    function handleAlternar(id: number) {
        router.patch(`/portal/credenciais-tribunais/${id}/alternar`, {}, { preserveScroll: true });
    }

    function handleRemover(c: CredencialItem) {
        if (!window.confirm(`Remover a credencial MNI do ${c.tribunal} do cofre criptografado?`)) {
            return;
        }
        router.delete(`/portal/credenciais-tribunais/${c.id}`, { preserveScroll: true });
    }

    const exigeCert =
        form.data.modo_autenticacao === 'certificado_a1' || form.data.modo_autenticacao === 'ambos';
    const exigeSenha =
        form.data.modo_autenticacao === 'senha' || form.data.modo_autenticacao === 'ambos';

    return (
        <>
            <Head title="Cofre MNI 2.2.2 & Certificado A1 — Portal do Cliente" />

            <PortalLayout
                title="Cofre MNI 2.2.2 & Certificado Digital A1"
                subtitle="Consulta em tempo real direto no eproc (TJRS, TJSC, TRF4, TRF2) e PJe via protocolo oficial CNJ MNI 2.2.2 — sem CAPTCHA e sem depender da fila do DataJud."
            >
                <div className="space-y-6">
                    {/* Faixa de Segurança */}
                    <div className="rounded-2xl border border-indigo-200 bg-indigo-50/70 p-4 text-xs text-indigo-950">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <div>
                                <span className="font-bold">Criptografia em Repouso AES-256-GCM:</span> seu
                                arquivo <code className="font-mono">.pfx</code> e senhas são cifrados com
                                chave autenticada antes de irem ao banco e usados exclusivamente nas consultas
                                da sua conta (Portal Web, Carteira, Relatórios e API REST v1).
                            </div>
                            <span className="rounded-full bg-white px-2.5 py-1 text-[11px] font-semibold text-indigo-700 ring-1 ring-indigo-200">
                                Resolução CNJ nº 185/2013
                            </span>
                        </div>
                    </div>

                    <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                        {/* Formulário de Cadastro / Atualização */}
                        <form
                            onSubmit={handleSubmit}
                            className="space-y-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-5"
                        >
                            <div className="flex items-center justify-between border-b border-slate-100 pb-3">
                                <h2 className="text-sm font-semibold text-slate-900">
                                    Configurar Credencial de Tribunal
                                </h2>
                                <div className="flex rounded-lg bg-slate-100 p-0.5 text-[11px] font-medium">
                                    <button
                                        type="button"
                                        onClick={() => {
                                            setModoTribunal('catalogo');
                                            handleSelectCatalogo(catalogo[0]?.tribunal || 'TJRS');
                                        }}
                                        className={`rounded-md px-2 py-1 ${
                                            modoTribunal === 'catalogo'
                                                ? 'bg-white text-slate-900 shadow-2xs'
                                                : 'text-slate-600'
                                        }`}
                                    >
                                        Catálogo
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setModoTribunal('custom')}
                                        className={`rounded-md px-2 py-1 ${
                                            modoTribunal === 'custom'
                                                ? 'bg-white text-slate-900 shadow-2xs'
                                                : 'text-slate-600'
                                        }`}
                                    >
                                        Outro Tribunal
                                    </button>
                                </div>
                            </div>

                            {modoTribunal === 'catalogo' ? (
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Tribunal (Catálogo Oficial MNI 2.2.2)
                                    </label>
                                    <select
                                        value={form.data.tribunal}
                                        onChange={(e) => handleSelectCatalogo(e.target.value)}
                                        className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2.5 text-xs font-medium text-slate-900"
                                    >
                                        {catalogo.map((op) => (
                                            <option key={op.tribunal} value={op.tribunal}>
                                                {op.tribunal} — {op.nome}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                            ) : (
                                <div className="grid grid-cols-2 gap-3">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Sigla (ex: TRT4)
                                        </label>
                                        <input
                                            type="text"
                                            required
                                            maxLength={12}
                                            value={form.data.tribunal}
                                            onChange={(e) =>
                                                form.setData('tribunal', e.target.value.toUpperCase())
                                            }
                                            className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs uppercase"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Sistema
                                        </label>
                                        <select
                                            value={form.data.sistema}
                                            onChange={(e) => form.setData('sistema', e.target.value)}
                                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                        >
                                            <option value="eproc">eproc</option>
                                            <option value="pje">PJe</option>
                                            <option value="mni">Outro MNI 2.2.2</option>
                                        </select>
                                    </div>
                                </div>
                            )}

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Endpoint SOAP / WSDL MNI 2.2.2
                                </label>
                                <input
                                    type="url"
                                    required
                                    value={form.data.endpoint_wsdl}
                                    onChange={(e) => form.setData('endpoint_wsdl', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-[11px] text-slate-800"
                                />
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Modo de Autenticação no Tribunal
                                </label>
                                <select
                                    value={form.data.modo_autenticacao}
                                    onChange={(e) =>
                                        form.setData(
                                            'modo_autenticacao',
                                            e.target.value as 'senha' | 'certificado_a1' | 'ambos',
                                        )
                                    }
                                    className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2.5 text-xs font-medium text-slate-900"
                                >
                                    <option value="certificado_a1">
                                        Certificado Digital A1 (.pfx / .p12 via mTLS)
                                    </option>
                                    <option value="ambos">
                                        Certificado A1 (.pfx) + Login/Senha MNI (Recomendado eproc/PJe)
                                    </option>
                                    <option value="senha">Somente CPF/Login + Senha MNI</option>
                                </select>
                            </div>

                            {exigeSenha && (
                                <div className="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-3.5">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            CPF / Login do Consultante (<code className="font-mono">idConsultante</code>)
                                        </label>
                                        <input
                                            type="text"
                                            value={form.data.id_consultante}
                                            onChange={(e) => form.setData('id_consultante', e.target.value)}
                                            placeholder="CPF (somente números) ou sigla MNI"
                                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-700">
                                            Senha MNI do Tribunal
                                        </label>
                                        <input
                                            type="password"
                                            value={form.data.senha_mni}
                                            onChange={(e) => form.setData('senha_mni', e.target.value)}
                                            placeholder="Deixe em branco para manter a senha atual salva"
                                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                        />
                                    </div>
                                </div>
                            )}

                            {exigeCert && (
                                <div className="space-y-3 rounded-xl border border-indigo-100 bg-indigo-50/40 p-3.5">
                                    <div>
                                        <label className="block text-xs font-medium text-slate-800">
                                            Arquivo Certificado Digital A1 (<code className="font-mono">.pfx</code> ou{' '}
                                            <code className="font-mono">.p12</code>)
                                        </label>
                                        <input
                                            type="file"
                                            accept=".pfx,.p12,application/x-pkcs12"
                                            onChange={(e) =>
                                                form.setData('pfx_file', e.target.files?.[0] ?? null)
                                            }
                                            className="mt-1.5 block w-full text-xs text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-indigo-600 file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-white hover:file:bg-indigo-500"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-xs font-medium text-slate-800">
                                            Senha do Certificado A1
                                        </label>
                                        <input
                                            type="password"
                                            value={form.data.pfx_senha}
                                            onChange={(e) => form.setData('pfx_senha', e.target.value)}
                                            placeholder="Senha de exportação do arquivo .pfx"
                                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs"
                                        />
                                    </div>
                                </div>
                            )}

                            <button
                                type="submit"
                                disabled={form.processing}
                                className="w-full rounded-xl bg-slate-900 px-4 py-2.5 text-xs font-semibold text-white transition hover:bg-indigo-700 disabled:opacity-50"
                            >
                                {form.processing
                                    ? 'Validando e cifrando no cofre...'
                                    : `Salvar Credencial ${form.data.tribunal || ''} no Cofre`}
                            </button>
                        </form>

                        {/* Lista de Credenciais no Cofre */}
                        <div className="space-y-4 lg:col-span-7">
                            <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                                <div className="flex items-center justify-between">
                                    <div>
                                        <h2 className="text-sm font-semibold text-slate-900">
                                            Credenciais Ativas no Seu Cofre ({credenciais.length})
                                        </h2>
                                        <p className="text-xs text-slate-500">
                                            Sempre que você consultar um processo desses tribunais, o sistema
                                            prioriza a leitura direta em tempo real via MNI 2.2.2.
                                        </p>
                                    </div>
                                </div>

                                {credenciais.length === 0 ? (
                                    <div className="mt-6 rounded-xl border border-dashed border-slate-200 bg-slate-50 p-8 text-center text-xs text-slate-500">
                                        Nenhuma credencial MNI / Certificado A1 cadastrada ainda. Configure o{' '}
                                        <strong>TJRS (eproc)</strong> ou outro tribunal ao lado para habilitar
                                        consultas em tempo real sem fila do DataJud.
                                    </div>
                                ) : (
                                    <div className="mt-5 space-y-3">
                                        {credenciais.map((c) => (
                                            <div
                                                key={c.id}
                                                className={`rounded-xl border p-4 transition ${
                                                    c.ativo
                                                        ? 'border-slate-200 bg-white'
                                                        : 'border-slate-200 bg-slate-50 opacity-75'
                                                }`}
                                            >
                                                <div className="flex flex-wrap items-start justify-between gap-3">
                                                    <div>
                                                        <div className="flex flex-wrap items-center gap-2">
                                                            <span className="rounded-lg bg-slate-900 px-2.5 py-0.5 font-mono text-xs font-bold text-white">
                                                                {c.tribunal}
                                                            </span>
                                                            <span className="rounded-md bg-slate-100 px-2 py-0.5 text-[10px] font-semibold text-slate-700 uppercase">
                                                                {c.sistema}
                                                            </span>
                                                            <span
                                                                className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                                    c.ativo
                                                                        ? 'bg-emerald-100 text-emerald-800'
                                                                        : 'bg-slate-200 text-slate-700'
                                                                }`}
                                                            >
                                                                {c.ativo ? 'Prioridade MNI Ativa' : 'Pausada'}
                                                            </span>
                                                            {c.tem_certificado_a1 && (
                                                                <span
                                                                    className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                                        c.cert_expirando
                                                                            ? 'bg-amber-100 text-amber-800'
                                                                            : 'bg-indigo-100 text-indigo-800'
                                                                    }`}
                                                                >
                                                                    Certificado A1{' '}
                                                                    {c.cert_valido_ate
                                                                        ? `(até ${c.cert_valido_ate})`
                                                                        : ''}
                                                                </span>
                                                            )}
                                                        </div>

                                                        <p className="mt-1.5 break-all font-mono text-[11px] text-slate-500">
                                                            {c.endpoint_wsdl}
                                                        </p>

                                                        {c.cert_titular && (
                                                            <p className="mt-1 text-xs text-slate-700">
                                                                <span className="font-medium">Titular A1:</span>{' '}
                                                                {c.cert_titular}
                                                                {c.cert_emissor ? ` · ${c.cert_emissor}` : ''}
                                                            </p>
                                                        )}

                                                        {c.id_consultante && (
                                                            <p className="mt-0.5 text-xs text-slate-600">
                                                                <span className="font-medium">Consultante:</span>{' '}
                                                                <span className="font-mono">{c.id_consultante}</span>
                                                            </p>
                                                        )}
                                                    </div>

                                                    <div className="flex flex-wrap items-center gap-1.5 text-xs">
                                                        <button
                                                            type="button"
                                                            disabled={testandoID === c.id}
                                                            onClick={() => handleTestar(c.id)}
                                                            className="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1.5 font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-50"
                                                        >
                                                            {testandoID === c.id ? 'Testando...' : 'Testar Conexão'}
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => handleEditar(c)}
                                                            className="rounded-lg border border-slate-200 px-2.5 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                                                        >
                                                            Editar
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => handleAlternar(c.id)}
                                                            className="rounded-lg border border-slate-200 px-2.5 py-1.5 font-medium text-slate-700 hover:bg-slate-100"
                                                        >
                                                            {c.ativo ? 'Pausar' : 'Ativar'}
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => handleRemover(c)}
                                                            className="rounded-lg border border-rose-200 px-2.5 py-1.5 font-medium text-rose-600 hover:bg-rose-50"
                                                        >
                                                            Remover
                                                        </button>
                                                    </div>
                                                </div>

                                                {c.ultimo_teste_em && (
                                                    <div
                                                        className={`mt-3 rounded-lg px-3 py-2 text-[11px] ${
                                                            c.ultimo_teste_ok
                                                                ? 'bg-emerald-50 text-emerald-900'
                                                                : 'bg-rose-50 text-rose-900'
                                                        }`}
                                                    >
                                                        <strong>
                                                            Último teste ({c.ultimo_teste_em}):
                                                        </strong>{' '}
                                                        {c.ultimo_teste_msg}
                                                    </div>
                                                )}
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </div>
                        </div>
                    </div>
                </div>
            </PortalLayout>
        </>
    );
}
