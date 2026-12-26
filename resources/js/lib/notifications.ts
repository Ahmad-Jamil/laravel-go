import { formatMoment } from './appointments';

export type NotificationItem = {
    id: number;
    type: 'appointment.booked' | 'appointment.rescheduled' | 'appointment.cancelled';
    /** The side of the appointment the reader is on. */
    audience: 'vendor' | 'customer';
    data: {
        customer_name: string;
        vendor_name: string;
        starts_at: string;
        old_starts_at?: string;
        timezone: string;
        note?: string;
    };
    read: boolean;
    created_at: string;
};

export type NotificationsProp = { unread: number; latest: NotificationItem[] };

type Translate = (text: string, replacements?: Record<string, string | number>) => string;

/** What happened, worded in the reader's language from the facts the notification stores. */
export function describe(item: NotificationItem, t: Translate, locale: string): string {
    const { data } = item;
    const name = item.audience === 'vendor' ? data.customer_name : data.vendor_name;
    const when = formatMoment(data.starts_at, data.timezone, locale);
    const old = data.old_starts_at ? formatMoment(data.old_starts_at, data.timezone, locale) : '';
    const asVendor = item.audience === 'vendor';

    switch (item.type) {
        case 'appointment.booked':
            return t(':name booked :when.', { name, when });
        case 'appointment.rescheduled':
            return t(
                asVendor
                    ? ':name moved their appointment from :old to :when.'
                    : ':name moved your appointment from :old to :when.',
                { name, old, when },
            );
        case 'appointment.cancelled':
            return t(
                asVendor ? ':name cancelled their appointment on :when.' : ':name cancelled your appointment on :when.',
                { name, when },
            );
    }
}
