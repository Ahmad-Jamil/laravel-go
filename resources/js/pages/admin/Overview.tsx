import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import StatsPanels from '../../components/StatsPanels';
import type { Stats } from '../../components/StatsPanels';
import { Button, Field, Notice, Sheet, inputClass } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import PageHeader from '../../components/admin/PageHeader';
import { useTranslate } from '../../lib/i18n';

type Country = { id: number; country_name: string };

type Row = {
    country: Country;
    users: number;
    active_vendors: number;
    booked: number;
    completed: number;
    cancelled: number;
    no_show: number;
    average_rating: number;
    review_count: number;
};

const headClass = 'p-4 text-start font-semibold';

export default function Overview({
    rows,
    total,
    stats,
    from,
    to,
    countries,
    country,
    country_unsupported,
    timezone,
}: {
    rows: Row[];
    total: Row;
    stats: Stats | null;
    from: string;
    to: string;
    countries: Country[];
    country: number | null;
    country_unsupported: boolean;
    timezone: string | null;
}) {
    const t = useTranslate();
    const [range, setRange] = useState({ from, to });
    const [picked, setPicked] = useState(country === null ? '' : String(country));

    const selected = countries.find((c) => c.id === country);
    const title = selected ? t('Overview: :country', { country: selected.country_name }) : t('Platform overview');
    const rating = (row: Row) => (row.review_count > 0 ? row.average_rating.toFixed(1) : '-');

    const show = (next: { from: string; to: string; country: string }) => {
        router.get('/admin/overview', { ...next, country: next.country || undefined }, { preserveState: true });
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        show({ ...range, country: picked });
    };

    return (
        <AdminLayout>
            <Head title={title} />

            <PageHeader title={title} />

            {country_unsupported && (
                <Notice tone="warning" className="mt-6">
                    {t('That country is not supported, so every supported country is shown.')}
                </Notice>
            )}

            <form onSubmit={submit} className="mt-6 flex flex-wrap items-end gap-4">
                <Field label={t('Country')} htmlFor="country">
                    <select
                        id="country"
                        name="country"
                        value={picked}
                        onChange={(e) => {
                            setPicked(e.target.value);
                            show({ ...range, country: e.target.value });
                        }}
                        className={inputClass}
                    >
                        <option value="">{t('All supported countries')}</option>
                        {countries.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.country_name}
                            </option>
                        ))}
                    </select>
                </Field>
                <Field label={t('From')} htmlFor="from">
                    <input
                        id="from"
                        type="date"
                        value={range.from}
                        onChange={(e) => setRange({ ...range, from: e.target.value })}
                        className={inputClass}
                    />
                </Field>
                <Field label={t('To')} htmlFor="to">
                    <input
                        id="to"
                        type="date"
                        value={range.to}
                        onChange={(e) => setRange({ ...range, to: e.target.value })}
                        className={inputClass}
                    />
                </Field>
                <Button type="submit">{t('Show')}</Button>
            </form>

            <p className="mt-4 text-base text-muted">
                {timezone
                    ? t('Appointments that start from :from to :to, in :zone days.', { from, to, zone: timezone })
                    : t('Appointments that start from :from to :to. Each country is counted in its own time zone.', {
                          from,
                          to,
                      })}
            </p>

            <section aria-labelledby="by-country" className="mt-8">
                <h2 id="by-country" className="font-display text-2xl font-bold">
                    {t('All countries')}
                </h2>

                <Sheet className="mt-4 !p-0">
                    {rows.length === 0 ? (
                        <p className="p-6 text-base text-muted">{t('No country is supported yet.')}</p>
                    ) : (
                        <div className="overflow-x-auto" role="region" tabIndex={0} aria-labelledby="by-country">
                            <table className="w-full text-start text-base">
                                <thead>
                                    <tr className="border-y border-line text-sm text-muted">
                                        <th scope="col" className={`${headClass} sm:px-6`}>
                                            {t('Country')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Users')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Active vendors')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Appointments')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Done')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Cancelled')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('No-shows')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Average rating')}
                                        </th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-line tabular-nums">
                                    {rows.map((row) => (
                                        <tr key={row.country.id}>
                                            <th scope="row" className={`${headClass} sm:px-6`}>
                                                {row.country.country_name}
                                            </th>
                                            <Cells row={row} rating={rating(row)} />
                                        </tr>
                                    ))}
                                </tbody>
                                <tfoot>
                                    <tr className="border-t-2 border-line font-bold tabular-nums">
                                        <th scope="row" className={`${headClass} sm:px-6`}>
                                            {t('Total')}
                                        </th>
                                        <Cells row={total} rating={rating(total)} />
                                    </tr>
                                </tfoot>
                            </table>
                        </div>
                    )}
                </Sheet>
            </section>

            {stats && <StatsPanels stats={stats} cancelledBy="platform" />}
        </AdminLayout>
    );
}

function Cells({ row, rating }: { row: Row; rating: string }) {
    return (
        <>
            <td className="p-4">{row.users}</td>
            <td className="p-4">{row.active_vendors}</td>
            <td className="p-4">{row.booked + row.completed + row.cancelled + row.no_show}</td>
            <td className="p-4">{row.completed}</td>
            <td className="p-4">{row.cancelled}</td>
            <td className="p-4">{row.no_show}</td>
            <td className="p-4">{rating}</td>
        </>
    );
}
