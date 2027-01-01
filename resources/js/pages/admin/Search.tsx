import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { useStatusLabel } from '../../components/admin/AppointmentDetail';
import { Sheet } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import PageHeader from '../../components/admin/PageHeader';
import { useAdminTime, useCan } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';
import type { UserRow } from '../../types/adminDirectory';
import type { AppointmentRow } from '../../types/adminUser';
import type { VendorRow } from '../../types/adminVendor';

type Results = {
    users: Pick<UserRow, 'id' | 'name' | 'email' | 'email_verified_at' | 'blocked_at'>[];
    vendors: Pick<VendorRow, 'id' | 'name' | 'email' | 'status'>[];
    appointment: AppointmentRow | null;
};

function Group({ title, empty, children }: { title: string; empty: boolean; children: ReactNode }) {
    const t = useTranslate();

    return (
        <section className="mt-8">
            <h2 className="font-display text-2xl font-bold">{title}</h2>
            <Sheet className="mt-3 !p-0">
                {empty ? (
                    <p className="p-6 text-base text-muted">{t('Nothing found.')}</p>
                ) : (
                    <ul className="divide-y divide-line">{children}</ul>
                )}
            </Sheet>
        </section>
    );
}

const statusLabels = { pending: 'Pending', active: 'Active', disabled: 'Disabled' };

const rowClass = 'flex flex-wrap items-center gap-3 p-4 hover:bg-surface sm:px-6';

export default function Search({
    q,
    results,
    errors,
}: {
    q: string;
    results: Results | null;
    errors: Record<string, string>;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const can = useCan();
    const statusLabel = useStatusLabel();
    const numeric = /^\d+$/.test(q);

    return (
        <AdminLayout>
            <Head title={t('Search')} />

            <PageHeader
                title={t('Search')}
                description={t(
                    'Find a user or vendor by name or email, or an appointment by its number, in every country.',
                )}
            />
            {errors.q && (
                <p role="alert" className="mt-4 text-base font-semibold text-danger">
                    {errors.q}
                </p>
            )}

            {results && (
                <>
                    {can('users.view') && (
                        <Group title={t('Users')} empty={results.users.length === 0}>
                            {results.users.map((user) => (
                                <li key={user.id}>
                                    <Link href={`/admin/users/${user.id}`} className={rowClass}>
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate font-semibold">{user.name}</span>
                                            <span className="block truncate text-sm text-muted">{user.email}</span>
                                        </span>
                                        {user.blocked_at && <span className="text-sm text-muted">{t('Blocked')}</span>}
                                        {!user.email_verified_at && (
                                            <span className="text-sm text-muted">{t('Not activated')}</span>
                                        )}
                                    </Link>
                                </li>
                            ))}
                        </Group>
                    )}

                    {can('vendors.view') && (
                        <Group title={t('Vendors')} empty={results.vendors.length === 0}>
                            {results.vendors.map((vendor) => (
                                <li key={vendor.id}>
                                    <Link href={`/admin/vendors/${vendor.id}`} className={rowClass}>
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate font-semibold">{vendor.name}</span>
                                            <span className="block truncate text-sm text-muted">{vendor.email}</span>
                                        </span>
                                        <span className="text-sm text-muted">{t(statusLabels[vendor.status])}</span>
                                    </Link>
                                </li>
                            ))}
                        </Group>
                    )}

                    {can('appointments.view') && numeric && (
                        <Group title={t('Appointment')} empty={!results.appointment}>
                            {results.appointment && (
                                <li>
                                    <Link
                                        href={`/admin/vendors/${results.appointment.vendor_id}/appointments/${results.appointment.id}`}
                                        className={rowClass}
                                    >
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate font-semibold">
                                                #{results.appointment.id} · {results.appointment.vendor_name}
                                            </span>
                                            <span className="block truncate text-sm text-muted">
                                                {time.dateTime(results.appointment.starts_at)} ·{' '}
                                                {results.appointment.service_name ?? '—'}
                                            </span>
                                        </span>
                                        <span className="rounded-full border border-edge px-3 py-1 text-xs font-semibold">
                                            {statusLabel(results.appointment.status)}
                                        </span>
                                    </Link>
                                </li>
                            )}
                        </Group>
                    )}
                </>
            )}
        </AdminLayout>
    );
}
