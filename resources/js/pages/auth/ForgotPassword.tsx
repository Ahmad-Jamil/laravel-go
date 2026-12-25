import { Head, Link, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';
import { useState } from 'react';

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
        <>
            <Head title="Forgot Password" />

            <div className="min-h-screen flex items-center justify-center bg-gray-50 px-4 py-12">
                <div className="w-full max-w-md">
                    <div className="text-center mb-8">
                        <h1 className="text-3xl font-bold text-gray-900">
                            Forgot your password?
                        </h1>

                        <p className="mt-2 text-sm text-gray-600">
                            Enter your email address and we'll send you a link
                            to reset your password.
                        </p>
                    </div>

                    <div className="bg-white shadow-sm rounded-2xl border border-gray-200 p-8">
                        <form onSubmit={submit} className="space-y-5">
                            <div>
                                <label
                                    htmlFor="email"
                                    className="block text-sm font-medium text-gray-700 mb-1"
                                >
                                    Email address
                                </label>

                                <input
                                    id="email"
                                    type="email"
                                    autoComplete="email"
                                    autoFocus
                                    value={data.email}
                                    onChange={(e) =>
                                        setData('email', e.target.value)
                                    }
                                    className="w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm focus:border-indigo-500 focus:ring-2 focus:ring-indigo-200 outline-none"
                                    placeholder="you@example.com"
                                    required
                                />

                                {errors.email && (
                                    <p className="mt-1 text-sm text-red-600">
                                        {errors.email}
                                    </p>
                                )}
                            </div>

                            {submitted && (
                                <div className="rounded-lg bg-green-50 border border-green-200 p-3">
                                    <p className="text-sm text-green-700">
                                        If that email has an account, we've
                                        sent it a password reset link.
                                        Please check your inbox.
                                    </p>
                                </div>
                            )}

                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-indigo-600 px-4 py-3 text-sm font-semibold text-white hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2 disabled:opacity-50 transition"
                            >
                                {processing
                                    ? 'Sending...'
                                    : 'Send password reset link'}
                            </button>
                        </form>

                        <p className="mt-6 text-center text-sm text-gray-600">
                            Remember your password?{' '}
                            <Link
                                href="/login"
                                className="font-semibold text-indigo-600 hover:text-indigo-700"
                            >
                                Sign in
                            </Link>
                        </p>
                    </div>
                </div>
            </div>
        </>
    );
}