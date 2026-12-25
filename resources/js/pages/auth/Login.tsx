import { Head, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, Notice, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    const { status } = usePage<{ status?: string | null }>().props;

    const { data, setData, post, processing, errors } = useForm({
        email: '',
        password: '',
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/login');
    };

    return (
        <AuthLayout
            title="Log in"
            intro="Log in to continue to your account."
            note={<>By logging in, you agree to our Terms of Service and Privacy Policy.</>}
        >
            <Head title="Log in" />

            {status && <Notice className="mb-6">{status}</Notice>}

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

                <Field label="Password" htmlFor="password" error={errors.password}>
                    <input
                        id="password"
                        type="password"
                        autoComplete="current-password"
                        value={data.password}
                        onChange={(e) => setData('password', e.target.value)}
                        className={inputClass}
                        placeholder="Enter your password"
                        required
                    />
                </Field>

                <Button type="submit" block disabled={processing}>
                    {processing ? 'Logging in...' : 'Log in'}
                </Button>
            </form>

            <div className="mt-6 space-y-2 border-t border-line pt-6 text-base">
                <p>
                    <TextLink href="/forgot-password">Forgot password?</TextLink>
                </p>
                <p>
                    Don't have an account? <TextLink href="/register">Create account</TextLink>
                </p>
            </div>
        </AuthLayout>
    );
}
