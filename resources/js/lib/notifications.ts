import { formatMoment, NO_SHOW_LIMIT } from './appointments';

export type NotificationItem = {
    id: number;
    type:
        | 'appointment.booked'
        | 'appointment.rescheduled'
        | 'appointment.cancelled'
        | 'appointment.completed'
        | 'appointment.no_show'
        | 'appointment.requested'
        | 'appointment.accepted'
        | 'appointment.declined'
        | 'appointment.expired'
        | 'review.received'
        | 'review.replied'
        | 'review.reminder'
        | 'waitlist.slot_free';
    /** The side of the appointment the reader is on. */
    audience: 'vendor' | 'customer';
    data: {
        customer_name: string;
        vendor_name: string;
        vendor_id?: number;
        starts_at: string;
        old_starts_at?: string;
        timezone: string;
        note?: string;
        no_shows?: number;
        blocked?: boolean;
        by_vendor?: boolean;
        rating?: number;
        verified?: boolean;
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
    // A review notice says nothing of a time, so it carries no timezone.
    const when = data.timezone ? formatMoment(data.starts_at, data.timezone, locale) : '';
    const old = data.old_starts_at && data.timezone ? formatMoment(data.old_starts_at, data.timezone, locale) : '';
    const asVendor = item.audience === 'vendor';

    switch (item.type) {
        case 'appointment.booked':
            return data.by_vendor && !asVendor
                ? t(':name booked an appointment for you on :when. If it is not yours, you can cancel it.', {
                      name,
                      when,
                  })
                : t(':name booked :when.', { name, when });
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
        case 'appointment.requested':
            return t(':name asks for :when. Accept or decline it in your appointments.', { name, when });
        case 'appointment.accepted':
            return t(':name accepted your request for :when. Your appointment is booked.', { name, when });
        case 'appointment.declined':
            return t(':name could not take your request for :when.', { name, when });
        case 'appointment.expired':
            return t(':name did not answer your request for :when in time, so it was cancelled.', { name, when });
        case 'appointment.completed':
            return t(
                'Your appointment with :name on :when is done. Please submit a review about the service you got.',
                {
                    name,
                    when,
                },
            );
        case 'waitlist.slot_free':
            return t(':name has a free time on :when. Book it before someone else does.', { name, when });
        case 'review.received':
            return t(':name gave you :rating of 5 stars.', {
                name: data.customer_name || t('A customer'),
                rating: data.rating ?? 0,
            });
        case 'review.replied':
            return t(':name replied to your review.', { name });
        case 'review.reminder':
            return t('Reminder: how was your appointment with :name on :when?', { name, when });
        case 'appointment.no_show':
            return data.blocked
                ? t(
                      'Your appointment with :name on :when was closed because you did not show up. You have not shown up to :limit appointments, so your account has been blocked.',
                      { name, when, limit: NO_SHOW_LIMIT },
                  )
                : t(
                      'Your appointment with :name on :when was closed because you did not show up. That is :count of :limit, and your account is blocked after :limit.',
                      { name, when, count: data.no_shows ?? 1, limit: NO_SHOW_LIMIT },
                  );
    }
}
