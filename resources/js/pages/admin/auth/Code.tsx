import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, TextLink } from '../../../components/ui';
import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

export default function Code() {
    const t = useTranslate();

    const { data, setData, post, processing, errors } = useForm({ code: '' });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/admin/login/code');
    };

    return (
        <AuthLayout
            title={t('Two-factor authentication')}
            intro={t('Enter the 6-digit code from your authenticator app, or one of your recovery codes.')}
        >
            <Head title={t('Two-factor authentication')} />

            <form onSubmit={submit} className="space-y-5">
                <Field label={t('Code')} htmlFor="code" error={errors.code}>
                    <input
                        id="code"
                        type="text"
                        dir="ltr"
                        inputMode="text"
                        autoComplete="one-time-code"
                        autoCapitalize="none"
                        spellCheck={false}
                        autoFocus
                        value={data.code}
                        onChange={(e) => setData('code', e.target.value)}
                        className={inputClass}
                        required
                    />
                </Field>

                <Button type="submit" block disabled={processing}>
                    {processing ? t('Logging in...') : t('Log in')}
                </Button>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/admin/login">{t('Back to login')}</TextLink>
            </p>
        </AuthLayout>
    );
}
