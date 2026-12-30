import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass } from '../../../components/ui';
import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

type Props = {
    name: string;
    email: string;
    secret: string;
    uri: string;
};

export default function Invitation({ name, email, secret, uri }: Props) {
    const t = useTranslate();
    const url = window.location.pathname;

    const { data, setData, put, processing, errors } = useForm({
        password: '',
        password_confirmation: '',
        code: '',
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        put(url);
    };

    return (
        <AuthLayout
            title={t('Set up your admin account')}
            intro={t('Welcome, :name. Choose a password and connect an authenticator app.', { name })}
        >
            <Head title={t('Set up your admin account')} />

            <form onSubmit={submit} className="space-y-5">
                <p className="text-base" dir="ltr">
                    {email}
                </p>

                <Field
                    label={t('Password')}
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

                <div className="space-y-2 border-t border-line pt-5">
                    <p className="text-base">
                        {t('Add this key to your authenticator app, or open it directly on your phone.')}
                    </p>
                    <p className="font-mono text-lg tracking-wider" dir="ltr">
                        {secret}
                    </p>
                    <a href={uri} className="text-base underline">
                        {t('Open in authenticator app')}
                    </a>
                </div>

                <Field label={t('Code from the app')} htmlFor="code" error={errors.code}>
                    <input
                        id="code"
                        type="text"
                        inputMode="numeric"
                        dir="ltr"
                        autoComplete="one-time-code"
                        maxLength={6}
                        value={data.code}
                        onChange={(e) => setData('code', e.target.value)}
                        className={inputClass}
                        required
                    />
                </Field>

                <Button type="submit" block disabled={processing}>
                    {processing ? t('Saving...') : t('Finish setup')}
                </Button>
            </form>
        </AuthLayout>
    );
}
