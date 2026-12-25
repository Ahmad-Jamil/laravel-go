import { Head } from '@inertiajs/react';

import VendorForm from '../../components/VendorForm';
import type { Category, Country, Language, Vendor } from '../../types/vendor';

type CreateProps = {
    vendor: Vendor | null;
    logo_url: string | null;
    sin_masked?: string | null;
    categories: Category[];
    countries: Country[];
    languages: Language[];
};

export default function Create({ vendor, logo_url, sin_masked, categories, countries, languages }: CreateProps) {
    return (
        <>
            <Head title="Create vendor" />

            <div className="min-h-screen bg-gray-50 px-4 py-12">
                <div className="mx-auto w-full max-w-2xl space-y-6">
                    <div>
                        <h1 className="text-3xl font-bold text-gray-900">Create vendor</h1>
                        <p className="mt-1 text-sm text-gray-600">Register your business or service to appear in search.</p>
                    </div>

                    <VendorForm
                        vendor={vendor}
                        logoUrl={logo_url}
                        sinMasked={sin_masked ?? null}
                        categories={categories}
                        countries={countries}
                        languages={languages}
                    />
                </div>
            </div>
        </>
    );
}
