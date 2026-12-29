import { router } from '@inertiajs/react';

export type AppointmentItem = {
    id: number;
    vendor_id: number;
    name: string;
    starts_at: string;
    ends_at: string;
    timezone: string;
    status: 'pending' | 'booked' | 'cancelled' | 'completed' | 'no_show';
    /** When a request lapses unless the vendor answers it. */
    expires_at?: string | null;
    cancelled_by: 'user' | 'vendor' | null;
    note: string | null;
    /** The customer's own reminder, in minutes before the start. Only on the appointments they booked. */
    reminder_minutes?: number | null;
    /** The customer's own upcoming appointment is inside the vendor's cutoff, so it can no longer be changed online. */
    changes_closed?: boolean;
    /** 'vendor' when the vendor booked it for a customer who phoned. */
    booked_by: 'user' | 'vendor';
    /** Whether the customer made or confirmed it. */
    confirmed: boolean;
    /** The customer's completed appointment still waits for their review, or has it. */
    can_review: boolean;
    reviewed: boolean;
    /** The vendor's own: the completed appointment's customer may still be rated, or was. */
    can_rate: boolean;
    rated: boolean;
    /** The customer's average from all vendors, once enough have rated them. Vendors only. */
    customer_rating: number | null;
    /** The name of the service booked, as it was when booked. */
    service: string | null;
    /** The customer's own completed appointment, with a vendor who still takes bookings: where to book the same again. */
    book_again_url?: string | null;
};

/** A service a customer can choose when booking. */
export type BookableService = {
    id: number;
    name: string;
    duration_minutes: number;
    /** In the smallest unit of the vendor's currency. Null when the vendor shows no price. */
    price_cents: number | null;
    description: string | null;
};

/** A price as a plain amount, such as 25.00. The currency is not modelled. */
export function formatPrice(cents: number): string {
    return (cents / 100).toFixed(2);
}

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

/** A span of minutes as the shortest whole unit: "None", "30 minutes", "2 hours", "3 days". */
export function spanLabel(
    t: (text: string, replacements?: Record<string, string | number>) => string,
    minutes: number,
) {
    if (minutes === 0) return t('None');
    if (minutes === 1440) return t('1 day');
    if (minutes % 1440 === 0) return t(':days days', { days: minutes / 1440 });
    if (minutes === 60) return t('1 hour');
    if (minutes % 60 === 0) return t(':hours hours', { hours: minutes / 60 });

    return t(':minutes minutes', { minutes });
}

/** A request path that carries the list view when the page shows it, so that after moving or cancelling the vendor comes back to it. The calendar is the default. */
export function keepView(path: string, pageUrl: string): string {
    const view = new URLSearchParams(pageUrl.split('?')[1] ?? '').get('view');

    return view === 'list' ? `${path}?view=list` : path;
}

/** A moment shown in the vendor's timezone, which is the zone its hours are set in, with that zone's short name. */
export function formatMoment(iso: string, timezone: string, locale?: string): string {
    return new Intl.DateTimeFormat(locale, {
        weekday: 'short',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        timeZoneName: 'short',
        timeZone: timezone,
    }).format(new Date(iso));
}

/** The short name of the timezone at that moment, such as "EET" or "GMT+2", which follows daylight saving. */
export function zoneName(iso: string, timezone: string, locale?: string): string {
    const parts = new Intl.DateTimeFormat(locale, { timeZoneName: 'short', timeZone: timezone }).formatToParts(
        new Date(iso),
    );

    return parts.find((part) => part.type === 'timeZoneName')?.value ?? timezone;
}

/**
 * The moment in the reader's own timezone, for someone who is not where the vendor is, or null when the
 * reader's clock shows the same time as the vendor's, so the time is not shown twice.
 */
export function localEquivalent(iso: string, timezone: string, locale?: string): string | null {
    const own = Intl.DateTimeFormat().resolvedOptions().timeZone;
    const wallClock = (zone: string) =>
        new Intl.DateTimeFormat('en-CA', {
            dateStyle: 'short',
            timeStyle: 'short',
            hour12: false,
            timeZone: zone,
        }).format(new Date(iso));

    if (!own || wallClock(own) === wallClock(timezone)) {
        return null;
    }

    return formatMoment(iso, own, locale);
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

/** How many "Not shown up" outcomes block a customer's account. Keep in step with models.NoShowLimit. */
export const NO_SHOW_LIMIT = 3;

export const NO_SHOW_WARNING =
    'The customer is told on the website and by email. After :count of these their account is blocked.';

export type Outcome = 'completed' | 'no_show';

/** A booked appointment whose time has come, so the vendor can say what happened. */
export function needsOutcome(item: AppointmentItem): boolean {
    return item.status === 'booked' && new Date(item.starts_at) <= new Date();
}

/** The vendor closes an appointment as done or not shown up. */
export function closeAppointment(
    item: AppointmentItem,
    outcome: Outcome,
    pageUrl: string,
    options: { onSuccess?: () => void; onFinish?: () => void } = {},
) {
    router.put(
        keepView(`/appointments/${item.id}/outcome`, pageUrl),
        { outcome },
        {
            preserveScroll: true,
            preserveState: true,
            ...options,
        },
    );
}
