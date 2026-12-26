import { Head, Link, usePage } from '@inertiajs/react';

import NotificationItemView from '../../components/NotificationItemView';
import { buttonClass, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';
import type { NotificationItem, NotificationsProp } from '../../lib/notifications';

type IndexProps = {
    history: {
        data: NotificationItem[];
        current_page: number;
        last_page: number;
        prev_page_url: string | null;
        next_page_url: string | null;
    };
};

export default function Index({ history }: IndexProps) {
    const t = useTranslate();
    const unread = usePage<{ notifications: NotificationsProp | null }>().props.notifications?.unread ?? 0;

    return (
        <AppLayout width="form">
            <Head title={t('Notifications')} />

            <div className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Notifications')}</h1>

                {unread > 0 && (
                    <Link
                        href="/notifications/read"
                        method="post"
                        as="button"
                        preserveScroll
                        className={buttonClass('secondary', 'sm')}
                    >
                        {t('Mark all read')}
                    </Link>
                )}
            </div>

            <Sheet className="mt-8 !p-2 sm:!p-3">
                {history.data.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('You have no notifications yet.')}</p>
                ) : (
                    <ul className="divide-y divide-line">
                        {history.data.map((item) => (
                            <li key={item.id}>
                                <NotificationItemView item={item} />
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
                        {t('Page :page of :pages', {
                            page: history.current_page,
                            pages: history.last_page,
                        })}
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
        </AppLayout>
    );
}
