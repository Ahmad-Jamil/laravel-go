import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import StatsPanels from '../../components/StatsPanels';
import type { Stats } from '../../components/StatsPanels';
import { Button, buttonClass, Field, inputClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';

export default function Dashboard({
    stats,
    from,
    to,
    timezone,
}: {
    stats: Stats;
    from: string;
    to: string;
    timezone: string;
}) {
    const t = useTranslate();
    const [range, setRange] = useState({ from, to });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        router.get('/vendor/dashboard', range, { preserveState: true });
    };

    return (
        <AppLayout>
            <Head title={t('Dashboard')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Dashboard')}</h1>
            <p className="mt-3 text-base text-muted">
                {t('Appointments that start from :from to :to, in the time zone :zone.', { from, to, zone: timezone })}
            </p>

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
                <a href={`/vendor/appointments/export.csv?from=${from}&to=${to}`} className={buttonClass('secondary')}>
                    {t('Download as spreadsheet')}
                </a>
            </form>

            <StatsPanels stats={stats} cancelledBy="vendor" />
        </AppLayout>
    );
}
