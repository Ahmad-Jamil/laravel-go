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
    /** One joined search bar for the home page hero. */
    bar?: boolean;
};

/** The vendor search. It is a plain GET, so every result page has a shareable address. */
export default function SearchForm({
    filters = {},
    categories = [],
    myArea = null,
    compact = false,
    bar = false,
}: Props) {
    const t = useTranslate();
    const [q, setQ] = useState(filters.q ?? '');
    const [category, setCategory] = useState(filters.category ? String(filters.category) : '');
    const [type, setType] = useState<string>(filters.type ?? '');
    const [area, setArea] = useState(filters.area ?? '');
    const [sort, setSort] = useState<string>(filters.sort ?? '');
    const [available, setAvailable] = useState<string>(filters.available ?? '');
    const [minRating, setMinRating] = useState(filters.min_rating ? String(filters.min_rating) : '');

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();

        const params = Object.fromEntries(
            Object.entries({
                q: q.trim(),
                category,
                type,
                area: area.trim(),
                sort,
                available,
                min_rating: minRating,
            }).filter(([, value]) => value !== ''),
        );

        router.get('/vendors', params);
    };

    if (bar) {
        return (
            <form
                onSubmit={submit}
                className="flex flex-col gap-2 rounded-2xl border border-line bg-white p-2 shadow-sm focus-within:border-lapis focus-within:ring-2 focus-within:ring-lapis sm:flex-row sm:items-center"
            >
                <label htmlFor="q" className="sr-only">
                    {t('Name')}
                </label>
                <input
                    id="q"
                    type="search"
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                    placeholder={t('Search by name')}
                    className="min-h-12 min-w-0 flex-1 rounded-lg bg-transparent px-4 text-lg text-ink placeholder:text-muted/70 focus:outline-none"
                />
                <span aria-hidden="true" className="hidden h-8 w-px bg-line sm:block" />
                <label htmlFor="area" className="sr-only">
                    {t('Area or city')}
                </label>
                <input
                    id="area"
                    value={area}
                    onChange={(e) => setArea(e.target.value)}
                    placeholder={t('Area or city')}
                    className="min-h-12 min-w-0 rounded-lg bg-transparent px-4 text-lg text-ink placeholder:text-muted/70 focus:outline-none sm:w-56"
                />
                <Button type="submit" className="sm:px-8">
                    {t('Search')}
                </Button>
            </form>
        );
    }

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

                    <Field label={t('Availability')} htmlFor="available">
                        <select
                            id="available"
                            value={available}
                            onChange={(e) => setAvailable(e.target.value)}
                            className={inputClass}
                        >
                            <option value="">{t('Any time')}</option>
                            <option value="today">{t('Free today')}</option>
                            <option value="week">{t('Free this week')}</option>
                        </select>
                    </Field>

                    <Field label={t('Rating')} htmlFor="min_rating">
                        <select
                            id="min_rating"
                            value={minRating}
                            onChange={(e) => setMinRating(e.target.value)}
                            className={inputClass}
                        >
                            <option value="">{t('Any rating')}</option>
                            {[4, 3, 2, 1].map((stars) => (
                                <option key={stars} value={stars}>
                                    {t(':stars stars and up', { stars })}
                                </option>
                            ))}
                        </select>
                    </Field>

                    <Field label={t('Sort by')} htmlFor="sort">
                        <select id="sort" value={sort} onChange={(e) => setSort(e.target.value)} className={inputClass}>
                            <option value="">{t('Name')}</option>
                            <option value="rating">{t('Top rated')}</option>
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
