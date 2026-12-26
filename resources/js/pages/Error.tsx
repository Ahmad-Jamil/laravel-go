import { Head, Link } from '@inertiajs/react';

import { buttonClass } from '../components/ui';
import AppLayout from '../layouts/AppLayout';
import { useTranslate } from '../lib/i18n';

type ErrorProps = {
    error: {
        message: string;
        status: number;
    };
};

export default function Error({ error }: ErrorProps) {
    const t = useTranslate();

    return (
        <AppLayout>
            <Head title={t('Error :status', { status: error.status })} />

            <section className="py-6 sm:py-14">
                <p className="font-display text-7xl font-bold leading-none text-lapis sm:text-8xl">{error.status}</p>
                <h1 className="mt-6 max-w-[24ch] font-display text-3xl font-bold sm:text-4xl">{t(error.message)}</h1>
                <Link href="/" className={`${buttonClass('primary')} mt-8`}>
                    {t('Back to home')}
                </Link>
            </section>
        </AppLayout>
    );
}
