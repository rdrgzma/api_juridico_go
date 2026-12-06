import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import PortalLayout from '../../layouts/PortalLayout';

interface PerfilData {
    id: number;
    name: string;
    email: string;
    avatar_url: string;
    whatsapp: string;
    endereco_escritorio: string;
    role: string;
}

interface Props {
    perfil: PerfilData;
}

export default function Perfil({ perfil }: Props) {
    const form = useForm({
        name: perfil?.name || '',
        whatsapp: perfil?.whatsapp || '',
        endereco_escritorio: perfil?.endereco_escritorio || '',
        avatar_url: perfil?.avatar_url || '',
        avatar_file: null as File | null,
        nova_senha: '',
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.put('/portal/perfil', {
            forceFormData: true,
            onSuccess: () => {
                form.setData('avatar_file', null);
                form.setData('nova_senha', '');
            },
        });
    }

    const initials = (form.data.name || perfil?.email || 'U')
        .split(' ')
        .slice(0, 2)
        .map((p) => p[0]?.toUpperCase() ?? '')
        .join('');

    return (
        <>
            <Head title="Meu Perfil — Portal do Cliente" />

            <PortalLayout
                title="Meu Perfil"
                subtitle="Gerencie seu avatar, telefone WhatsApp, endereço do escritório e senha de acesso."
            >
                <div className="mx-auto max-w-3xl">
                    <form
                        onSubmit={handleSubmit}
                        className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs"
                    >
                        <div className="flex flex-wrap items-center gap-5 border-b border-slate-100 pb-6">
                            {form.data.avatar_url ? (
                                <img
                                    src={form.data.avatar_url}
                                    alt={form.data.name}
                                    className="h-20 w-20 rounded-2xl border border-slate-200 object-cover"
                                />
                            ) : (
                                <div className="flex h-20 w-20 items-center justify-center rounded-2xl bg-slate-900 text-xl font-bold text-white">
                                    {initials}
                                </div>
                            )}
                            <div className="flex-1">
                                <label className="block text-xs font-semibold text-slate-800">
                                    Foto / Avatar (PNG, JPG ou WEBP — máx. 2 MB)
                                </label>
                                <input
                                    type="file"
                                    accept="image/png,image/jpeg,image/webp"
                                    onChange={(e) =>
                                        form.setData('avatar_file', e.target.files?.[0] ?? null)
                                    }
                                    className="mt-2 block w-full text-xs text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-indigo-50 file:px-3 py-1.5 file:text-xs file:font-semibold file:text-indigo-700 hover:file:bg-indigo-100"
                                />
                                {form.data.avatar_url && (
                                    <button
                                        type="button"
                                        onClick={() => {
                                            form.setData('avatar_url', '');
                                            form.setData('avatar_file', null);
                                        }}
                                        className="mt-2 text-[11px] font-medium text-rose-600 hover:underline"
                                    >
                                        Remover avatar atual
                                    </button>
                                )}
                            </div>
                        </div>

                        <div className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Nome Completo
                                </label>
                                <input
                                    type="text"
                                    required
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                                />
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    E-mail de Acesso
                                </label>
                                <input
                                    type="email"
                                    value={perfil.email}
                                    disabled
                                    readOnly
                                    className="mt-1 w-full cursor-not-allowed rounded-xl border border-slate-200 bg-slate-100 px-3.5 py-2 text-sm text-slate-500"
                                />
                                <p className="mt-1 text-[11px] text-slate-500">
                                    Somente o administrador pode alterar o e-mail da conta.
                                </p>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Telefone WhatsApp
                                </label>
                                <input
                                    type="text"
                                    value={form.data.whatsapp}
                                    onChange={(e) => form.setData('whatsapp', e.target.value)}
                                    placeholder="(11) 99999-9999"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                                />
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Nova Senha (opcional)
                                </label>
                                <input
                                    type="password"
                                    minLength={6}
                                    value={form.data.nova_senha}
                                    onChange={(e) => form.setData('nova_senha', e.target.value)}
                                    placeholder="Deixe em branco para manter a atual"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                                />
                            </div>

                            <div className="sm:col-span-2">
                                <label className="block text-xs font-medium text-slate-700">
                                    Endereço do Escritório
                                </label>
                                <input
                                    type="text"
                                    value={form.data.endereco_escritorio}
                                    onChange={(e) => form.setData('endereco_escritorio', e.target.value)}
                                    placeholder="Av. Paulista, 1000, Conj. 101 — São Paulo/SP"
                                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm"
                                />
                            </div>
                        </div>

                        <div className="mt-6 flex justify-end border-t border-slate-100 pt-4">
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="rounded-xl bg-slate-900 px-5 py-2.5 text-sm font-semibold text-white hover:bg-slate-800"
                            >
                                Salvar Perfil
                            </button>
                        </div>
                    </form>
                </div>
            </PortalLayout>
        </>
    );
}
