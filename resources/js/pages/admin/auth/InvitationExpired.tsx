import { Head } from '@inertiajs/react';

import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

export default function InvitationExpired() {
    const t = useTranslate();

    return (
        <AuthLayout
            title={t('This link is no longer valid')}
            intro={t('The invitation was already used or has expired. Ask a super admin for a new one.')}
        >
            <Head title={t('This link is no longer valid')} />
        </AuthLayout>
    );
}
