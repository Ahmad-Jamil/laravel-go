import type { Pagination, ReminderSummary } from './adminDirectory';

/** A user as an admin sees them. Email and phone are masked unless `revealed`. */
export type UserDetail = {
    id: number;
    name: string;
    email: string;
    phone: string | null;
    country: string;
    created_at: string;
    email_verified_at: string | null;
    blocked_at: string | null;
    suspended_at: string | null;
    suspended_by: string | null;
    suspended_reason: string | null;
    deleted_at: string | null;
    no_shows: number;
    no_show_limit: number;
    last_login_at: string | null;
    appointments: Record<string, number>;
    reviews: number;
    vendor_id: number | null;
    reminders: ReminderSummary;
    revealed: boolean;
    /** Null on the appointment routes, which need only appointments.view. */
    notes: StaffNote[] | null;
};

/** An admin's note on a user or vendor. */
export type StaffNote = {
    id: number;
    author: string;
    body: string;
    created_at: string;
};

export type AppointmentRow = {
    id: number;
    starts_at: string;
    status: string;
    vendor_id: number;
    vendor_name: string;
    service_name: string | null;
};

export type AppointmentEvent = {
    actor: string;
    action: string;
    old_starts_at: string | null;
    new_starts_at: string | null;
    created_at: string;
};

export type AppointmentFull = AppointmentRow & {
    ends_at: string;
    vendor_timezone: string;
    price_cents: number | null;
    cancelled_by: string;
    booked_by: string;
    note: string | null;
    confirmed: boolean;
    reminder_minutes: number | null;
    reminded_at: string | null;
    review: { rating: number; body: string | null } | null;
    timeline: AppointmentEvent[];
};

export type AppointmentHistory = Pagination<AppointmentRow>;
