import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';
import { useState } from 'react';

import { Button, Field, inputClass, Notice, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';
import { useTranslate } from '../../lib/i18n';

export default function ForgotPassword() {
    const t = useTranslate();
    const [submitted, setSubmitted] = useState(false);

    const { data, setData, post, processing, errors } = useForm({
        email: '',
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();

        setSubmitted(false);

        post('/forgot-password', {
            onSuccess: () => setSubmitted(true),
        });
    };

    return (
        <AuthLayout
            title={t('Forgot password?')}
            intro={t("Enter your email address and we'll send you a link to reset your password.")}
        >
            <Head title={t('Forgot password?')} />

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

                {submitted && (
                    <Notice>
                        {t(
                            "If that email has an account, we've sent it a password reset link. Please check your inbox.",
                        )}
                    </Notice>
                )}

                <Button type="submit" block disabled={processing}>
                    {processing ? t('Sending...') : t('Send password reset link')}
                </Button>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                {t('Remember your password?')} <TextLink href="/login">{t('Log in')}</TextLink>
            </p>
        </AuthLayout>
    );
}
