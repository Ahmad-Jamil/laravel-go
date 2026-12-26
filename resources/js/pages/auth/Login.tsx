import { Head, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, Notice, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';
import { useTranslate } from '../../lib/i18n';

export default function Login() {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    const { data, setData, post, processing, errors } = useForm({
        email: '',
        password: '',
        remember: false,
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/login');
    };

    return (
        <AuthLayout
            title={t('Log in')}
            intro={t('Log in to continue to your account.')}
            note={t('By logging in, you agree to our Terms of Service and Privacy Policy.')}
        >
            <Head title={t('Log in')} />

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

                <label htmlFor="remember" className="flex items-center gap-3 text-base">
                    <input
                        id="remember"
                        type="checkbox"
                        checked={data.remember}
                        onChange={(e) => setData('remember', e.target.checked)}
                        className="size-5 rounded border-edge accent-lapis"
                    />
                    {t('Remember me')}
                </label>

                <Button type="submit" block disabled={processing}>
                    {processing ? t('Logging in...') : t('Log in')}
                </Button>
            </form>

            <div className="mt-6 space-y-2 border-t border-line pt-6 text-base">
                <p>
                    <TextLink href="/forgot-password">{t('Forgot password?')}</TextLink>
                </p>
                <p>
                    {t("Don't have an account?")} <TextLink href="/register">{t('Create account')}</TextLink>
                </p>
            </div>
        </AuthLayout>
    );
}
