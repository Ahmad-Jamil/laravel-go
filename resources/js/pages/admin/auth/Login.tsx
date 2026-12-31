import { Head, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, Notice, TextLink } from '../../../components/ui';
import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

export default function Login() {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    const { data, setData, post, processing, errors } = useForm({
        email: '',
        password: '',
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/admin/login');
    };

    return (
        <AuthLayout title={t('Admin login')} intro={t('Log in with your admin account.')}>
            <Head title={t('Admin login')} />

            {status && <Notice className="mb-6">{status}</Notice>}

            <form onSubmit={submit} className="space-y-5">
                <Field label={t('Email address')} htmlFor="email" error={errors.email}>
                    <input
                        id="email"
                        type="email"
                        dir="ltr"
                        autoComplete="email"
                        autoFocus
                        value={data.email}
                        onChange={(e) => setData('email', e.target.value)}
                        className={inputClass}
                        placeholder="you@example.com"
                        required
                    />
                </Field>

                <Field label={t('Password')} htmlFor="password" error={errors.password}>
                    <input
                        id="password"
                        type="password"
                        autoComplete="current-password"
                        value={data.password}
                        onChange={(e) => setData('password', e.target.value)}
                        className={inputClass}
                        placeholder={t('Enter your password')}
                        required
                    />
                </Field>

                <Button type="submit" block disabled={processing}>
                    {processing ? t('Logging in...') : t('Log in')}
                </Button>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/admin/forgot-password">{t('Forgot password?')}</TextLink>
            </p>
        </AuthLayout>
    );
}
