import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button, buttonClass, Notice, Sheet } from '../../components/ui';
import CriticalActionDialog from '../../components/admin/CriticalActionDialog';
import AdminLayout from '../../layouts/AdminLayout';
import { useAdminTime } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';
import type { Category } from '../../types/vendor';

type Vendor = {
    id: number;
    name: string;
    email: string;
    status: 'pending' | 'active' | 'disabled';
    category?: Category;
    disabled_at: string | null;
    disabled_by: string | null;
    disabled_reason: string | null;
};

type VendorsProps = {
    vendors: {
        data: Vendor[];
        current_page: number;
        last_page: number;
        total: number;
        prev_page_url: string | null;
        next_page_url: string | null;
    };
};

const dots = { pending: 'bg-saffron', active: 'bg-success', disabled: 'bg-muted' };
const labels = { pending: 'Pending', active: 'Active', disabled: 'Disabled' };

export default function Vendors({ vendors }: VendorsProps) {
    const t = useTranslate();
    const time = useAdminTime();
    const { status, errors } = usePage<{ status?: string | null; errors: Record<string, string> }>().props;
    const [disabling, setDisabling] = useState<Vendor | null>(null);
    const [processing, setProcessing] = useState(false);

    const disable = (confirmation: { reason: string; code: string }) => {
        if (!disabling) return;
        setProcessing(true);
        router.post(`/admin/vendors/${disabling.id}/disabled`, confirmation, {
            preserveScroll: true,
            onSuccess: () => setDisabling(null),
            onFinish: () => setProcessing(false),
        });
    };

    return (
        <AdminLayout>
            <Head title={t('Vendors')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Vendors')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8 !p-0">
                {vendors.data.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('No vendors yet.')}</p>
                ) : (
                    <ul className="divide-y divide-line">
                        {vendors.data.map((vendor) => (
                            <li key={vendor.id} className="flex flex-wrap items-center gap-4 p-4 sm:px-6">
                                <div className="min-w-0 flex-1">
                                    <p className="truncate font-semibold">{vendor.name}</p>
                                    <p className="truncate text-sm text-muted">
                                        {vendor.category ? t(vendor.category.name) : '—'} · {vendor.email}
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
                                </div>

                                <span className="inline-flex items-center gap-1.5 text-base font-semibold">
                                    <span
                                        aria-hidden="true"
                                        className={`size-2.5 rounded-full ${dots[vendor.status]}`}
                                    />
                                    {t(labels[vendor.status])}
                                </span>

                                {vendor.status === 'disabled' ? (
                                    <Button
                                        size="sm"
                                        variant="secondary"
                                        onClick={() =>
                                            router.delete(`/admin/vendors/${vendor.id}/disabled`, {
                                                preserveScroll: true,
                                            })
                                        }
                                    >
                                        {t('Enable')}
                                    </Button>
                                ) : (
                                    <Button size="sm" variant="danger" onClick={() => setDisabling(vendor)}>
                                        {t('Disable')}
                                    </Button>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </Sheet>

            <CriticalActionDialog
                open={disabling !== null}
                title={t('Disable this vendor?')}
                description={t(
                    'The vendor disappears from the site and its upcoming appointments are cancelled. Customers are told.',
                )}
                confirmLabel={t('Disable vendor')}
                processing={processing}
                errors={errors}
                onConfirm={disable}
                onCancel={() => setDisabling(null)}
            />

            {vendors.last_page > 1 && (
                <nav aria-label={t('Pages')} className="mt-6 flex items-center justify-between gap-3">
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
        </AdminLayout>
    );
}
