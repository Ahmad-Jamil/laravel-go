import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';
import { useTranslate } from '../../lib/i18n';

type ResetPasswordProps = {
    token: string;
    email: string;
};

export default function ResetPassword({ token, email }: ResetPasswordProps) {
    const t = useTranslate();
    const { data, setData, post, processing, errors } = useForm({
        token,
        email,
        password: '',
        password_confirmation: '',
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/reset-password');
    };

    return (
        <AuthLayout title={t('Reset password')} intro={t('Choose a new password for your account.')}>
            <Head title={t('Reset password')} />

            <form onSubmit={submit} className="space-y-5">
                <Field label={t('Email address')} htmlFor="email" error={errors.email}>
                    <input
                        id="email"
                        type="email"
                        dir="ltr"
                        autoComplete="username"
                        value={data.email}
                        readOnly
                        className={inputClass}
                    />
                </Field>

                <Field label={t('New password')} htmlFor="password" error={errors.password}>
                    <input
                        id="password"
                        type="password"
                        autoComplete="new-password"
                        value={data.password}
                        onChange={(e) => setData('password', e.target.value)}
                        className={inputClass}
                        placeholder={t('Enter your new password')}
                        required
                    />
                </Field>

                <Field label={t('Confirm new password')} htmlFor="password_confirmation">
                    <input
                        id="password_confirmation"
                        type="password"
                        autoComplete="new-password"
                        value={data.password_confirmation}
                        onChange={(e) => setData('password_confirmation', e.target.value)}
                        className={inputClass}
                        placeholder={t('Confirm your new password')}
                        required
                    />
                </Field>

                <Button type="submit" block disabled={processing}>
                    {processing ? t('Resetting password...') : t('Reset password')}
                </Button>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/login">{t('Back to login')}</TextLink>
            </p>
        </AuthLayout>
    );
}
