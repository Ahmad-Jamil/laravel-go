import { Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { buttonClass, inputClass, Notice, Sheet } from '../../../components/ui';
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

export default function Index({
    admins,
    role_names,
    can_invite,
}: {
    admins: AdminSummary[];
    role_names: string[];
    can_invite: boolean;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const { status } = usePage<{ status?: string | null }>().props;
    const [statusFilter, setStatusFilter] = useState('');
    const [roleFilter, setRoleFilter] = useState('');

    const shown = admins.filter(
        (admin) =>
            (!statusFilter || admin.status === statusFilter) && (!roleFilter || admin.roles.includes(roleFilter)),
    );

    return (
        <AdminLayout>
            <Head title={t('Admins')} />

            <div className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Admins')}</h1>
                {can_invite && (
                    <Link href="/admin/admins/create" className={buttonClass()}>
                        {t('Invite admin')}
                    </Link>
                )}
            </div>

            {status && <Notice className="mt-6">{status}</Notice>}

            <div className="mt-6 flex flex-wrap gap-4">
                <label className="flex items-center gap-2 text-base font-semibold">
                    {t('Status')}
                    <select
                        value={statusFilter}
                        onChange={(e) => setStatusFilter(e.target.value)}
                        className={`${inputClass} !w-auto`}
                    >
                        <option value="">{t('All')}</option>
                        {Object.entries(statusLabels).map(([value, label]) => (
                            <option key={value} value={value}>
                                {t(label)}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="flex items-center gap-2 text-base font-semibold">
                    {t('Role')}
                    <select
                        value={roleFilter}
                        onChange={(e) => setRoleFilter(e.target.value)}
                        className={`${inputClass} !w-auto`}
                    >
                        <option value="">{t('All')}</option>
                        {role_names.map((name) => (
                            <option key={name} value={name}>
                                {name}
                            </option>
                        ))}
                    </select>
                </label>
            </div>

            <Sheet className="mt-6 !p-0">
                {shown.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('No admins match.')}</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-start text-base">
                            <thead>
                                <tr className="border-b border-line text-sm text-muted">
                                    <th scope="col" className="p-4 text-start font-semibold sm:px-6">
                                        {t('Name')}
                                    </th>
                                    <th scope="col" className="p-4 text-start font-semibold">
                                        {t('Country')}
                                    </th>
                                    <th scope="col" className="p-4 text-start font-semibold">
                                        {t('Roles')}
                                    </th>
                                    <th scope="col" className="p-4 text-start font-semibold">
                                        {t('Status')}
                                    </th>
                                    <th scope="col" className="p-4 text-start font-semibold">
                                        {t('Two-factor')}
                                    </th>
                                    <th scope="col" className="p-4 text-start font-semibold">
                                        {t('Last login')}
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-line">
                                {shown.map((admin) => (
                                    <tr key={admin.id}>
                                        <th scope="row" className="p-4 text-start font-semibold sm:px-6">
                                            <Link
                                                href={`/admin/admins/${admin.id}`}
                                                className="text-lapis underline underline-offset-4 hover:text-lapis-dark"
                                            >
                                                {admin.name}
                                            </Link>
                                            <p dir="ltr" className="text-start text-sm font-normal text-muted">
                                                {admin.email}
                                            </p>
                                        </th>
                                        <td className="p-4">{admin.country}</td>
                                        <td className="p-4">{admin.roles.join(', ') || '—'}</td>
                                        <td className="p-4 font-semibold">{t(statusLabels[admin.status])}</td>
                                        <td className="p-4">{admin.two_factor ? t('On') : t('Off')}</td>
                                        <td className="p-4">
                                            {admin.last_login_at ? time.dateTime(admin.last_login_at) : '—'}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </Sheet>
        </AdminLayout>
    );
}
