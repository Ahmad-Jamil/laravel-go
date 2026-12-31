import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import CriticalActionDialog from '../../../components/admin/CriticalActionDialog';
import type { Confirmation } from '../../../components/admin/CriticalActionDialog';
import { Button, Field, inputClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useTranslate } from '../../../lib/i18n';
import type { AdminFormValues, RoleOption } from '../../../types/adminAccounts';

export default function Form({
    target: admin,
    countries,
    roles,
}: {
    target: AdminFormValues | null;
    countries: { id: number; name: string }[];
    roles: RoleOption[];
}) {
    const t = useTranslate();
    const { errors } = usePage<{ errors: Record<string, string> }>().props;
    const [confirming, setConfirming] = useState(false);
    const [processing, setProcessing] = useState(false);

    const form = useForm({
        name: admin?.name ?? '',
        email: admin?.email ?? '',
        country_id: admin?.country_id ?? countries[0]?.id ?? 0,
        role_ids: admin?.role_ids ?? [],
    });

    const toggle = (id: number, checked: boolean) =>
        form.setData('role_ids', checked ? [...form.data.role_ids, id] : form.data.role_ids.filter((r) => r !== id));

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        if (admin) {
            setConfirming(true);
        } else {
            form.post('/admin/admins');
        }
    };

    const confirm = (confirmation: Confirmation) => {
        if (!admin) return;
        setProcessing(true);
        form.transform((data) => ({ country_id: data.country_id, role_ids: data.role_ids, ...confirmation }));
        form.put(`/admin/admins/${admin.id}`, {
            preserveScroll: true,
            onSuccess: () => setConfirming(false),
            onError: (problems) => {
                if (!problems.reason && !problems.code) setConfirming(false);
            },
            onFinish: () => setProcessing(false),
        });
    };

    const title = admin ? t('Edit roles and country') : t('Invite admin');
    const back = admin ? `/admin/admins/${admin.id}` : '/admin/admins';

    return (
        <AdminLayout>
            <Head title={title} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{title}</h1>

            {errors.admin && (
                <Notice tone="error" className="mt-6">
                    {errors.admin}
                </Notice>
            )}

            <Sheet className="mt-8">
                <form onSubmit={submit} className="space-y-6">
                    <Field label={t('Name')} htmlFor="name" error={form.errors.name}>
                        <input
                            id="name"
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                            className={inputClass}
                            minLength={2}
                            maxLength={100}
                            readOnly={admin !== null}
                            required
                        />
                    </Field>

                    <Field label={t('Work email')} htmlFor="email" error={form.errors.email}>
                        <input
                            id="email"
                            type="email"
                            dir="ltr"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            className={inputClass}
                            maxLength={255}
                            readOnly={admin !== null}
                            required
                        />
                    </Field>

                    <Field label={t('Country')} htmlFor="country_id" error={form.errors.country_id}>
                        <select
                            id="country_id"
                            value={form.data.country_id}
                            onChange={(e) => form.setData('country_id', Number(e.target.value))}
                            className={inputClass}
                            required
                        >
                            {countries.map((country) => (
                                <option key={country.id} value={country.id}>
                                    {country.name}
                                </option>
                            ))}
                        </select>
                    </Field>

                    <fieldset className="rounded-lg border border-line p-4">
                        <legend className="px-2 text-base font-semibold">{t('Roles')}</legend>
                        {form.errors.role_ids && (
                            <p role="alert" className="mb-2 text-sm font-semibold text-danger">
                                {form.errors.role_ids}
                            </p>
                        )}
                        {roles.length === 0 ? (
                            <p className="text-base text-muted">{t('There are no roles yet.')}</p>
                        ) : (
                            <ul className="space-y-2">
                                {roles.map((role) => (
                                    <li key={role.id}>
                                        <label className="flex flex-wrap items-center gap-3">
                                            <input
                                                type="checkbox"
                                                className="size-5"
                                                checked={form.data.role_ids.includes(role.id)}
                                                disabled={!role.grantable}
                                                onChange={(e) => toggle(role.id, e.target.checked)}
                                            />
                                            <span className="font-semibold">{role.name}</span>
                                            {!role.grantable && (
                                                <span className="text-sm text-muted">
                                                    {t('You cannot give this role.')}
                                                </span>
                                            )}
                                        </label>
                                    </li>
                                ))}
                            </ul>
                        )}
                        <p className="mt-3 text-sm text-muted">
                            {t('With no role, the admin sees the "No access yet" page.')}
                        </p>
                    </fieldset>

                    <div className="flex flex-wrap gap-3">
                        <Button type="submit" disabled={form.processing}>
                            {admin ? t('Save changes') : t('Send invitation')}
                        </Button>
                    </div>
                </form>
            </Sheet>

            <Link href={back} className="mt-6 inline-block font-semibold text-lapis underline underline-offset-4">
                {admin ? t('Back to admin') : t('Back to admins')}
            </Link>

            <CriticalActionDialog
                open={confirming}
                title={t('Save these changes?')}
                description={t('The admin gets the roles and country you chose.')}
                confirmLabel={t('Save changes')}
                processing={processing}
                errors={{ reason: errors.reason, code: errors.code }}
                onConfirm={confirm}
                onCancel={() => setConfirming(false)}
            />
        </AdminLayout>
    );
}
