import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import { useTranslate } from '../../lib/i18n';
import type { DirectoryCategory, DirectoryCountry, DirectoryFilter, DirectoryStatus } from '../../types/adminDirectory';
import { Button, Field, inputClass } from '../ui';

/**
 * The filters of an admin directory (users, vendors): a GET form on the current page. The country is required.
 * Changing a select applies at once and keeps the other filters; page is dropped so a result never opens past its end.
 */
export default function DirectoryFilters({
    countries,
    filters,
    statuses,
    categories,
    onlyUsers = false,
}: {
    countries: DirectoryCountry[];
    filters: DirectoryFilter;
    statuses?: DirectoryStatus[];
    categories?: DirectoryCategory[];
    onlyUsers?: boolean;
}) {
    const t = useTranslate();
    const { url, props } = usePage<{ errors: Record<string, string> }>();
    const path = url.split('?')[0];
    const errors = props.errors ?? {};

    const [values, setValues] = useState({
        country: filters.country ? String(filters.country) : '',
        activated: filters.activated ?? '',
        blocked: filters.blocked ?? '',
        status: filters.status ?? '',
        category: filters.category ? String(filters.category) : '',
        created_before: filters.created_before ?? '',
        search: filters.search ?? '',
    });

    const apply = (next: typeof values) => {
        const query = Object.fromEntries(Object.entries(next).filter(([, value]) => value !== ''));
        router.get(path, query, { preserveState: true });
    };

    const change = (name: keyof typeof values, value: string, now = false) => {
        const next = { ...values, [name]: value };
        setValues(next);
        if (now) {
            apply(next);
        }
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        apply(values);
    };

    return (
        <form onSubmit={submit} className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <Field label={t('Country')} htmlFor="country" error={errors.country}>
                <select
                    id="country"
                    name="country"
                    required
                    value={values.country}
                    onChange={(e) => change('country', e.target.value, e.target.value !== '')}
                    className={inputClass}
                >
                    <option value="">{t('Choose a country')}</option>
                    {countries.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.country_name}
                        </option>
                    ))}
                </select>
            </Field>

            <Field label={t('Activated')} htmlFor="activated" error={errors.activated}>
                <select
                    id="activated"
                    name="activated"
                    value={values.activated}
                    onChange={(e) => change('activated', e.target.value, true)}
                    className={inputClass}
                >
                    <option value="">{t('All')}</option>
                    <option value="yes">{t('Activated')}</option>
                    <option value="no">{t('Not activated')}</option>
                </select>
            </Field>

            {!onlyUsers && statuses && (
                <Field label={t('Status')} htmlFor="status" error={errors.status}>
                    <select
                        id="status"
                        name="status"
                        value={values.status}
                        onChange={(e) => change('status', e.target.value, true)}
                        className={inputClass}
                    >
                        <option value="">{t('All')}</option>
                        {statuses.map((s) => (
                            <option key={s.value} value={s.value}>
                                {s.label}
                            </option>
                        ))}
                    </select>
                </Field>
            )}

            {categories && (
                <Field label={t('Category')} htmlFor="category" error={errors.category}>
                    <select
                        id="category"
                        name="category"
                        value={values.category}
                        onChange={(e) => change('category', e.target.value, true)}
                        className={inputClass}
                    >
                        <option value="">{t('All')}</option>
                        {categories.map((c) => (
                            <option key={c.id} value={c.id}>
                                {t(c.name)}
                            </option>
                        ))}
                    </select>
                </Field>
            )}

            {!statuses && (
                <Field label={t('Blocked')} htmlFor="blocked" error={errors.blocked}>
                    <select
                        id="blocked"
                        name="blocked"
                        value={values.blocked}
                        onChange={(e) => change('blocked', e.target.value, true)}
                        className={inputClass}
                    >
                        <option value="">{t('All')}</option>
                        <option value="yes">{t('Blocked')}</option>
                        <option value="no">{t('Not blocked')}</option>
                    </select>
                </Field>
            )}

            <Field label={t('Created before')} htmlFor="created_before" error={errors.created_before}>
                <input
                    id="created_before"
                    name="created_before"
                    type="date"
                    value={values.created_before}
                    onChange={(e) => change('created_before', e.target.value)}
                    className={inputClass}
                />
            </Field>

            <Field label={t('Search')} htmlFor="search" error={errors.search}>
                <input
                    id="search"
                    name="search"
                    type="search"
                    maxLength={100}
                    value={values.search}
                    onChange={(e) => change('search', e.target.value)}
                    className={inputClass}
                />
            </Field>

            <div className="flex items-end">
                <Button type="submit">{t('Apply')}</Button>
            </div>
        </form>
    );
}
