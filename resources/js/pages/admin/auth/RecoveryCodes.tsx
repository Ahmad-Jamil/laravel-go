import { Head } from '@inertiajs/react';

import { Notice, TextLink } from '../../../components/ui';
import AuthLayout from '../../../layouts/AuthLayout';
import { useTranslate } from '../../../lib/i18n';

export default function RecoveryCodes({ codes }: { codes: string[] }) {
    const t = useTranslate();

    return (
        <AuthLayout
            title={t('Your recovery codes')}
            intro={t('Keep these codes somewhere safe. Each one works once if you lose your phone.')}
        >
            <Head title={t('Your recovery codes')} />

            <Notice className="mb-6">{t('These codes are shown only once.')}</Notice>

            <ul className="grid grid-cols-2 gap-3 font-mono text-lg" dir="ltr">
                {codes.map((code) => (
                    <li key={code}>{code}</li>
                ))}
            </ul>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/admin/login">{t('Continue to admin login')}</TextLink>
            </p>
        </AuthLayout>
    );
}
