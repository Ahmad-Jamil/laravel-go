import { Head, Link, usePage } from '@inertiajs/react';

import { buttonClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import PageHeader from '../../../components/admin/PageHeader';
import { useCan } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { RoleSummary } from '../../../types/admin';

export default function Index({ roles }: { roles: RoleSummary[] }) {
    const t = useTranslate();
    const can = useCan();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AdminLayout>
            <Head title={t('Roles')} />

            <PageHeader
                title={t('Roles')}
                action={
                    can('roles.manage') && (
                        <Link href="/admin/roles/create" className={buttonClass()}>
                            {t('New role')}
                        </Link>
                    )
                }
            />

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8 !p-0">
                <div className="overflow-x-auto" role="region" tabIndex={0} aria-label={t('Roles')}>
                    <table className="w-full text-start text-base">
                        <thead>
                            <tr className="border-b border-line text-sm text-muted">
                                <th scope="col" className="p-4 text-start font-semibold sm:px-6">
                                    {t('Role')}
                                </th>
                                <th scope="col" className="p-4 text-start font-semibold">
                                    {t('Description')}
                                </th>
                                <th scope="col" className="p-4 text-start font-semibold">
                                    {t('Permissions')}
                                </th>
                                <th scope="col" className="p-4 text-start font-semibold">
                                    {t('Admins')}
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-line">
                            {roles.map((role) => (
                                <tr key={role.id}>
                                    <th scope="row" className="p-4 text-start font-semibold sm:px-6">
                                        <Link
                                            href={`/admin/roles/${role.id}/edit`}
                                            className="text-lapis underline underline-offset-4 hover:text-lapis-dark"
                                        >
                                            {role.name}
                                        </Link>
                                        {role.unknown_permissions.length > 0 && (
                                            <span className="ms-2 rounded-full border border-line px-2 py-0.5 text-sm font-semibold text-danger">
                                                {t('No longer exists')}
                                            </span>
                                        )}
                                    </th>
                                    <td className="p-4 text-muted">{role.description}</td>
                                    <td className="p-4">{role.permissions_count}</td>
                                    <td className="p-4">{role.admins_count}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </Sheet>
        </AdminLayout>
    );
}
