import { usePage } from '@inertiajs/react';

import LegalDocument from '../../components/LegalDocument';
import { useTranslate } from '../../lib/i18n';

export default function Privacy() {
    const t = useTranslate();
    const { name } = usePage<{ name: string }>().props;
    const app = { app: name };

    return (
        <LegalDocument
            title={t('Privacy Policy')}
            intro={t('What :app keeps about you, and why.', app)}
            sections={[
                {
                    title: t('What we collect'),
                    body: t(
                        'Your name, email, country and password (stored as a hash), the optional details you add to your profile and, for vendors, the business details you enter. We also record the time, IP address and browser of each login.',
                    ),
                },
                {
                    title: t('How we use it'),
                    body: t(
                        'To run your account, send verification and password emails, show your vendor listing and keep the service secure.',
                    ),
                },
                {
                    title: t('What others see'),
                    body: t(
                        "A vendor's details are shown to customers while the vendor is active. Its business email and phone are public only when the vendor chooses so. A tax number (SIN) is stored encrypted and is never shown.",
                    ),
                },
                {
                    title: t('Reviews and ratings'),
                    body: t(
                        'A review you write is shown on the vendor’s page with your first name and the initial of your last name. If you delete your account it stays, without your name. A vendor can also rate a customer after an appointment: this rating is anonymous, is used only to show an average to vendors, and is never used to block you or refuse a booking by itself. You are shown the average once at least three vendors have rated you. To ask what is held about you, or to challenge a rating, contact us.',
                    ),
                },
                {
                    title: t('Cookies'),
                    body: t(
                        'We use a session cookie to keep you signed in, and a longer "remember me" cookie only when you ask for it.',
                    ),
                },
                {
                    title: t('Your choices'),
                    body: t(
                        'You can edit your details, remove your profile picture and delete your account and its data at any time from your profile.',
                    ),
                },
            ]}
        />
    );
}
