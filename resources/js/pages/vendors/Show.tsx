import { Head, Link } from '@inertiajs/react';

import { Avatar, buttonClass, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';
import type { VendorCard } from '../../types/vendor';

type PublicVendor = VendorCard & {
    country: string;
    description: string | null;
    languages: string[];
    services: string[];
    booking_enabled: boolean;
    contact: { email: string; phone_prefix: string; phone: string } | null;
};

export default function Show({ vendor }: { vendor: PublicVendor }) {
    const t = useTranslate();
    const place = [vendor.area, vendor.city, vendor.country].filter(Boolean).join(', ');

    return (
        <AppLayout width="form">
            <Head title={vendor.name} />

            <Link href="/vendors" className="text-base font-semibold text-lapis underline underline-offset-4">
                {t('Back to search')}
            </Link>

            <Sheet className="mt-6">
                <div className="flex items-center gap-4">
                    <Avatar src={vendor.logo_url} name={vendor.name} size="lg" shape="square" />

                    <div className="min-w-0 flex-1">
                        <h1 className="font-display text-3xl font-bold leading-tight sm:text-4xl">{vendor.name}</h1>
                        <p className="mt-1 text-base text-muted">
                            {t(vendor.category)} · {t(vendor.type === 'company' ? 'Company' : 'Individual')}
                        </p>
                        <p className="text-base text-muted">{place}</p>
                    </div>
                </div>

                {vendor.description && (
                    <p className="mt-6 max-w-[60ch] whitespace-pre-line text-base">{vendor.description}</p>
                )}

                {vendor.services.length > 0 && (
                    <section className="mt-8">
                        <h2 className="font-display text-xl font-bold">{t('Services offered')}</h2>
                        <ul className="mt-3 flex flex-wrap gap-2">
                            {vendor.services.map((service) => (
                                <li key={service} className="rounded-full border border-line bg-paper px-3 py-1 text-base">
                                    {service}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}

                {vendor.languages.length > 0 && (
                    <section className="mt-8">
                        <h2 className="font-display text-xl font-bold">{t('Spoken languages')}</h2>
                        <p className="mt-2 text-base">{vendor.languages.join(', ')}</p>
                    </section>
                )}

                <section className="mt-8 border-t border-line pt-8">
                    <h2 className="font-display text-xl font-bold">{t('Contact')}</h2>

                    {vendor.contact ? (
                        <div className="mt-3 flex flex-wrap gap-3">
                            <a href={`mailto:${vendor.contact.email}`} className={buttonClass('secondary')} dir="ltr">
                                {vendor.contact.email}
                            </a>
                            <a
                                href={`tel:${vendor.contact.phone_prefix}${vendor.contact.phone}`}
                                className={buttonClass('secondary')}
                                dir="ltr"
                            >
                                {vendor.contact.phone_prefix} {vendor.contact.phone}
                            </a>
                        </div>
                    ) : (
                        <p className="mt-2 text-base text-muted">
                            {t('This vendor has not shared public contact details.')}
                        </p>
                    )}
                </section>
            </Sheet>
        </AppLayout>
    );
}
