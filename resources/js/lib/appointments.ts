export type AppointmentItem = {
    id: number;
    vendor_id: number;
    name: string;
    starts_at: string;
    ends_at: string;
    timezone: string;
    status: 'booked' | 'cancelled';
    cancelled_by: 'user' | 'vendor' | null;
    note: string | null;
    /** The customer's own reminder, in minutes before the start. Only on the appointments they booked. */
    reminder_minutes?: number | null;
};

/** The minutes before an appointment that a customer can ask for an email reminder. Keep in step with models.ReminderChoices. */
export const reminderChoices = [15, 30, 45, 60, 120, 1440];

export function reminderLabel(
    t: (text: string, replacements?: Record<string, string | number>) => string,
    minutes: number,
) {
    if (minutes === 60) return t('1 hour before');
    if (minutes === 120) return t('2 hours before');
    if (minutes === 1440) return t('1 day before');

    return t(':minutes minutes before', { minutes });
}

/** A request path that carries the list view when the page shows it, so that after moving or cancelling the vendor comes back to it. The calendar is the default. */
export function keepView(path: string, pageUrl: string): string {
    const view = new URLSearchParams(pageUrl.split('?')[1] ?? '').get('view');

    return view === 'list' ? `${path}?view=list` : path;
}

/** A moment shown in the vendor's timezone, which is the zone its hours are set in. */
export function formatMoment(iso: string, timezone: string, locale?: string): string {
    return new Intl.DateTimeFormat(locale, {
        weekday: 'short',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        timeZone: timezone,
    }).format(new Date(iso));
}

export function formatTime(iso: string, timezone: string, locale?: string): string {
    return new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit', timeZone: timezone }).format(
        new Date(iso),
    );
}

/** One part of a moment, such as the day number or the weekday, in the vendor's timezone. */
export function momentPart(
    iso: string,
    timezone: string,
    options: Intl.DateTimeFormatOptions,
    locale?: string,
): string {
    return new Intl.DateTimeFormat(locale, { ...options, timeZone: timezone }).format(new Date(iso));
}
