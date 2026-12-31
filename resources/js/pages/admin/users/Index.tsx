import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import DirectoryFilters from '../../../components/admin/DirectoryFilters';
import { Button, buttonClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useAdminTime, useCan } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { DirectoryCountry, DirectoryFilter, Pagination, UserRow } from '../../../types/adminDirectory';

export default function Index({
    users,
    filters,
    countries,
}: {
    users: Pagination<UserRow> | UserRow[];
    filters: DirectoryFilter;
    countries: DirectoryCountry[];
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const can = useCan();
    const { status: notice } = usePage<{ status?: string | null }>().props;
    const [selected, setSelected] = useState<number[]>([]);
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
    const showBar =
        can('users.send_reminder') &&
        filters.activated === 'no' &&
        (selected.length > 0 || filters.created_before !== '');
    const sent = {
        country: filters.country,
        activated: filters.activated,
        blocked: filters.blocked,
        created_before: filters.created_before,
        search: filters.search,
    };

    const toggle = (id: number) =>
        setSelected((current) => (current.includes(id) ? current.filter((x) => x !== id) : [...current, id]));

    const sendSelected = () =>
        router.post('/admin/users/reminders', { ...sent, ids: selected }, { preserveScroll: true });

    const sendAll = () => {
        const count = Math.min(total, 100);
        if (window.confirm(t('Send a reminder to :count users?', { count }))) {
            router.post('/admin/users/reminders', { ...sent, all_matching: '1' }, { preserveScroll: true });
        }
    };

    return (
        <AdminLayout>
            <Head title={t('Users')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Users')}</h1>

            {notice && <Notice className="mt-6">{notice}</Notice>}

            <DirectoryFilters countries={countries} filters={filters} onlyUsers />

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

            {!chosen ? (
                !filters.country && (
                    <p className="mt-8 text-base text-muted">{t('Choose a country to see its users.')}</p>
                )
            ) : (
                <Sheet className="mt-8 !p-0">
                    {rows.length === 0 ? (
                        <p className="p-6 text-base text-muted">{t('No users match these filters.')}</p>
                    ) : (
                        <ul className="divide-y divide-line">
                            {rows.map((user) => (
                                <li key={user.id} className="flex items-center hover:bg-surface">
                                    {can('users.send_reminder') && filters.activated === 'no' && (
                                        <input
                                            type="checkbox"
                                            aria-label={t('Select :name', { name: user.name })}
                                            checked={selected.includes(user.id)}
                                            onChange={() => toggle(user.id)}
                                            disabled={user.email_verified_at !== null}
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
                                            {!user.email_verified_at && (
                                                <p className="truncate text-sm text-muted">
                                                    {user.reminders.count === 0 || !user.reminders.last_at
                                                        ? t('Never reminded')
                                                        : `${t('Reminders: :count', { count: user.reminders.count })} · ${t('Last: :date', { date: time.date(user.reminders.last_at) })}`}
                                                </p>
                                            )}
                                        </div>
                                        <span className="rounded-full border border-edge px-3 py-1 text-xs font-semibold">
                                            {user.email_verified_at ? t('Activated') : t('Not activated')}
                                        </span>
                                        {user.blocked_at && (
                                            <span className="rounded-full border border-danger px-3 py-1 text-xs font-semibold text-danger">
                                                {t('Blocked')}
                                            </span>
                                        )}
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
