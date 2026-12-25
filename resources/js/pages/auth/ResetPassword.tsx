import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

type ResetPasswordProps = {
    token: string;
    email: string;
};

export default function ResetPassword({ token, email }: ResetPasswordProps) {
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
        <AuthLayout title="Reset password" intro="Choose a new password for your account.">
            <Head title="Reset Password" />

            <form onSubmit={submit} className="space-y-5">
                <Field label="Email address" htmlFor="email" error={errors.email}>
                    <input
                        id="email"
                        type="email"
                        autoComplete="username"
                        value={data.email}
                        readOnly
                        className={inputClass}
                    />
                </Field>

                <Field label="New password" htmlFor="password" error={errors.password}>
                    <input
                        id="password"
                        type="password"
                        autoComplete="new-password"
                        value={data.password}
                        onChange={(e) => setData('password', e.target.value)}
                        className={inputClass}
                        placeholder="Enter your new password"
                        required
                    />
                </Field>

                <Field label="Confirm new password" htmlFor="password_confirmation">
                    <input
                        id="password_confirmation"
                        type="password"
                        autoComplete="new-password"
                        value={data.password_confirmation}
                        onChange={(e) => setData('password_confirmation', e.target.value)}
                        className={inputClass}
                        placeholder="Confirm your new password"
                        required
                    />
                </Field>

                <Button type="submit" block disabled={processing}>
                    {processing ? 'Resetting password...' : 'Reset password'}
                </Button>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/login">Back to login</TextLink>
            </p>
        </AuthLayout>
    );
}
