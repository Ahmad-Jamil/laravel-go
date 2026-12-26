import { router } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import { useTranslate } from '../lib/i18n';
import type { Category, SearchFilters } from '../types/vendor';
import { Button, Field, inputClass } from './ui';

type Props = {
    filters?: SearchFilters;
    categories?: Category[];
    myArea?: string | null;
    /** Only the name and the area, for the home page. */
    compact?: boolean;
};

/** The vendor search. It is a plain GET, so every result page has a shareable address. */
export default function SearchForm({ filters = {}, categories = [], myArea = null, compact = false }: Props) {
    const t = useTranslate();
    const [q, setQ] = useState(filters.q ?? '');
    const [category, setCategory] = useState(filters.category ? String(filters.category) : '');
    const [type, setType] = useState<string>(filters.type ?? '');
    const [area, setArea] = useState(filters.area ?? '');

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();

        const params = Object.fromEntries(
            Object.entries({ q: q.trim(), category, type, area: area.trim() }).filter(([, value]) => value !== ''),
        );

        router.get('/vendors', params);
    };

    return (
        <form
            onSubmit={submit}
            className={`grid gap-4 ${compact ? 'sm:grid-cols-2' : 'sm:grid-cols-2 lg:grid-cols-4'}`}
        >
            <Field label={t('Name')} htmlFor="q">
                <input
                    id="q"
                    type="search"
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                    className={inputClass}
                    placeholder={t('Search by name')}
                />
            </Field>

            {!compact && (
                <>
                    <Field label={t('Category')} htmlFor="category">
                        <select
                            id="category"
                            value={category}
                            onChange={(e) => setCategory(e.target.value)}
                            className={inputClass}
                        >
                            <option value="">{t('All categories')}</option>
                            {categories.map((item) => (
                                <option key={item.id} value={item.id}>
                                    {t(item.name)}
                                </option>
                            ))}
                        </select>
                    </Field>

                    <Field label={t('Type')} htmlFor="type">
                        <select id="type" value={type} onChange={(e) => setType(e.target.value)} className={inputClass}>
                            <option value="">{t('All types')}</option>
                            <option value="company">{t('Company')}</option>
                            <option value="individual">{t('Individual')}</option>
                        </select>
                    </Field>
                </>
            )}

            <Field
                label={t('Area or city')}
                htmlFor="area"
                hint={
                    myArea && area !== myArea ? (
                        <button
                            type="button"
                            onClick={() => setArea(myArea)}
                            className="font-semibold text-lapis underline underline-offset-4"
                        >
                            {t('Use my area: :area', { area: myArea })}
                        </button>
                    ) : undefined
                }
            >
                <input id="area" value={area} onChange={(e) => setArea(e.target.value)} className={inputClass} />
            </Field>

            <div className={compact ? 'sm:col-span-2' : 'sm:col-span-2 lg:col-span-4'}>
                <Button type="submit">{t('Search')}</Button>
            </div>
        </form>
    );
}
