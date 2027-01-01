export type Category = { id: number; name: string; enabled?: boolean; vendors_count?: number };

export type Country = {
    id: number;
    country_name: string;
    country_code: string;
    phone_extension: string;
};

export type Language = { id: number; name: string; code: string };

export type Vendor = {
    id: number;
    category_id: number;
    country_id: number;
    name: string;
    type: 'individual' | 'company';
    email: string;
    email_verified_at: string | null;
    status: 'pending' | 'active' | 'disabled';
    phone: string;
    street: string | null;
    area: string | null;
    city: string | null;
    postal_code: string | null;
    category?: Category | null;
    country?: Country | null;
    description: string | null;
    show_contact: boolean;
    booking_enabled: boolean;
    slot_minutes: number;
    timezone: string | null;
    languages?: Language[];
    services?: Service[];
};

export type Service = { id: number; name: string };

/** A vendor in a list. It never carries contact details. */
export type VendorCard = {
    id: number;
    name: string;
    type: 'individual' | 'company';
    category: string;
    area: string | null;
    city: string | null;
    logo_url: string | null;
    /** The average of the verified reviews, 0 without any. */
    rating: number;
    review_count: number;
    /** Set on the favourites list, where a paused vendor stays. */
    paused?: boolean;
};

export type Paginated<T> = {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
};

export type SearchFilters = {
    q?: string | null;
    category?: number | null;
    type?: 'individual' | 'company' | null;
    area?: string | null;
    sort?: 'name' | 'rating' | null;
    available?: 'today' | 'week' | null;
    min_rating?: number | null;
};
