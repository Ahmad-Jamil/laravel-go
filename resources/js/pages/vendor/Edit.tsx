import { Head } from '@inertiajs/react';

import VendorForm from '../../components/VendorForm';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';
import type { Category, Country, Language, Vendor } from '../../types/vendor';

type EditProps = {
    vendor: Vendor | null;
    logo_url: string | null;
    sin_masked?: string | null;
    categories: Category[];
    countries: Country[];
    languages: Language[];
};

export default function Edit({ vendor, logo_url, sin_masked, categories, countries, languages }: EditProps) {
    const t = useTranslate();

    return (
        <AppLayout width="form">
            <Head title={t('Edit vendor')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Edit vendor')}</h1>
            <p className="mt-3 max-w-[48ch] text-base text-muted">{t('Update your vendor details.')}</p>

            <div className="mt-8">
                <VendorForm
                    vendor={vendor}
                    logoUrl={logo_url}
                    sinMasked={sin_masked ?? null}
                    categories={categories}
                    countries={countries}
                    languages={languages}
                />
            </div>
        </AppLayout>
    );
}
