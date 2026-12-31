import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import DirectoryFilters from '../../../components/admin/DirectoryFilters';
import { Button, buttonClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useAdminTime, useCan } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type {
    DirectoryCategory,
    DirectoryCountry,
    DirectoryFilter,
    DirectoryStatus,
    Pagination,
} from '../../../types/adminDirectory';
import type { VendorRow } from '../../../types/adminVendor';

const dots = { pending: 'bg-saffron', active: 'bg-success', disabled: 'bg-muted' };
const labels = { pending: 'Pending', active: 'Active', disabled: 'Disabled' };

export default function Index({
    vendors,
    filters,
    countries,
    categories,
    statuses,
}: {
    vendors: Pagination<VendorRow> | VendorRow[];
    filters: DirectoryFilter;
    countries: DirectoryCountry[];
    categories: DirectoryCategory[];
    statuses: DirectoryStatus[];
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const can = useCan();
    const { status: notice } = usePage<{ status?: string | null }>().props;
    const [selected, setSelected] = useState<number[]>([]);
    const page = Array.isArray(vendors) ? null : vendors;
    const rows = page ? page.data : [];

    // The vendor's page links back here with the same filters.
    useEffect(() => {
        window.sessionStorage.setItem('adminVendorsList', window.location.pathname + window.location.search);
    });

    // A new page or a new filter starts with nothing ticked.
    useEffect(() => setSelected([]), [vendors]);

    const total = page ? page.total : 0;
    const showBar =
        can('vendors.send_reminder') &&
        filters.activated === 'no' &&
        (selected.length > 0 || filters.created_before !== '');
    const sent = {
        country: filters.country,
        activated: filters.activated,
        status: filters.status ?? '',
        category: filters.category ?? '',
        created_before: filters.created_before,
        search: filters.search,
    };

    const toggle = (id: number) =>
        setSelected((current) => (current.includes(id) ? current.filter((x) => x !== id) : [...current, id]));

    const sendSelected = () =>
        router.post('/admin/vendors/reminders', { ...sent, ids: selected }, { preserveScroll: true });

    const sendAll = () => {
        const count = Math.min(total, 100);
        if (window.confirm(t('Send a reminder to :count vendors?', { count }))) {
            router.post('/admin/vendors/reminders', { ...sent, all_matching: '1' }, { preserveScroll: true });
        }
    };

    return (
        <AdminLayout>
            <Head title={t('Vendors')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Vendors')}</h1>

            {notice && <Notice className="mt-6">{notice}</Notice>}

            <DirectoryFilters countries={countries} filters={filters} statuses={statuses} categories={categories} />

            {showBar && (
                <div className="mt-6 flex flex-wrap items-center gap-3 rounded-2xl border border-edge p-4">
                    {selected.length > 0 && (
                        <Button type="button" onClick={sendSelected}>
                            {t('Send reminder to :count selected', { count: selected.length })}
                        </Button>
                    )}
                    {filters.created_before !== '' && total > 0 && (
                        <Button type="button" variant="secondary" onClick={sendAll}>
                            {t('Send reminder to all :total matching (the oldest 100)', { total })}
                        </Button>
                    )}
                </div>
            )}

            {!page ? (
                !filters.country && (
                    <p className="mt-8 text-base text-muted">{t('Choose a country to see its vendors.')}</p>
                )
            ) : (
                <Sheet className="mt-8 !p-0">
                    {rows.length === 0 ? (
                        <p className="p-6 text-base text-muted">{t('No vendors match these filters.')}</p>
                    ) : (
                        <ul className="divide-y divide-line">
                            {rows.map((vendor) => (
                                <li key={vendor.id} className="flex items-center hover:bg-surface">
                                    {can('vendors.send_reminder') && filters.activated === 'no' && (
                                        <input
                                            type="checkbox"
                                            aria-label={t('Select :name', { name: vendor.name })}
                                            checked={selected.includes(vendor.id)}
                                            onChange={() => toggle(vendor.id)}
                                            disabled={vendor.email_verified_at !== null}
                                            className="ms-4 size-4 shrink-0 sm:ms-6"
                                        />
                                    )}
                                    <Link
                                        href={`/admin/vendors/${vendor.id}`}
                                        className="flex min-w-0 flex-1 flex-wrap items-center gap-4 p-4 sm:px-6"
                                    >
                                        <div className="min-w-0 flex-1">
                                            <p className="truncate font-semibold">{vendor.name}</p>
                                            <p className="truncate text-sm text-muted">
                                                {vendor.category ? t(vendor.category) : '—'} · {vendor.email} ·{' '}
                                                {t('Registered :date', { date: time.date(vendor.created_at) })}
                                            </p>
                                            {vendor.status === 'disabled' && (
                                                <p className="text-sm text-muted">
                                                    {vendor.disabled_at
                                                        ? t('Disabled on :date by :admin: :reason', {
                                                              date: time.dateTime(vendor.disabled_at),
                                                              admin: vendor.disabled_by ?? '—',
                                                              reason: vendor.disabled_reason ?? '—',
                                                          })
                                                        : t('Disabled before records were kept.')}
                                                </p>
                                            )}
                                            {!vendor.email_verified_at && (
                                                <p className="truncate text-sm text-muted">
                                                    {vendor.reminders.count === 0 || !vendor.reminders.last_at
                                                        ? t('Never reminded')
                                                        : `${t('Reminders: :count', { count: vendor.reminders.count })} · ${t('Last: :date', { date: time.date(vendor.reminders.last_at) })}`}
                                                </p>
                                            )}
                                        </div>
                                        <span className="inline-flex items-center gap-1.5 text-base font-semibold">
                                            <span
                                                aria-hidden="true"
                                                className={`size-2.5 rounded-full ${dots[vendor.status]}`}
                                            />
                                            {t(labels[vendor.status])}
                                        </span>
                                        <span className="rounded-full border border-edge px-3 py-1 text-xs font-semibold">
                                            {vendor.email_verified_at ? t('Activated') : t('Not activated')}
                                        </span>
                                    </Link>
                                    <Link
                                        href={`/admin/users/${vendor.owner_id}`}
                                        className="me-4 shrink-0 text-sm underline sm:me-6"
                                    >
                                        {t('Owner: :name', { name: vendor.owner_name })}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </Sheet>
            )}

            {page && page.last_page > 1 && (
                <nav aria-label={t('Pages')} className="mt-6 flex items-center justify-between gap-3">
                    {page.prev_page_url ? (
                        <Link href={page.prev_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Previous')}
                        </Link>
                    ) : (
                        <span />
                    )}

                    <span className="text-sm text-muted">
                        {t('Page :page of :pages', { page: page.current_page, pages: page.last_page })}
                    </span>

                    {page.next_page_url ? (
                        <Link href={page.next_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Next')}
                        </Link>
                    ) : (
                        <span />
                    )}
                </nav>
            )}
        </AdminLayout>
    );
}
