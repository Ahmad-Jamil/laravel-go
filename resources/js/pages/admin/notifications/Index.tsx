import { Head, Link, usePage } from '@inertiajs/react';

import { AdminNotificationItemView } from '../../../components/admin/NotificationBell';
import { buttonClass, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import PageHeader from '../../../components/admin/PageHeader';
import { useTranslate } from '../../../lib/i18n';
import type { AdminNotificationItem, AdminNotificationsProp } from '../../../types/admin';

type IndexProps = {
    history: {
        data: AdminNotificationItem[];
        current_page: number;
        last_page: number;
        prev_page_url: string | null;
        next_page_url: string | null;
    };
};

export default function Index({ history }: IndexProps) {
    const t = useTranslate();
    const unread = usePage<{ notifications: AdminNotificationsProp | null }>().props.notifications?.unread ?? 0;

    return (
        <AdminLayout>
            <Head title={t('Notifications')} />

            <PageHeader
                title={t('Notifications')}
                action={
                    unread > 0 && (
                        <Link
                            href="/admin/notifications/read"
                            method="post"
                            as="button"
                            preserveScroll
                            className={buttonClass('secondary', 'sm')}
                        >
                            {t('Mark all read')}
                        </Link>
                    )
                }
            />

            <Sheet className="mt-8 !p-2 sm:!p-3">
                {history.data.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('You have no notifications yet.')}</p>
                ) : (
                    <ul className="divide-y divide-line">
                        {history.data.map((item) => (
                            <li key={item.id}>
                                <AdminNotificationItemView item={item} />
                            </li>
                        ))}
                    </ul>
                )}
            </Sheet>

            {history.last_page > 1 && (
                <nav aria-label={t('Pages')} className="mt-6 flex items-center justify-between gap-3">
                    {history.prev_page_url ? (
                        <Link href={history.prev_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Previous')}
                        </Link>
                    ) : (
                        <span />
                    )}

                    <span className="text-sm text-muted">
                        {t('Page :page of :pages', { page: history.current_page, pages: history.last_page })}
                    </span>

                    {history.next_page_url ? (
                        <Link href={history.next_page_url} className={buttonClass('secondary', 'sm')}>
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
