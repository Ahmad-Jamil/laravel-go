import { Head, Link } from '@inertiajs/react';

import { buttonClass } from '../../components/ui';
import VendorCard from '../../components/VendorCard';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';
import type { VendorCard as Card } from '../../types/vendor';

export default function Index({ vendors }: { vendors: Card[] }) {
    const t = useTranslate();

    return (
        <AppLayout>
            <Head title={t('Favourites')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Favourites')}</h1>

            {vendors.length === 0 ? (
                <div className="mt-8 space-y-4">
                    <p className="text-lg text-muted">
                        {t("No favourites yet. Press Favourite on a vendor's page to keep it here.")}
                    </p>
                    <Link href="/vendors" className={buttonClass('primary')}>
                        {t('Find a vendor')}
                    </Link>
                </div>
            ) : (
                <ul className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {vendors.map((vendor) => (
                        <li key={vendor.id}>
                            <VendorCard vendor={vendor} />
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
