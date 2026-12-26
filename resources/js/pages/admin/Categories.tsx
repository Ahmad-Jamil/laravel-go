import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import { Button, ConfirmDialog, Field, inputClass, Notice, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';
import type { Category } from '../../types/vendor';

function CategoryRow({ category, onDelete }: { category: Category; onDelete: (category: Category) => void }) {
    const t = useTranslate();
    const form = useForm({ name: category.name });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.put(`/admin/categories/${category.id}`, { preserveScroll: true });
    };

    return (
        <li className="p-4 sm:px-6">
            <form onSubmit={submit} className="flex flex-wrap items-start gap-3">
                <div className="min-w-0 flex-1">
                    <input
                        aria-label={t('Category name')}
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        className={inputClass}
                        required
                    />
                    {form.errors.name && (
                        <p role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                            {form.errors.name}
                        </p>
                    )}
                </div>

                <Button type="submit" variant="secondary" disabled={form.processing || !form.isDirty}>
                    {t('Rename')}
                </Button>
                <Button variant="danger" onClick={() => onDelete(category)}>
                    {t('Delete')}
                </Button>
            </form>
        </li>
    );
}

export default function Categories({ categories }: { categories: Category[] }) {
    const t = useTranslate();
    const { status, errors } = usePage<{ status?: string | null; errors: Record<string, string> }>().props;
    const form = useForm({ name: '' });
    const [deleting, setDeleting] = useState<Category | null>(null);

    const add = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post('/admin/categories', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    const confirmDelete = () => {
        if (!deleting) return;
        router.delete(`/admin/categories/${deleting.id}`, {
            preserveScroll: true,
            onFinish: () => setDeleting(null),
        });
    };

    return (
        <AppLayout width="form">
            <Head title={t('Categories')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Categories')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}
            {errors.category && (
                <Notice tone="error" className="mt-6">
                    {errors.category}
                </Notice>
            )}

            <Sheet className="mt-8">
                <form onSubmit={add} className="flex flex-wrap items-end gap-3">
                    <div className="min-w-0 flex-1">
                        <Field label={t('New category')} htmlFor="name" error={form.errors.name}>
                            <input
                                id="name"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                className={inputClass}
                                required
                            />
                        </Field>
                    </div>

                    <Button type="submit" disabled={form.processing}>
                        {t('Add category')}
                    </Button>
                </form>
            </Sheet>

            <Sheet className="mt-8 !p-0">
                <ul className="divide-y divide-line">
                    {categories.map((category) => (
                        <CategoryRow key={category.id} category={category} onDelete={setDeleting} />
                    ))}
                </ul>
            </Sheet>

            <ConfirmDialog
                open={deleting !== null}
                title={t('Delete this category?')}
                description={t('Categories that vendors still use cannot be deleted.')}
                confirmLabel={t('Delete category')}
                onConfirm={confirmDelete}
                onCancel={() => setDeleting(null)}
            />
        </AppLayout>
    );
}
