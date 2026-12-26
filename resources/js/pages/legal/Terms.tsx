import { usePage } from '@inertiajs/react';

import LegalDocument from '../../components/LegalDocument';
import { useTranslate } from '../../lib/i18n';

export default function Terms() {
    const t = useTranslate();
    const { name } = usePage<{ name: string }>().props;
    const app = { app: name };

    return (
        <LegalDocument
            title={t('Terms of Service')}
            intro={t('The rules for using :app, in plain language.', app)}
            sections={[
                {
                    title: t('Using :app', app),
                    body: t(
                        'By creating an account or using :app you agree to these terms. If you do not agree, please do not use the service.',
                        app,
                    ),
                },
                {
                    title: t('Your account'),
                    body: t(
                        'You are responsible for your account and for keeping your password safe. Give accurate details and keep them up to date.',
                    ),
                },
                {
                    title: t('Vendors'),
                    body: t(
                        'A vendor is responsible for the accuracy of its listing and its services. :app can disable a vendor that breaks these terms or misleads customers.',
                        app,
                    ),
                },
                {
                    title: t('Acceptable use'),
                    body: t(
                        'Do not misuse the service, try to reach other accounts, or upload content that is unlawful or that you have no right to share.',
                    ),
                },
                {
                    title: t('Ending your account'),
                    body: t(
                        'You can delete your account at any time from your profile. Deleting it removes your profile and your vendor.',
                    ),
                },
                {
                    title: t('Changes'),
                    body: t('We may update these terms. If you keep using :app after a change, you accept it.', app),
                },
            ]}
        />
    );
}
