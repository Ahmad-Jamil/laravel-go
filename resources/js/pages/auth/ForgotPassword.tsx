import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';
import { useState } from 'react';

import { Button, Field, inputClass, Notice, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function ForgotPassword() {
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
            title="Forgot password?"
            intro="Enter your email address and we'll send you a link to reset your password."
        >
            <Head title="Forgot Password" />

            <form onSubmit={submit} className="space-y-5">
                <Field label="Email address" htmlFor="email" error={errors.email}>
                    <input
                        id="email"
                        type="email"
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
                        If that email has an account, we've sent it a password reset link. Please check your inbox.
                    </Notice>
                )}

                <Button type="submit" block disabled={processing}>
                    {processing ? 'Sending...' : 'Send password reset link'}
                </Button>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                Remember your password? <TextLink href="/login">Log in</TextLink>
            </p>
        </AuthLayout>
    );
}
