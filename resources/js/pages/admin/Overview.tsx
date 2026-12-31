import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import StatsPanels from '../../components/StatsPanels';
import type { Stats } from '../../components/StatsPanels';
import { Button, Field, inputClass } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import { useAdminTime } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';

export default function Overview({
    stats,
    totals,
    from,
    to,
}: {
    stats: Stats;
    totals: { active_vendors: number; users: number };
    from: string;
    to: string;
}) {
    const t = useTranslate();
    const { zone } = useAdminTime();
    const [range, setRange] = useState({ from, to });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        router.get('/admin/overview', range, { preserveState: true });
    };

    return (
        <AdminLayout>
            <Head title={t('Platform overview')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Platform overview')}</h1>
            <p className="mt-3 text-base text-muted">
                {t('Appointments of every vendor that start from :from to :to, in :zone days.', { from, to, zone })}
            </p>

            <dl className="mt-6 grid gap-4 sm:grid-cols-2">
                <div className="rounded-2xl border border-edge bg-white p-5">
                    <dt className="text-sm font-semibold text-muted">{t('Active vendors')}</dt>
                    <dd className="mt-1 font-display text-4xl font-bold">{totals.active_vendors}</dd>
                </div>
                <div className="rounded-2xl border border-edge bg-white p-5">
                    <dt className="text-sm font-semibold text-muted">{t('Users')}</dt>
                    <dd className="mt-1 font-display text-4xl font-bold">{totals.users}</dd>
                </div>
            </dl>

            <form onSubmit={submit} className="mt-6 flex flex-wrap items-end gap-4">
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

            <StatsPanels stats={stats} cancelledBy="platform" />
        </AdminLayout>
    );
}
