/** The filters of the admin users and vendors lists, as the server read them. */
export type DirectoryFilter = {
    country: number;
    status: string;
    created_before: string;
    search: string;
    category?: number;
};

export type DirectoryCountry = { id: number; country_name: string };

export type DirectoryCategory = { id: number; name: string };

export type DirectoryStatus = { value: string; label: string };

export type Pagination<T> = {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
};

/** How many activation reminders an account has had, and when the last one went out. */
export type ReminderSummary = { count: number; last_at: string | null };

export type UserRow = {
    id: number;
    name: string;
    email: string;
    created_at: string;
    email_verified_at: string | null;
    blocked_at: string | null;
    status: 'activated' | 'not_activated' | 'blocked' | 'suspended';
    reminders: ReminderSummary;
};
