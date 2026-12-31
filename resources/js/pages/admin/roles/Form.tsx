import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import CriticalActionDialog from '../../../components/admin/CriticalActionDialog';
import type { Confirmation } from '../../../components/admin/CriticalActionDialog';
import { Button, buttonClass, Field, inputClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useTranslate } from '../../../lib/i18n';
import type { CataloguePermission, RoleDetail } from '../../../types/admin';

const levelClass = {
    view: 'border-line text-muted',
    change: 'border-lapis text-lapis',
    critical: 'border-danger text-danger',
};

export default function Form({
    role,
    catalogue,
    admins_count,
    can_manage,
}: {
    role: RoleDetail | null;
    catalogue: CataloguePermission[];
    admins_count: number;
    can_manage: boolean;
}) {
    const t = useTranslate();
    const { status, errors } = usePage<{ status?: string | null; errors: Record<string, string> }>().props;
    const [confirming, setConfirming] = useState<'save' | 'delete' | null>(null);
    const [processing, setProcessing] = useState(false);

    const original = role ? [...role.permissions, ...role.unknown_permissions] : [];
    const form = useForm({
        name: role?.name ?? '',
        description: role?.description ?? '',
        permissions: original,
        updated_at: role?.updated_at ?? '',
    });

    const groups = Array.from(new Set(catalogue.map((permission) => permission.group)));
    const added = form.data.permissions.filter((name) => !original.includes(name));
    const removed = original.filter((name) => !form.data.permissions.includes(name));

    const toggle = (name: string, checked: boolean) =>
        form.setData(
            'permissions',
            checked ? [...form.data.permissions, name] : form.data.permissions.filter((p) => p !== name),
        );

    const summary = [
        added.length > 0 ? t('Added: :permissions.', { permissions: added.join(', ') }) : '',
        removed.length > 0 ? t('Removed: :permissions.', { permissions: removed.join(', ') }) : '',
        role && admins_count > 0 ? t('This role is given to :count admins.', { count: admins_count }) : '',
    ]
        .filter(Boolean)
        .join(' ');

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        setConfirming('save');
    };

    const done = {
        preserveScroll: true,
        onSuccess: () => setConfirming(null),
        onError: (problems: Record<string, string>) => {
            if (!problems.reason && !problems.code) setConfirming(null);
        },
        onFinish: () => setProcessing(false),
    };

    const confirm = (confirmation: Confirmation) => {
        setProcessing(true);

        if (confirming === 'delete' && role) {
            router.delete(`/admin/roles/${role.id}`, { ...done, data: confirmation });

            return;
        }

        form.transform((data) => ({ ...data, ...confirmation }));
        if (role) {
            form.put(`/admin/roles/${role.id}`, done);
        } else {
            form.post('/admin/roles', done);
        }
    };

    if (role?.is_super_admin) {
        return (
            <AdminLayout>
                <Head title={role.name} />
                <h1 className="font-display text-4xl font-bold sm:text-5xl">{role.name}</h1>
                <Sheet className="mt-8">
                    <p className="text-base">{t('Every permission. Cannot be changed.')}</p>
                    <Link href="/admin/roles" className={`${buttonClass('secondary')} mt-6`}>
                        {t('Back to roles')}
                    </Link>
                </Sheet>
            </AdminLayout>
        );
    }

    const locked = !can_manage;
    const title = role ? role.name : t('New role');
    const dialogErrors = { reason: errors.reason, code: errors.code };

    return (
        <AdminLayout>
            <Head title={title} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{title}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}
            {errors.role && (
                <Notice tone="error" className="mt-6">
                    {errors.role}
                </Notice>
            )}
            {locked && <Notice className="mt-6">{t('You can view this role but not change it.')}</Notice>}

            <Sheet className="mt-8">
                <form onSubmit={submit} className="space-y-6">
                    <Field label={t('Name')} htmlFor="name" error={form.errors.name}>
                        <input
                            id="name"
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                            className={inputClass}
                            minLength={3}
                            maxLength={100}
                            disabled={locked}
                            required
                        />
                    </Field>

                    <Field label={t('Description')} htmlFor="description" error={form.errors.description}>
                        <textarea
                            id="description"
                            rows={2}
                            maxLength={500}
                            value={form.data.description}
                            onChange={(e) => form.setData('description', e.target.value)}
                            className={inputClass}
                            disabled={locked}
                        />
                    </Field>

                    <div className="space-y-5">
                        <h2 className="font-display text-xl font-bold">{t('Permissions')}</h2>
                        {form.errors.permissions && (
                            <p role="alert" className="text-sm font-semibold text-danger">
                                {form.errors.permissions}
                            </p>
                        )}

                        {groups.map((group) => (
                            <fieldset key={group} className="rounded-lg border border-line p-4">
                                <legend className="px-2 text-base font-semibold">{t(group)}</legend>
                                <ul className="space-y-2">
                                    {catalogue
                                        .filter((permission) => permission.group === group)
                                        .map((permission) => {
                                            const checked = form.data.permissions.includes(permission.name);
                                            const hint = permission.grantable
                                                ? null
                                                : permission.name === 'admins.edit' ||
                                                    permission.name === 'roles.manage'
                                                  ? t('Only a super admin can give this')
                                                  : t('You do not have this permission');

                                            return (
                                                <li key={permission.name}>
                                                    <label className="flex flex-wrap items-center gap-3">
                                                        <input
                                                            type="checkbox"
                                                            className="size-5"
                                                            checked={checked}
                                                            disabled={locked || (!permission.grantable && !checked)}
                                                            onChange={(e) => toggle(permission.name, e.target.checked)}
                                                        />
                                                        <span dir="ltr" className="font-semibold">
                                                            {permission.name}
                                                        </span>
                                                        <span
                                                            className={`rounded-full border px-2 py-0.5 text-sm font-semibold ${levelClass[permission.level]}`}
                                                        >
                                                            {t(permission.level)}
                                                        </span>
                                                        {hint && <span className="text-sm text-muted">{hint}</span>}
                                                    </label>
                                                </li>
                                            );
                                        })}
                                </ul>
                            </fieldset>
                        ))}

                        {role && role.unknown_permissions.length > 0 && (
                            <fieldset className="rounded-lg border border-line p-4">
                                <legend className="px-2 text-base font-semibold">{t('No longer exists')}</legend>
                                <ul className="space-y-2">
                                    {role.unknown_permissions.map((name) => (
                                        <li key={name}>
                                            <label className="flex items-center gap-3">
                                                <input
                                                    type="checkbox"
                                                    className="size-5"
                                                    checked={form.data.permissions.includes(name)}
                                                    disabled={locked}
                                                    onChange={(e) => toggle(name, e.target.checked)}
                                                />
                                                <span dir="ltr" className="font-semibold">
                                                    {name}
                                                </span>
                                            </label>
                                        </li>
                                    ))}
                                </ul>
                            </fieldset>
                        )}
                    </div>

                    {can_manage && (
                        <div className="flex flex-wrap gap-3">
                            <Button type="submit" disabled={form.processing}>
                                {t('Save role')}
                            </Button>
                            {role && admins_count === 0 && (
                                <Button variant="danger" onClick={() => setConfirming('delete')}>
                                    {t('Delete role')}
                                </Button>
                            )}
                        </div>
                    )}
                </form>
            </Sheet>

            <Link
                href="/admin/roles"
                className="mt-6 inline-block font-semibold text-lapis underline underline-offset-4"
            >
                {t('Back to roles')}
            </Link>

            <CriticalActionDialog
                open={confirming !== null}
                title={confirming === 'delete' ? t('Delete this role?') : t('Save this role?')}
                description={
                    confirming === 'delete'
                        ? t('The role is removed for good.')
                        : summary || t('Nothing about the permissions changes.')
                }
                confirmLabel={confirming === 'delete' ? t('Delete role') : t('Save role')}
                processing={processing}
                errors={dialogErrors}
                onConfirm={confirm}
                onCancel={() => setConfirming(null)}
            />
        </AdminLayout>
    );
}
