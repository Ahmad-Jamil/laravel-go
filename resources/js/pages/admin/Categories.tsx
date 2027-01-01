import { Head, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import ReasonField from '../../components/admin/ReasonField';
import { Button, Field, inputClass, Notice, Sheet } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import PageHeader from '../../components/admin/PageHeader';
import { useTranslate } from '../../lib/i18n';
import type { Category } from '../../types/vendor';

function StatusBadge({ enabled }: { enabled: boolean }) {
    const t = useTranslate();

    return (
        <span
            className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold ${
                enabled ? 'bg-emerald-100 text-emerald-800' : 'bg-line text-ink-muted'
            }`}
        >
            {enabled ? t('Enabled') : t('Disabled')}
        </span>
    );
}

function CategoryRow({ category, canEnable }: { category: Category; canEnable: boolean }) {
    const t = useTranslate();
    const enabled = category.enabled ?? false;
    const [open, setOpen] = useState(false);
    const form = useForm({ enabled: !enabled, reason: '' });
    // Only a super admin may enable; a disabled category shows no button to anyone else.
    const canAct = enabled || canEnable;

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.put(`/admin/categories/${category.id}/enabled`, {
            preserveScroll: true,
            onSuccess: () => {
                form.reset('reason');
                setOpen(false);
            },
        });
    };

    return (
        <li className="p-4 sm:px-6">
            <div className="flex flex-wrap items-center gap-3">
                <span className="min-w-0 flex-1 font-semibold">{category.name}</span>
                <StatusBadge enabled={enabled} />
                <span className="text-sm text-ink-muted">
                    {t(':count vendors', { count: category.vendors_count ?? 0 })}
                </span>
                {canAct && (
                    <Button variant={enabled ? 'danger' : 'secondary'} onClick={() => setOpen((value) => !value)}>
                        {enabled ? t('Disable') : t('Enable')}
                    </Button>
                )}
            </div>

            {open && (
                <form onSubmit={submit} className="mt-4 space-y-3">
                    <ReasonField
                        id={`reason-${category.id}`}
                        value={form.data.reason}
                        onChange={(value) => form.setData('reason', value)}
                        error={form.errors.reason}
                    />
                    {(form.errors as Record<string, string | undefined>).category && (
                        <p role="alert" className="text-sm font-semibold text-danger">
                            {(form.errors as Record<string, string | undefined>).category}
                        </p>
                    )}
                    <div className="flex gap-3">
                        <Button type="submit" variant={enabled ? 'danger' : 'primary'} disabled={form.processing}>
                            {enabled ? t('Disable category') : t('Enable category')}
                        </Button>
                        <Button variant="secondary" onClick={() => setOpen(false)}>
                            {t('Cancel')}
                        </Button>
                    </div>
                </form>
            )}
        </li>
    );
}

export default function Categories({ categories, can_enable }: { categories: Category[]; can_enable: boolean }) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;
    const form = useForm({ name: '', reason: '' });

    const add = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post('/admin/categories', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    return (
        <AdminLayout>
            <Head title={t('Categories')} />

            <PageHeader title={t('Categories')} />

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8">
                <form onSubmit={add} className="space-y-4">
                    <Field
                        label={t('New category')}
                        htmlFor="name"
                        error={form.errors.name}
                        hint={t('A new category starts disabled until a super admin enables it.')}
                    >
                        <input
                            id="name"
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                            className={inputClass}
                            required
                        />
                    </Field>
                    <ReasonField
                        value={form.data.reason}
                        onChange={(value) => form.setData('reason', value)}
                        error={form.errors.reason}
                    />
                    <Button type="submit" disabled={form.processing}>
                        {t('Add category')}
                    </Button>
                </form>
            </Sheet>

            <Sheet className="mt-8 !p-0">
                <ul className="divide-y divide-line">
                    {categories.map((category) => (
                        <CategoryRow key={category.id} category={category} canEnable={can_enable} />
                    ))}
                </ul>
            </Sheet>
        </AdminLayout>
    );
}
