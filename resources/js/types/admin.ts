export type AdminProp = {
    name: string;
    email: string;
    country: string;
    timezone: string;
    picture: string | null;
    roles: string[];
    permissions: string[];
    /** Seconds of inactivity that end the session, and seconds until the 12 hour limit ends it whatever happens. */
    idle_seconds: number;
    lifetime_seconds: number;
};

export type PermissionLevel = 'view' | 'change' | 'critical';

export type CataloguePermission = { name: string; group: string; level: PermissionLevel; grantable: boolean };

export type RoleSummary = {
    id: number;
    name: string;
    description: string | null;
    is_super_admin: boolean | null;
    permissions_count: number;
    admins_count: number;
    unknown_permissions: string[];
};

export type RoleDetail = {
    id: number;
    name: string;
    description: string | null;
    permissions: string[];
    unknown_permissions: string[];
    updated_at: string;
    is_super_admin: boolean;
};

export type AdminNotificationItem = {
    id: number;
    type: string;
    title: string;
    body: string | null;
    url: string | null;
    read: boolean;
    created_at: string;
};

export type AdminNotificationsProp = { unread: number; latest: AdminNotificationItem[] };
