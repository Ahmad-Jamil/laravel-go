import { Head, Link, router, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import DataTable from '../../../components/admin/DataTable';
import PageHeader from '../../../components/admin/PageHeader';
import StatusBadge from '../../../components/admin/StatusBadge';
import { Avatar, Button, buttonClass, inputClass, Notice } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useAdminTime } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { AdminStatus, AdminSummary } from '../../../types/adminAccounts';

export const statusLabels: Record<AdminStatus, string> = {
    invited: 'Invited',
    active: 'Active',
    locked: 'Locked',
    deactivated: 'Deactivated',
};

type Filters = { q: string; status: string; role: string };

type Page = {
    current_page: number;
    last_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
};

export default function Index({
    admins,
    role_names,
    can_invite,
    filters,
    page,
}: {
    admins: AdminSummary[];
    role_names: string[];
    can_invite: boolean;
    filters: Filters;
    page: Page;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const { status } = usePage<{ status?: string | null }>().props;

    const apply = (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const data = new FormData(e.currentTarget);
        const query: Record<string, string> = {};
        for (const key of ['q', 'status', 'role']) {
            const value = data.get(key);
            if (typeof value === 'string' && value.trim() !== '') query[key] = value.trim();
        }

        router.get('/admin/admins', query, { preserveState: true });
    };

    const filtered = filters.q !== '' || filters.status !== '' || filters.role !== '';

    return (
        <AdminLayout>
            <Head title={t('Admins')} />

            <PageHeader
                title={t('Admins')}
                description={t(':count admins', { count: page.total })}
                action={
                    can_invite && (
                        <Link href="/admin/admins/create" className={buttonClass()}>
                            {t('Invite admin')}
                        </Link>
                    )
                }
            />

            {status && <Notice className="mt-6">{status}</Notice>}

            <form
                role="search"
                aria-label={t('Find admins')}
                onSubmit={apply}
                className="mt-6 flex flex-wrap items-end gap-4"
            >
                <label className="grid min-w-56 flex-1 gap-1 text-base font-semibold">
                    {t('Search')}
                    <input
                        type="search"
                        name="q"
                        maxLength={100}
                        defaultValue={filters.q}
                        placeholder={t('Name or email')}
                        className={inputClass}
                    />
                </label>
                <label className="grid gap-1 text-base font-semibold">
                    {t('Status')}
                    <select name="status" defaultValue={filters.status} className={`${inputClass} !w-auto`}>
                        <option value="">{t('All')}</option>
                        {Object.entries(statusLabels).map(([value, label]) => (
                            <option key={value} value={value}>
                                {t(label)}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="grid gap-1 text-base font-semibold">
                    {t('Role')}
                    <select name="role" defaultValue={filters.role} className={`${inputClass} !w-auto`}>
                        <option value="">{t('All')}</option>
                        {role_names.map((name) => (
                            <option key={name} value={name}>
                                {name}
                            </option>
                        ))}
                    </select>
                </label>
                <Button type="submit">{t('Apply')}</Button>
                {filtered && (
                    <Link href="/admin/admins" className={buttonClass('secondary')}>
                        {t('Clear filters')}
                    </Link>
                )}
            </form>

            <div className="mt-6">
                <DataTable
                    caption={t('Admins')}
                    rows={admins}
                    rowKey={(admin) => admin.id}
                    empty={t('No admins match.')}
                    page={page}
                    columns={[
                        {
                            key: 'name',
                            header: t('Name'),
                            rowHeader: true,
                            cell: (admin) => (
                                <div className="flex items-center gap-3">
                                    <Avatar src={admin.picture} name={admin.name} size="sm" />
                                    <div className="min-w-0">
                                        <Link
                                            href={`/admin/admins/${admin.id}`}
                                            className="text-lapis underline underline-offset-4 hover:text-lapis-dark"
                                        >
                                            {admin.name}
                                        </Link>
                                        <p dir="ltr" className="text-start text-sm font-normal text-muted">
                                            {admin.email}
                                        </p>
                                    </div>
                                </div>
                            ),
                        },
                        { key: 'country', header: t('Country'), cell: (admin) => admin.country },
                        { key: 'roles', header: t('Roles'), cell: (admin) => admin.roles.join(', ') || '—' },
                        {
                            key: 'status',
                            header: t('Status'),
                            cell: (admin) => (
                                <StatusBadge status={admin.status} label={t(statusLabels[admin.status])} />
                            ),
                        },
                        {
                            key: 'last_login',
                            header: t('Last login'),
                            cell: (admin) => (admin.last_login_at ? time.dateTime(admin.last_login_at) : '—'),
                        },
                    ]}
                />
            </div>
        </AdminLayout>
    );
}
