import { Link, usePage } from '@inertiajs/react';

import { useAdminTime } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';
import type { AppointmentFull } from '../../types/adminUser';

/** The status label of an appointment, in the page's language. */
export function useStatusLabel() {
    const t = useTranslate();
    const labels: Record<string, string> = {
        pending: t('Pending'),
        booked: t('Booked'),
        completed: t('Completed'),
        no_show: t('Not shown up'),
        cancelled: t('Cancelled'),
    };

    return (status: string) => labels[status] ?? status;
}

/**
 * One appointment in full: the vendor, the service, both time zones, who acted, the review and the timeline.
 * Shared by the user's page and the vendor's page.
 */
export default function AppointmentDetail({ appointment }: { appointment: AppointmentFull }) {
    const t = useTranslate();
    const time = useAdminTime();
    const status = useStatusLabel();
    const { locale } = usePage<{ locale: string }>().props;

    const inVendorZone = (iso: string) =>
        new Intl.DateTimeFormat(locale.replace('_', '-'), {
            timeZone: appointment.vendor_timezone,
            dateStyle: 'medium',
            timeStyle: 'short',
        }).format(new Date(iso));

    const actor = (who: string) =>
        ({ user: t('Customer'), vendor: t('Vendor'), system: t('System'), admin: t('Admin') })[who] ?? who;

    const rows: [string, React.ReactNode][] = [
        [
            t('Vendor'),
            <Link key="vendor" href={`/admin/vendors/${appointment.vendor_id}`} className="underline">
                {appointment.vendor_name}
            </Link>,
        ],
        [t('Service'), appointment.service_name ?? '—'],
        [t('Price'), appointment.price_cents === null ? '—' : (appointment.price_cents / 100).toFixed(2)],
        [t('Status'), status(appointment.status)],
        [t('Starts (:zone)', { zone: time.zone }), time.dateTime(appointment.starts_at)],
        [t('Ends (:zone)', { zone: time.zone }), time.dateTime(appointment.ends_at)],
        [t('Starts (vendor, :zone)', { zone: appointment.vendor_timezone }), inVendorZone(appointment.starts_at)],
        [t('Ends (vendor, :zone)', { zone: appointment.vendor_timezone }), inVendorZone(appointment.ends_at)],
        [t('Booked by'), actor(appointment.booked_by)],
        [t('Cancelled by'), appointment.cancelled_by ? actor(appointment.cancelled_by) : '—'],
        [t('Customer note'), appointment.note ?? '—'],
        [t('Confirmed by the customer'), appointment.confirmed ? t('Yes') : t('No')],
        [
            t('Reminder'),
            appointment.reminder_minutes === null
                ? t('None')
                : appointment.reminded_at
                  ? t(':minutes minutes before, sent :date', {
                        minutes: appointment.reminder_minutes,
                        date: time.dateTime(appointment.reminded_at),
                    })
                  : t(':minutes minutes before, not sent', { minutes: appointment.reminder_minutes }),
        ],
    ];

    return (
        <div>
            <dl className="grid gap-x-4 gap-y-2 text-sm sm:grid-cols-[auto_1fr]">
                {rows.map(([label, value]) => (
                    <div key={label} className="contents">
                        <dt className="text-muted">{label}</dt>
                        <dd className="font-medium break-words">{value}</dd>
                    </div>
                ))}
            </dl>

            {appointment.review && (
                <div className="mt-5 rounded-lg border border-line p-3">
                    <p className="text-sm font-semibold">
                        {t('Review: :rating of 5', { rating: appointment.review.rating })}
                    </p>
                    {appointment.review.body && <p className="mt-1 text-sm">{appointment.review.body}</p>}
                </div>
            )}

            <h3 className="mt-5 text-sm font-semibold">{t('Timeline')}</h3>
            {appointment.timeline.length === 0 ? (
                <p className="mt-1 text-sm text-muted">{t('Nothing recorded for this appointment.')}</p>
            ) : (
                <ol className="mt-2 space-y-2">
                    {appointment.timeline.map((event, index) => (
                        <li key={index} className="rounded-lg border border-line p-3 text-sm">
                            <p className="font-medium">
                                {actor(event.actor)} · {event.action.replace('_', ' ')}
                            </p>
                            {(event.old_starts_at || event.new_starts_at) && (
                                <p className="text-muted">
                                    {event.old_starts_at ? time.dateTime(event.old_starts_at) : '—'}
                                    {' → '}
                                    {event.new_starts_at ? time.dateTime(event.new_starts_at) : '—'}
                                </p>
                            )}
                            <p className="text-muted">{time.dateTime(event.created_at)}</p>
                        </li>
                    ))}
                </ol>
            )}
        </div>
    );
}
