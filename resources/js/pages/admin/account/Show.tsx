import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import EmailCodeButton from '../../../components/admin/EmailCodeButton';
import { Button, Field, inputClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useAdminTime } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';

type Account = {
    name: string;
    email: string;
    country: string;
    timezone: string;
    roles: string[];
    last_login_at: string | null;
};

function PasswordForm() {
    const t = useTranslate();
    const { data, setData, put, processing, errors, reset } = useForm({
        current_password: '',
        code: '',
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
                <EmailCodeButton />
                <Field
                    label={t('Code from the email')}
                    htmlFor="password_code"
                    error={errors.code}
                    hint={t('Enter the 6-digit code we emailed you.')}
                >
                    <input
                        id="password_code"
                        type="text"
                        dir="ltr"
                        inputMode="numeric"
                        maxLength={6}
                        autoComplete="one-time-code"
                        value={data.code}
                        onChange={(e) => setData('code', e.target.value)}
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
        [t('Country'), account.country],
        [t('Time zone'), account.timezone],
        [t('Roles'), account.roles.join(', ') || '—'],
        [t('Last login'), account.last_login_at ? time.dateTime(account.last_login_at) : '—'],
    ];

    return (
        <AdminLayout>
            <Head title={t('My account')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('My account')}</h1>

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
