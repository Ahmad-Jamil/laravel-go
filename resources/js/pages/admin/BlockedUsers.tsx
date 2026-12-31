import { Head, router, usePage } from '@inertiajs/react';

import { Button, Notice, Sheet } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import { useAdminTime } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';

type BlockedUser = { id: number; name: string; email: string; blocked_at: string; no_shows: number };

export default function BlockedUsers({ users, limit }: { users: BlockedUser[]; limit: number }) {
    const t = useTranslate();
    const time = useAdminTime();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AdminLayout>
            <Head title={t('Blocked users')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Blocked users')}</h1>
            <p className="mt-2 text-base text-muted">
                {t('Customers who did not show up to :count appointments cannot log in until you unblock them.', {
                    count: limit,
                })}
            </p>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8 !p-0">
                {users.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('No blocked users.')}</p>
                ) : (
                    <ul className="divide-y divide-line">
                        {users.map((user) => (
                            <li key={user.id} className="flex flex-wrap items-center gap-4 p-4 sm:px-6">
                                <div className="min-w-0 flex-1">
                                    <p className="truncate font-semibold">{user.name}</p>
                                    <p className="truncate text-sm text-muted">
                                        {user.email} · {t(':count times not shown up', { count: user.no_shows })} ·{' '}
                                        {t('Blocked on :date', { date: time.dateTime(user.blocked_at) })}
                                    </p>
                                </div>

                                <Button
                                    size="sm"
                                    variant="secondary"
                                    onClick={() =>
                                        router.delete(`/admin/blocked-users/${user.id}`, { preserveScroll: true })
                                    }
                                >
                                    {t('Unblock')}
                                </Button>
                            </li>
                        ))}
                    </ul>
                )}
            </Sheet>
        </AdminLayout>
    );
}
