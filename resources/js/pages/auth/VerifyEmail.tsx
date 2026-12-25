
import { Head, useForm, usePage } from '@inertiajs/react';

interface Props {
    email: string;
}

export default function VerifyEmail({ email }: Props) {
    const { post, processing } = useForm({});
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <>
            <Head title="Verify Email" />

            <div className="min-h-screen flex items-center justify-center bg-gray-50 px-4">
                <div className="w-full max-w-md rounded-2xl bg-white p-8 shadow-sm border border-gray-200 text-center">
                    <div className="mx-auto mb-5 flex h-14 w-14 items-center justify-center rounded-full bg-indigo-100 text-indigo-600 text-2xl">
                        ✉
                    </div>

                    <h1 className="text-2xl font-bold text-gray-900">
                        Verify your email
                    </h1>

                    <p className="mt-3 text-sm text-gray-600">
                        We've sent a verification link to:
                    </p>

                    <p className="mt-2 font-semibold text-gray-900">
                        {email}
                    </p>

                    <p className="mt-4 text-sm text-gray-500">
                        Please check your inbox and click the link to activate your account.
                    </p>

                    {status && (
                        <p className="mt-4 rounded-lg border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                            {status}
                        </p>
                    )}

                    <button
                        onClick={() => post('/email/verification-notification')}
                        disabled={processing}
                        className="mt-6 w-full rounded-lg bg-indigo-600 px-4 py-3 text-white font-semibold hover:bg-indigo-700 disabled:opacity-50"
                    >
                        {processing ? 'Sending...' : 'Resend verification email'}
                    </button>
                </div>
            </div>
        </>
    );
}
