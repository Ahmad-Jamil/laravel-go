import { Head, useForm, usePage } from '@inertiajs/react';

import { Button, Notice } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';
import { useTranslate } from '../../lib/i18n';

interface Props {
    email: string;
}

export default function VerificationLinkInvalid({ email }: Props) {
    const t = useTranslate();
    const { post, processing } = useForm({});
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AuthLayout
            title={t('This link is invalid or has expired')}
            intro={t('Verification links work for 60 minutes, and only for the account they were sent to.')}
        >
            <Head title={t('This link is invalid or has expired')} />

            <p className="text-base text-muted">{t('We can send a new verification link to:')}</p>

            <p className="mt-2 break-all rounded-lg border border-dashed border-edge bg-paper px-3 py-2.5 text-lg font-semibold">
                {email}
            </p>

            {status && <Notice className="mt-5">{status}</Notice>}

            <Button
                block
                className="mt-6"
                onClick={() => post('/email/verification-notification')}
                disabled={processing}
            >
                {processing ? t('Sending...') : t('Resend verification email')}
            </Button>
        </AuthLayout>
    );
}
