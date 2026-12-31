import { Head } from '@inertiajs/react';

import { TextLink } from '../../../components/ui';
import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

export default function ResetExpired() {
    const t = useTranslate();

    return (
        <AuthLayout
            title={t('This link is no longer valid')}
            intro={t('The reset link was already used or has expired.')}
        >
            <Head title={t('This link is no longer valid')} />

            <p className="text-base">
                <TextLink href="/admin/forgot-password">{t('Ask for a new link')}</TextLink>
            </p>
        </AuthLayout>
    );
}
