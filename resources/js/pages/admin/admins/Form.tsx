import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import ReasonField from '../../../components/admin/ReasonField';
import { Button, Field, inputClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import PageHeader from '../../../components/admin/PageHeader';
import { useTranslate } from '../../../lib/i18n';
import type { AdminFormValues, RoleOption } from '../../../types/adminAccounts';

export default function Form({
    target: admin,
    countries,
    roles,
}: {
    target: AdminFormValues | null;
    countries: { id: number; name: string; phone_extension: string }[];
    roles: RoleOption[];
}) {
    const t = useTranslate();
    const { errors } = usePage<{ errors: Record<string, string> }>().props;

    const form = useForm({
        name: admin?.name ?? '',
        email: admin?.email ?? '',
        phone: admin?.phone ?? '',
        country_id: admin?.country_id ?? countries[0]?.id ?? 0,
        role_ids: admin?.role_ids ?? [],
        reason: '',
    });

    const toggle = (id: number, checked: boolean) =>
        form.setData('role_ids', checked ? [...form.data.role_ids, id] : form.data.role_ids.filter((r) => r !== id));

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();

        if (admin) {
            form.transform((data) => ({
                country_id: data.country_id,
                phone: data.phone,
                role_ids: data.role_ids,
                reason: data.reason,
            }));
            form.put(`/admin/admins/${admin.id}`, { preserveScroll: true });
        } else {
            form.transform(({ name, email, phone, country_id, role_ids, reason }) => ({
                name,
                email,
                phone,
                country_id,
                role_ids,
                reason,
            }));
            form.post('/admin/admins');
        }
    };

    const extension = countries.find((country) => country.id === form.data.country_id)?.phone_extension ?? '';
    const title = admin ? t('Edit roles and country') : t('Invite admin');
    const back = admin ? `/admin/admins/${admin.id}` : '/admin/admins';

    return (
        <AdminLayout>
            <Head title={title} />

            <PageHeader title={title} />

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

                    <Field
                        label={t('Phone')}
                        htmlFor="phone"
                        hint={
                            admin
                                ? t('Receives the login code. Leave it as it is to keep it.')
                                : t('Receives the login code on a new device.')
                        }
                        error={form.errors.phone}
                    >
                        <div className="flex items-stretch gap-2" dir="ltr">
                            {!form.data.phone.trim().startsWith('+') && (
                                <span className="flex items-center rounded-lg border border-line px-3 text-base text-muted">
                                    {extension}
                                </span>
                            )}
                            <input
                                id="phone"
                                type="tel"
                                inputMode="tel"
                                autoComplete="off"
                                value={form.data.phone}
                                onChange={(e) => form.setData('phone', e.target.value)}
                                className={inputClass}
                                maxLength={30}
                                required={!admin}
                            />
                        </div>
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

                    <ReasonField
                        value={form.data.reason}
                        onChange={(value) => form.setData('reason', value)}
                        error={form.errors.reason}
                    />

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
        </AdminLayout>
    );
}
