import { Head, useForm, usePage } from '@inertiajs/react';

import { Button, Notice } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

interface Props {
    email: string;
}

export default function VerifyEmail({ email }: Props) {
    const { post, processing } = useForm({});
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AuthLayout title="Verify email" intro="We've sent a verification link to:">
            <Head title="Verify Email" />

            <p className="break-all rounded-lg border border-dashed border-edge bg-paper px-3 py-2.5 text-lg font-semibold">{email}</p>

            <p className="mt-5 text-base text-muted">
                Please check your inbox and click the link to activate your account.
            </p>

            {status && <Notice className="mt-5">{status}</Notice>}

            <Button
                block
                className="mt-6"
                onClick={() => post('/email/verification-notification')}
                disabled={processing}
            >
                {processing ? 'Sending...' : 'Resend verification email'}
            </Button>
        </AuthLayout>
    );
}
