import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { useTranslate } from '../lib/i18n';
import { describe, type NotificationItem } from '../lib/notifications';

const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ['day', 86_400],
    ['hour', 3_600],
    ['minute', 60],
];

/** How long ago something happened. Worked out after the page mounts, so server and browser renders agree. */
function Ago({ iso }: { iso: string }) {
    const { locale } = usePage<{ locale: string }>().props;
    const [text, setText] = useState('');

    useEffect(() => {
        const seconds = Math.round((new Date(iso).getTime() - Date.now()) / 1000);
        const format = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
        const [unit, size] = units.find(([, size]) => Math.abs(seconds) >= size) ?? ['minute', 60];

        setText(format.format(Math.trunc(seconds / size), unit));
    }, [iso, locale]);

    return (
        <time dateTime={iso} className="text-sm text-muted">
            {text}
        </time>
    );
}

/** One notification. Opening it marks it read and goes to the appointments it is about. */
export default function NotificationItemView({ item, onOpen }: { item: NotificationItem; onOpen?: () => void }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;

    return (
        <Link
            href={`/notifications/${item.id}/read`}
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
                <span className={`block text-base ${item.read ? '' : 'font-semibold'}`}>
                    {describe(item, t, locale)}
                </span>
                <Ago iso={item.created_at} />
            </span>
        </Link>
    );
}
