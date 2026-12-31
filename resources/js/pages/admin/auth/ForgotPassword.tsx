import { Head, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, Notice, TextLink } from '../../../components/ui';
import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

export default function ForgotPassword() {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;
    const { data, setData, post, processing, errors } = useForm({ email: '' });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/admin/forgot-password');
    };

    return (
        <AuthLayout title={t('Forgot your password?')} intro={t('We will email you a link to choose a new one.')}>
            <Head title={t('Forgot your password?')} />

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
                        required
                    />
                </Field>

                <Button type="submit" block disabled={processing}>
                    {processing ? t('Sending...') : t('Send reset link')}
                </Button>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/admin/login">{t('Back to log in')}</TextLink>
            </p>
        </AuthLayout>
    );
}
