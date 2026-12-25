import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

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
        <>
            <Head title="Sign In" />

            <div className="min-h-screen flex items-center justify-center bg-gray-50 px-4 py-12">
                <div className="w-full max-w-md">
                    <div className="text-center mb-8">
                        <h1 className="text-3xl font-bold text-gray-900">
                            Welcome back
                        </h1>
                        <p className="mt-2 text-sm text-gray-600">
                            Sign in to continue to your account.
                        </p>
                    </div>

                    {status && (
                        <div className="mb-4 rounded-lg border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                            {status}
                        </div>
                    )}

                    <div className="bg-white shadow-sm rounded-2xl border border-gray-200 p-8">
                        <form onSubmit={submit} className="space-y-5">
                            {/* Email */}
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

                            {/* Password */}
                            <div>
                                <label
                                    htmlFor="password"
                                    className="block text-sm font-medium text-gray-700 mb-1"
                                >
                                    Password
                                </label>

                                <input
                                    id="password"
                                    type="password"
                                    autoComplete="current-password"
                                    value={data.password}
                                    onChange={(e) =>
                                        setData('password', e.target.value)
                                    }
                                    className="w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm focus:border-indigo-500 focus:ring-2 focus:ring-indigo-200 outline-none"
                                    placeholder="Enter your password"
                                    required
                                />

                                {errors.password && (
                                    <p className="mt-1 text-sm text-red-600">
                                        {errors.password}
                                    </p>
                                )}
                            </div>

                            {/* Submit */}
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-indigo-600 px-4 py-3 text-sm font-semibold text-white hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2 disabled:opacity-50 transition"
                            >
                                {processing ? 'Signing in...' : 'Sign in'}
                            </button>
                        </form>
                        <div className="mt-5 text-left flex justify-between items-center">
                            <Link
                                href="/forgot-password"
                                className="text-sm font-semibold text-indigo-600 hover:text-indigo-700"
                            >
                                Forgot password?
                            </Link>
                        </div>

                        <p className="mt-4 text-left text-sm text-gray-600">
                            Don't have an account?{' '}
                            <Link
                                href="/register"
                                className="font-semibold text-indigo-600 hover:text-indigo-700"
                            >
                                Create an account
                            </Link>
                        </p>
                    </div>

                    <p className="mt-6 text-center text-xs text-gray-500">
                        By signing in, you agree to our Terms of Service and
                        Privacy Policy.
                    </p>
                </div>
            </div>
        </>
    );
}