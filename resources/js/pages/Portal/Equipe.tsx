import { Head, router, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import PortalLayout from '../../layouts/PortalLayout';

interface Membro {
    id: number;
    name: string;
    email: string;
    ativo: boolean;
    ultimo_login: string | null;
}

interface Props {
    membros: Membro[];
    whitelabel: {
        nome: string;
        cabecalho: string;
        logo_url: string;
    };
}

export default function Equipe({ membros, whitelabel }: Props) {
    const membroForm = useForm({
        name: '',
        email: '',
        password: '',
    });

    const wlForm = useForm({
        whitelabel_nome: whitelabel?.nome || '',
        whitelabel_cabecalho: whitelabel?.cabecalho || '',
        whitelabel_logo_url: whitelabel?.logo_url || '',
    });

    function handleAddMembro(e: FormEvent) {
        e.preventDefault();
        membroForm.post('/portal/equipe', {
            onSuccess: () => membroForm.reset(),
        });
    }

    function handleSaveWL(e: FormEvent) {
        e.preventDefault();
        wlForm.put('/portal/equipe/whitelabel');
    }

    return (
        <>
            <Head title="Equipe & White-Label — Portal do Cliente" />

            <PortalLayout
                title="Equipe do Escritório & White-Label"
                subtitle="Adicione advogados/estagiários compartilhando a mesma cota e personalize a marca dos seus laudos e relatórios."
            >
                <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                    <div className="space-y-6 lg:col-span-7">
                        <form
                            onSubmit={handleAddMembro}
                            className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
                        >
                            <h2 className="text-sm font-semibold text-slate-900">
                                Adicionar Membro da Equipe
                            </h2>
                            <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
                                <input
                                    type="text"
                                    required
                                    value={membroForm.data.name}
                                    onChange={(e) => membroForm.setData('name', e.target.value)}
                                    placeholder="Nome completo"
                                    className="rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                                <input
                                    type="email"
                                    required
                                    value={membroForm.data.email}
                                    onChange={(e) => membroForm.setData('email', e.target.value)}
                                    placeholder="E-mail"
                                    className="rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                                <input
                                    type="password"
                                    required
                                    minLength={6}
                                    value={membroForm.data.password}
                                    onChange={(e) => membroForm.setData('password', e.target.value)}
                                    placeholder="Senha (mín. 6)"
                                    className="rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <button
                                type="submit"
                                disabled={membroForm.processing}
                                className="mt-3 rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white hover:bg-slate-800"
                            >
                                + Adicionar Membro
                            </button>
                        </form>

                        <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xs">
                            <div className="border-b border-slate-100 px-5 py-3 text-sm font-semibold text-slate-900">
                                Usuários do Escritório ({membros.length})
                            </div>
                            <ul className="divide-y divide-slate-100 text-xs">
                                {membros.map((m) => (
                                    <li key={m.id} className="flex items-center justify-between gap-3 px-5 py-3">
                                        <div>
                                            <p className="font-semibold text-slate-900">{m.name}</p>
                                            <p className="text-[11px] text-slate-500">{m.email}</p>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            <span
                                                className={`rounded-full px-2 py-0.5 text-[10px] font-semibold ${
                                                    m.ativo
                                                        ? 'bg-emerald-100 text-emerald-800'
                                                        : 'bg-rose-100 text-rose-700'
                                                }`}
                                            >
                                                {m.ativo ? 'Ativo' : 'Suspenso'}
                                            </span>
                                            <button
                                                type="button"
                                                onClick={() => router.patch(`/portal/equipe/${m.id}`)}
                                                className="rounded-lg border border-slate-200 px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                                            >
                                                {m.ativo ? 'Suspender' : 'Reativar'}
                                            </button>
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    </div>

                    <form
                        onSubmit={handleSaveWL}
                        className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-5"
                    >
                        <h2 className="text-sm font-semibold text-slate-900">Identidade White-Label</h2>
                        <p className="mt-0.5 text-xs text-slate-500">
                            Personalize o cabeçalho dos Laudos A4 e Relatórios PDF com a marca do seu escritório.
                        </p>

                        <div className="mt-4 space-y-3">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Nome do Escritório / Perito
                                </label>
                                <input
                                    type="text"
                                    value={wlForm.data.whitelabel_nome}
                                    onChange={(e) => wlForm.setData('whitelabel_nome', e.target.value)}
                                    placeholder="Ex: Silva & Associados Advocacia"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Subtítulo / OAB / Endereço
                                </label>
                                <input
                                    type="text"
                                    value={wlForm.data.whitelabel_cabecalho}
                                    onChange={(e) => wlForm.setData('whitelabel_cabecalho', e.target.value)}
                                    placeholder="Ex: OAB/SP 123.456 · Av. Paulista, 1000"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    URL do Logo (HTTPS)
                                </label>
                                <input
                                    type="url"
                                    value={wlForm.data.whitelabel_logo_url}
                                    onChange={(e) => wlForm.setData('whitelabel_logo_url', e.target.value)}
                                    placeholder="https://..."
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3 py-2 text-xs"
                                />
                            </div>
                            <button
                                type="submit"
                                disabled={wlForm.processing}
                                className="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-xs font-semibold text-white hover:bg-indigo-500"
                            >
                                Salvar White-Label
                            </button>
                        </div>
                    </form>
                </div>
            </PortalLayout>
        </>
    );
}
