import { usePage } from '@inertiajs/react';

import type { AdminProp } from '../types/admin';

/** Formats moments in the time zone of the admin's country, in the page's language. */
export function useAdminTime() {
    const { admin, locale } = usePage<{ admin: AdminProp; locale: string }>().props;
    const language = locale.replace('_', '-');
    const zone = admin.timezone;

    return {
        date: (iso: string) =>
            new Intl.DateTimeFormat(language, { timeZone: zone, dateStyle: 'medium' }).format(new Date(iso)),
        dateTime: (iso: string) =>
            new Intl.DateTimeFormat(language, { timeZone: zone, dateStyle: 'medium', timeStyle: 'short' }).format(
                new Date(iso),
            ),
        zone,
    };
}

/** Tells whether the logged-in admin holds a permission. */
export function useCan(): (permission: string) => boolean {
    const { admin } = usePage<{ admin: AdminProp }>().props;

    return (permission) => admin.permissions.includes(permission);
}
