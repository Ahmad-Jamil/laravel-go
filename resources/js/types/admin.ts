export type AdminProp = {
    name: string;
    email: string;
    country: string;
    timezone: string;
    permissions: string[];
    confirmed: boolean;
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
