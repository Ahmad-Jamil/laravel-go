import type { Pagination, ReminderSummary, UserRow } from './adminDirectory';
import type { AppointmentFull, AppointmentRow, StaffNote } from './adminUser';

export type VendorStatus = 'pending' | 'active' | 'disabled';

/** A vendor in the admin list. Email is masked. */
export type VendorRow = {
    id: number;
    name: string;
    email: string;
    status: VendorStatus;
    category: string;
    created_at: string;
    email_verified_at: string | null;
    owner_id: number;
    owner_name: string;
    reminders: ReminderSummary;
    disabled_at: string | null;
    disabled_by: string | null;
    disabled_reason: string | null;
};

export type VendorService = {
    id: number;
    name: string;
    duration_minutes: number;
    price_cents: number | null;
    active: boolean;
};

export type VendorHours = { weekday: number; opens_at: string; closes_at: string };

/** A vendor as an admin sees it. Email and phone are masked unless `revealed`; the tax number is never sent. */
export type VendorDetail = {
    id: number;
    name: string;
    type: 'individual' | 'company';
    status: VendorStatus;
    email: string;
    phone: string;
    street: string | null;
    area: string | null;
    city: string | null;
    postal_code: string | null;
    description: string | null;
    timezone: string | null;
    created_at: string;
    email_verified_at: string | null;
    deleted_at: string | null;
    disabled_at: string | null;
    disabled_reason: string | null;
    disabled_by: string | null;
    listed: boolean;
    paused_at: string | null;
    booking_enabled: boolean;
    requires_approval: boolean;
    capacity: number;
    slot_minutes: number;
    category: string;
    country: string;
    owner: UserRow;
    owner_country: string;
    owner_deleted: boolean;
    services: VendorService[];
    hours: VendorHours[];
    appointments: Record<string, number>;
    average_rating: number | null;
    reviews: number;
    has_tax_number: boolean;
    reminders: ReminderSummary;
    revealed: boolean;
    /** Null on the appointment routes, which need only appointments.view. */
    notes: StaffNote[] | null;
};

export type VendorAppointmentRow = AppointmentRow & { customer_name?: string };

export type VendorHistory = Pagination<VendorAppointmentRow>;

export type { AppointmentFull };
