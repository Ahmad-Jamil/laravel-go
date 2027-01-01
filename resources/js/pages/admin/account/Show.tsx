import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useRef } from 'react';
import type { SyntheticEvent } from 'react';

import { Avatar, Button, Field, inputClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import PageHeader from '../../../components/admin/PageHeader';
import { useAdminTime } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';

type Account = {
    name: string;
    email: string;
    phone: string | null;
    picture: string | null;
    country: string;
    timezone: string;
    roles: string[];
    last_login_at: string | null;
};

function PictureForm({ account }: { account: Account }) {
    const t = useTranslate();
    const input = useRef<HTMLInputElement>(null);
    const { data, setData, put, processing, errors, reset, clearErrors } = useForm<{ picture: File | null }>({
        picture: null,
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        put('/admin/account/picture', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                reset();
                if (input.current) input.current.value = '';
            },
        });
    };

    return (
        <Sheet className="mt-8">
            <h2 className="font-display text-xl font-bold">{t('Profile picture')}</h2>
            <div className="mt-5 flex flex-wrap items-start gap-6">
                <Avatar src={account.picture} name={account.name} size="lg" />
                <form onSubmit={submit} className="grid min-w-64 max-w-md flex-1 gap-4">
                    <Field
                        label={t('Choose a picture')}
                        htmlFor="picture"
                        error={errors.picture}
                        hint={t('A JPEG or PNG up to 2 MB, at least 32 and at most 4000 pixels wide and high.')}
                    >
                        <input
                            ref={input}
                            id="picture"
                            type="file"
                            accept="image/jpeg,image/png"
                            onChange={(e) => {
                                clearErrors();
                                setData('picture', e.target.files?.[0] ?? null);
                            }}
                            className={inputClass}
                        />
                    </Field>
                    <div className="flex flex-wrap gap-3">
                        <Button type="submit" disabled={processing || data.picture === null}>
                            {processing ? t('Saving...') : t('Save picture')}
                        </Button>
                        {account.picture && (
                            <Button
                                variant="secondary"
                                disabled={processing}
                                onClick={() => router.delete('/admin/account/picture', { preserveScroll: true })}
                            >
                                {t('Remove picture')}
                            </Button>
                        )}
                    </div>
                </form>
            </div>
        </Sheet>
    );
}

function PasswordForm() {
    const t = useTranslate();
    const { data, setData, put, processing, errors, reset } = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        put('/admin/account/password', { preserveScroll: true, onSuccess: () => reset() });
    };

    return (
        <Sheet className="mt-8">
            <h2 className="font-display text-xl font-bold">{t('Change password')}</h2>
            <form onSubmit={submit} className="mt-5 grid max-w-md gap-5">
                <Field label={t('Current password')} htmlFor="current_password" error={errors.current_password}>
                    <input
                        id="current_password"
                        type="password"
                        autoComplete="current-password"
                        value={data.current_password}
                        onChange={(e) => setData('current_password', e.target.value)}
                        className={inputClass}
                        required
                    />
                </Field>
                <Field
                    label={t('New password')}
                    htmlFor="password"
                    error={errors.password}
                    hint={t('At least 12 characters, with upper and lower case letters and numbers.')}
                >
                    <input
                        id="password"
                        type="password"
                        autoComplete="new-password"
                        value={data.password}
                        onChange={(e) => setData('password', e.target.value)}
                        className={inputClass}
                        required
                    />
                </Field>
                <Field label={t('Confirm password')} htmlFor="password_confirmation">
                    <input
                        id="password_confirmation"
                        type="password"
                        autoComplete="new-password"
                        value={data.password_confirmation}
                        onChange={(e) => setData('password_confirmation', e.target.value)}
                        className={inputClass}
                        required
                    />
                </Field>
                <div>
                    <Button type="submit" disabled={processing}>
                        {processing ? t('Saving...') : t('Change password')}
                    </Button>
                </div>
            </form>
        </Sheet>
    );
}

export default function Show({ account }: { account: Account }) {
    const t = useTranslate();
    const time = useAdminTime();
    const { status } = usePage<{ status?: string | null }>().props;

    const details: [string, string][] = [
        [t('Name'), account.name],
        [t('Email'), account.email],
        [t('Phone'), account.phone ?? '—'],
        [t('Country'), account.country],
        [t('Time zone'), account.timezone],
        [t('Roles'), account.roles.join(', ') || '—'],
        [t('Last login'), account.last_login_at ? time.dateTime(account.last_login_at) : '—'],
    ];

    return (
        <AdminLayout>
            <Head title={t('My account')} />

            <PageHeader title={t('My account')} />

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8">
                <dl className="grid gap-4 sm:grid-cols-2">
                    {details.map(([label, value]) => (
                        <div key={label}>
                            <dt className="text-sm text-muted">{label}</dt>
                            <dd className="text-base font-semibold">{value}</dd>
                        </div>
                    ))}
                </dl>
                <p className="mt-6 text-sm text-muted">{t('Roles and country are changed by another admin.')}</p>
            </Sheet>

            <PictureForm account={account} />

            <PasswordForm />

            <Sheet className="mt-8">
                <h2 className="font-display text-xl font-bold">{t('Log out other devices')}</h2>
                <p className="mt-2 text-base text-muted">
                    {t('You stay logged in here. Every other browser must log in again.')}
                </p>
                <Button
                    className="mt-5"
                    variant="secondary"
                    onClick={() => router.delete('/admin/account/sessions', { preserveScroll: true })}
                >
                    {t('Log out other devices')}
                </Button>
            </Sheet>
        </AdminLayout>
    );
}
