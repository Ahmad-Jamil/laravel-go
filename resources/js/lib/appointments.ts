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
};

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
