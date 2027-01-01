import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import DirectoryFilters from '../../../components/admin/DirectoryFilters';
import ReasonField from '../../../components/admin/ReasonField';
import { Button, ConfirmDialog, Notice, Sheet } from '../../../components/ui';
import StatusBadge from '../../../components/admin/StatusBadge';
import AdminLayout from '../../../layouts/AdminLayout';
import { Pagination as PageLinks } from '../../../components/admin/DataTable';
import PageHeader from '../../../components/admin/PageHeader';
import { useAdminTime, useCan } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { DirectoryCountry, DirectoryFilter, Pagination, UserRow } from '../../../types/adminDirectory';

export default function Index({
    users,
    filters,
    countries,
    errors,
}: {
    users: Pagination<UserRow> | UserRow[];
    filters: DirectoryFilter;
    countries: DirectoryCountry[];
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
    const page = Array.isArray(users) ? null : users;
    const rows = page ? page.data : [];
    const chosen = page !== null;

    // The user's page links back here with the same filters.
    useEffect(() => {
        window.sessionStorage.setItem('adminUsersList', window.location.pathname + window.location.search);
    });

    // A new page or a new filter starts with nothing ticked.
    useEffect(() => setSelected([]), [users]);

    const total = page ? page.total : 0;
    const canRemind = can('users.send_reminder') && filters.status === 'not_activated';
    const showBar = canRemind && (selected.length > 0 || total > 0);
    const sent = {
        country: filters.country,
        status: filters.status,
        created_before: filters.created_before,
        search: filters.search,
    };
    const statuses = [
        { value: 'activated', label: t('Activated') },
        { value: 'not_activated', label: t('Not activated') },
        { value: 'blocked', label: t('Blocked') },
        { value: 'suspended', label: t('Suspended') },
    ];
    const statusLabel = {
        activated: t('Activated'),
        not_activated: t('Not activated'),
        blocked: t('Blocked'),
        suspended: t('Suspended'),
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

        router.post('/admin/users/reminders', data, {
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
            <Head title={t('Users')} />

            <PageHeader title={t('Users')} />

            {notice && <Notice className="mt-6">{notice}</Notice>}

            <DirectoryFilters countries={countries} filters={filters} statuses={statuses} />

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
            ) : !chosen ? (
                <p className="mt-8 text-base text-muted">{errors.country ?? t('Choose a country to see its users.')}</p>
            ) : (
                <Sheet className="mt-8 !p-0">
                    {rows.length === 0 ? (
                        <p className="p-6 text-base text-muted">{t('No users match these filters.')}</p>
                    ) : (
                        <ul className="divide-y divide-line">
                            {rows.map((user) => (
                                <li key={user.id} className="flex items-center hover:bg-surface">
                                    {canRemind && (
                                        <input
                                            type="checkbox"
                                            aria-label={t('Select :name', { name: user.name })}
                                            checked={selected.includes(user.id)}
                                            onChange={() => toggle(user.id)}
                                            disabled={user.status !== 'not_activated'}
                                            className="ms-4 size-4 shrink-0 sm:ms-6"
                                        />
                                    )}
                                    <Link
                                        href={`/admin/users/${user.id}`}
                                        className="flex min-w-0 flex-1 flex-wrap items-center gap-4 p-4 sm:px-6"
                                    >
                                        <div className="min-w-0 flex-1">
                                            <p className="truncate font-semibold">{user.name}</p>
                                            <p className="truncate text-sm text-muted">
                                                {user.email} ·{' '}
                                                {t('Registered :date', { date: time.date(user.created_at) })}
                                            </p>
                                            {user.status === 'not_activated' && (
                                                <p className="truncate text-sm text-muted">
                                                    {user.reminders.count === 0 || !user.reminders.last_at
                                                        ? t('Never reminded')
                                                        : `${t('Reminders: :count', { count: user.reminders.count })} · ${t('Last: :date', { date: time.date(user.reminders.last_at) })}`}
                                                </p>
                                            )}
                                        </div>
                                        <StatusBadge status={user.status} label={statusLabel[user.status]} />
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </Sheet>
            )}

            {page && <PageLinks page={page} className="mt-6" />}

            <ConfirmDialog
                open={bulk !== null}
                title={t('Send activation reminders?')}
                description={
                    bulk === 'all'
                        ? t('Send a reminder to :count users?', { count: Math.min(total, 100) })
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
