import { Head, Link } from '@inertiajs/react';

import SearchForm from '../../components/SearchForm';
import { buttonClass, Sheet } from '../../components/ui';
import VendorCard from '../../components/VendorCard';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';
import type { Category, Paginated, SearchFilters, VendorCard as Card } from '../../types/vendor';

type IndexProps = {
    vendors: Paginated<Card>;
    filters: SearchFilters;
    categories: Category[];
    my_area: string | null;
};

export default function Index({ vendors, filters, categories, my_area }: IndexProps) {
    const t = useTranslate();

    return (
        <AppLayout>
            <Head title={t('Find a vendor')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Find a vendor')}</h1>

            <Sheet className="mt-8">
                <SearchForm filters={filters} categories={categories} myArea={my_area} />
            </Sheet>

            <p className="mt-8 text-base text-muted" role="status">
                {t(vendors.total === 1 ? ':count vendor found' : ':count vendors found', { count: vendors.total })}
            </p>

            {vendors.data.length > 0 && (
                <ul className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {vendors.data.map((vendor) => (
                        <li key={vendor.id}>
                            <VendorCard vendor={vendor} />
                        </li>
                    ))}
                </ul>
            )}

            {vendors.last_page > 1 && (
                <nav aria-label={t('Pages')} className="mt-8 flex items-center justify-between gap-3">
                    {vendors.prev_page_url ? (
                        <Link href={vendors.prev_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Previous')}
                        </Link>
                    ) : (
                        <span />
                    )}

                    <span className="text-sm text-muted">
                        {t('Page :page of :pages', { page: vendors.current_page, pages: vendors.last_page })}
                    </span>

                    {vendors.next_page_url ? (
                        <Link href={vendors.next_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Next')}
                        </Link>
                    ) : (
                        <span />
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
