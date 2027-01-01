import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import DirectoryFilters from '../../../components/admin/DirectoryFilters';
import ReasonField from '../../../components/admin/ReasonField';
import { Button, buttonClass, ConfirmDialog, Notice, Sheet } from '../../../components/ui';
import StatusBadge from '../../../components/admin/StatusBadge';
import AdminLayout from '../../../layouts/AdminLayout';
import PageHeader from '../../../components/admin/PageHeader';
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

const labels = { pending: 'Pending', active: 'Active', disabled: 'Disabled' };

export default function Index({
    vendors,
    filters,
    countries,
    categories,
    statuses,
    errors,
}: {
    vendors: Pagination<VendorRow> | VendorRow[];
    filters: DirectoryFilter;
    countries: DirectoryCountry[];
    categories: DirectoryCategory[];
    statuses: DirectoryStatus[];
    errors: Record<string, string>;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const can = useCan();
    const { status: notice } = usePage<{ status?: string | null }>().props;
    const [selected, setSelected] = useState<number[]>([]);
    const [bulk, setBulk] = useState<'selected' | 'all' | null>(null);
    const [reason, setReason] = useState('');
    const [processing, setProcessing] = useState(false);
    const page = Array.isArray(vendors) ? null : vendors;
    const rows = page ? page.data : [];

    // The vendor's page links back here with the same filters.
    useEffect(() => {
        window.sessionStorage.setItem('adminVendorsList', window.location.pathname + window.location.search);
    });

    // A new page or a new filter starts with nothing ticked.
    useEffect(() => setSelected([]), [vendors]);

    const total = page ? page.total : 0;
    const canRemind = can('vendors.send_reminder') && filters.status === 'pending';
    const showBar = canRemind && (selected.length > 0 || total > 0);
    const sent = {
        country: filters.country,
        status: filters.status,
        category: filters.category ?? '',
        created_before: filters.created_before,
        search: filters.search,
    };

    const toggle = (id: number) =>
        setSelected((current) => (current.includes(id) ? current.filter((x) => x !== id) : [...current, id]));

    const close = () => {
        setBulk(null);
        setReason('');
    };

    const confirm = () => {
        setProcessing(true);
        const data = bulk === 'all' ? { ...sent, all_matching: '1', reason } : { ...sent, ids: selected, reason };

        router.post('/admin/vendors/reminders', data, {
            preserveScroll: true,
            onSuccess: close,
            onError: (problems: Record<string, string>) => {
                if (!problems.reason) close();
            },
            onFinish: () => setProcessing(false),
        });
    };

    return (
        <AdminLayout>
            <Head title={t('Vendors')} />

            <PageHeader title={t('Vendors')} />

            {notice && <Notice className="mt-6">{notice}</Notice>}

            <DirectoryFilters countries={countries} filters={filters} statuses={statuses} categories={categories} />

            {showBar && (
                <div className="mt-6 flex flex-wrap items-center gap-3 rounded-2xl border border-edge p-4">
                    {selected.length > 0 && (
                        <Button type="button" onClick={() => setBulk('selected')}>
                            {t('Send reminder to :count selected', { count: selected.length })}
                        </Button>
                    )}
                    {total > 0 && (
                        <Button type="button" variant="secondary" onClick={() => setBulk('all')}>
                            {t('Send reminder to all :total matching (the oldest 100)', { total })}
                        </Button>
                    )}
                </div>
            )}

            {countries.length === 0 ? (
                <p className="mt-8 text-base text-muted">{t('No country is supported yet.')}</p>
            ) : !page ? (
                <p className="mt-8 text-base text-muted">
                    {errors.country ?? t('Choose a country to see its vendors.')}
                </p>
            ) : (
                <Sheet className="mt-8 !p-0">
                    {rows.length === 0 ? (
                        <p className="p-6 text-base text-muted">{t('No vendors match these filters.')}</p>
                    ) : (
                        <ul className="divide-y divide-line">
                            {rows.map((vendor) => (
                                <li key={vendor.id} className="flex items-center hover:bg-surface">
                                    {canRemind && (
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
                                        <StatusBadge status={vendor.status} label={t(labels[vendor.status])} />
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

            <ConfirmDialog
                open={bulk !== null}
                title={t('Send activation reminders?')}
                description={
                    bulk === 'all'
                        ? t('Send a reminder to :count vendors?', { count: Math.min(total, 100) })
                        : t('Send reminder to :count selected', { count: selected.length })
                }
                confirmLabel={t('Send reminder')}
                processing={processing}
                onConfirm={confirm}
                onCancel={close}
            >
                <ReasonField value={reason} onChange={setReason} error={errors.reason} />
            </ConfirmDialog>
        </AdminLayout>
    );
}
