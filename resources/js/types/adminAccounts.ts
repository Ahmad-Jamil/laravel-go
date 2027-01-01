export type AdminStatus = 'invited' | 'active' | 'locked' | 'deactivated';

export type AdminSummary = {
    id: number;
    name: string;
    email: string;
    picture: string | null;
    country: string;
    roles: string[];
    status: AdminStatus;
    last_login_at: string | null;
};

export type AdminDetail = AdminSummary & { phone_masked: string; invited_by: string | null; created_at: string };

export type AdminActivity = { action: string; created_at: string; subject: string | null };

export type AdminFormValues = {
    id: number;
    name: string;
    email: string;
    phone: string;
    country_id: number;
    role_ids: number[];
};

export type RoleOption = { id: number; name: string; grantable: boolean };
