import { Head, Link } from '@inertiajs/react';

import { buttonClass, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';
import { useTranslate } from '../../lib/i18n';

export default function ResetLinkExpired() {
    const t = useTranslate();

    return (
        <AuthLayout
            title={t('Reset link expired')}
            intro={t('This password reset link is invalid, expired, or has already been used.')}
        >
            <Head title={t('Reset link expired')} />

            <Link href="/forgot-password" className={buttonClass('primary', 'md', true)}>
                {t('Request a new reset link')}
            </Link>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/login">{t('Back to login')}</TextLink>
            </p>
        </AuthLayout>
    );
}
