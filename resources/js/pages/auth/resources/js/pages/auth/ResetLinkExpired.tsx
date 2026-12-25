import { Head, Link } from '@inertiajs/react';

export default function ResetLinkExpired() {
    return (
        <>
            <Head title="Reset Link Expired" />

            <div className="min-h-screen flex items-center justify-center bg-gray-50 px-4 py-12">
                <div className="w-full max-w-md">
                    <div className="bg-white shadow-sm rounded-2xl border border-gray-200 p-8 text-center">
                        <div className="text-4xl mb-5">⏱️</div>

                        <h1 className="text-2xl font-bold text-gray-900">
                            Reset link expired
                        </h1>

                        <p className="mt-4 text-sm text-gray-600">
                            This password reset link is invalid, expired,
                            or has already been used.
                        </p>

                        <Link
                            href="/forgot-password"
                            className="mt-7 inline-block w-full rounded-lg bg-indigo-600 px-4 py-3 text-sm font-semibold text-white hover:bg-indigo-700 transition"
                        >
                            Request a new reset link
                        </Link>

                        <p className="mt-6 text-sm text-gray-600">
                            <Link
                                href="/login"
                                className="font-semibold text-indigo-600 hover:text-indigo-700"
                            >
                                Back to login
                            </Link>
                        </p>
                    </div>
                </div>
            </div>
        </>
    );
}