import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, Notice, TextLink } from '../../../components/ui';
import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

export default function Code({ minutes, phone_tail }: { minutes: number; phone_tail: string }) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;
    const [resending, setResending] = useState(false);

    const { data, setData, post, processing, errors } = useForm({ code: '' });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/admin/login/code');
    };

    const resend = () => {
        setResending(true);
        router.post('/admin/login/code/resend', {}, { preserveScroll: true, onFinish: () => setResending(false) });
    };

    return (
        <AuthLayout
            title={t('Check your phone')}
            intro={t('We texted a 6-digit code to the phone that ends in :tail. It works for :minutes minutes.', {
                tail: phone_tail,
                minutes,
            })}
        >
            <Head title={t('Check your phone')} />

            {status && <Notice className="mb-6">{status}</Notice>}

            <form onSubmit={submit} className="space-y-5">
                <Field label={t('Code')} htmlFor="code" error={errors.code}>
                    <input
                        id="code"
                        type="text"
                        dir="ltr"
                        inputMode="numeric"
                        autoComplete="one-time-code"
                        maxLength={6}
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

            <div className="mt-6 flex flex-wrap items-center justify-between gap-3 border-t border-line pt-6 text-base">
                <Button variant="secondary" size="sm" onClick={resend} disabled={resending}>
                    {resending ? t('Sending...') : t('Send a new code')}
                </Button>
                <TextLink href="/admin/login">{t('Use a different account')}</TextLink>
            </div>
        </AuthLayout>
    );
}
