import { Link, usePage, usePoll } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { useAdminTime } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';
import type { AdminNotificationItem, AdminNotificationsProp } from '../../types/admin';

const pollEvery = 60_000;

/** One admin notification. Opening it marks it read and goes to the admin page it is about. */
export function AdminNotificationItemView({ item, onOpen }: { item: AdminNotificationItem; onOpen?: () => void }) {
    const t = useTranslate();
    const time = useAdminTime();

    return (
        <Link
            href={`/admin/notifications/${item.id}/read`}
            method="put"
            as="button"
            onClick={onOpen}
            className="flex min-h-11 w-full items-start gap-3 rounded-lg px-3 py-2.5 text-start hover:bg-paper"
        >
            <span
                aria-hidden="true"
                className={`mt-2 size-2.5 shrink-0 rounded-full ${item.read ? 'bg-transparent' : 'bg-lapis'}`}
            />
            <span className="min-w-0 flex-1">
                {!item.read && <span className="sr-only">{t('Unread')}: </span>}
                <span className={`block text-base ${item.read ? '' : 'font-semibold'}`}>{item.title}</span>
                {item.body && <span className="mt-0.5 block text-sm text-muted">{item.body}</span>}
                <time dateTime={item.created_at} className="text-sm text-muted">
                    {time.dateTime(item.created_at)}
                </time>
            </span>
        </Link>
    );
}

/** A bell with the unread count, opening the newest admin notifications. */
export default function NotificationBell() {
    const t = useTranslate();
    const { notifications } = usePage<{ notifications: AdminNotificationsProp | null }>().props;
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);
    const button = useRef<HTMLButtonElement>(null);

    // Marked as background so the polling cannot keep an idle session open.
    usePoll(pollEvery, { only: ['notifications'], headers: { 'X-Admin-Background': '1' } });

    useEffect(() => {
        if (!open) return;

        const close = (e: MouseEvent) => {
            if (root.current && !root.current.contains(e.target as Node)) setOpen(false);
        };
        const escape = (e: KeyboardEvent) => {
            if (e.key === 'Escape') {
                setOpen(false);
                button.current?.focus();
            }
        };

        document.addEventListener('mousedown', close);
        document.addEventListener('keydown', escape);

        return () => {
            document.removeEventListener('mousedown', close);
            document.removeEventListener('keydown', escape);
        };
    }, [open]);

    if (!notifications) return null;

    const { unread, latest } = notifications;

    return (
        <div ref={root} className="relative">
            <button
                ref={button}
                type="button"
                aria-label={unread > 0 ? t('Notifications, :count unread', { count: unread }) : t('Notifications')}
                aria-expanded={open}
                aria-controls="admin-notifications-panel"
                onClick={() => setOpen((value) => !value)}
                className="relative flex size-11 items-center justify-center rounded-full hover:bg-paper"
            >
                <svg viewBox="0 0 24 24" aria-hidden="true" className="size-6">
                    <path
                        d="M6 9a6 6 0 1 1 12 0c0 4 1.5 5.5 2 6.5H4c.5-1 2-2.5 2-6.5Zm4 9.5a2 2 0 0 0 4 0"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.8"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </svg>
                {unread > 0 && (
                    <span
                        aria-hidden="true"
                        className="absolute end-0.5 top-0.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-danger px-1 text-xs font-bold text-white"
                    >
                        {unread > 99 ? '99+' : unread}
                    </span>
                )}
            </button>

            {open && (
                <div
                    id="admin-notifications-panel"
                    className="fixed inset-x-3 top-16 z-40 rounded-xl border border-line bg-white p-2 shadow-[0_14px_32px_-10px_rgba(15,27,45,0.28)] sm:absolute sm:inset-x-auto sm:end-0 sm:top-auto sm:mt-2 sm:w-96"
                >
                    <div className="flex items-center justify-between gap-3 border-b border-line px-3 pb-2 pt-1">
                        <h2 className="font-semibold">{t('Notifications')}</h2>
                        {unread > 0 && (
                            <Link
                                href="/admin/notifications/read"
                                method="post"
                                as="button"
                                preserveScroll
                                className="min-h-11 text-sm font-semibold text-lapis hover:underline"
                            >
                                {t('Mark all read')}
                            </Link>
                        )}
                    </div>

                    {latest.length === 0 ? (
                        <p className="px-3 py-6 text-center text-base text-muted">
                            {t('You have no notifications yet.')}
                        </p>
                    ) : (
                        <ul className="mt-1 max-h-96 overflow-y-auto">
                            {latest.map((item) => (
                                <li key={item.id}>
                                    <AdminNotificationItemView item={item} onOpen={() => setOpen(false)} />
                                </li>
                            ))}
                        </ul>
                    )}

                    <div className="mt-1 border-t border-line pt-1">
                        <Link
                            href="/admin/notifications"
                            onClick={() => setOpen(false)}
                            className="flex min-h-11 items-center justify-center rounded-lg text-base font-semibold text-lapis hover:bg-paper"
                        >
                            {t('View all')}
                        </Link>
                    </div>
                </div>
            )}
        </div>
    );
}
