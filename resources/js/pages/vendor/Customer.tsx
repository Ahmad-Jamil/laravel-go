import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, Field, inputClass, Notice, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { formatMoment } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type Customer = {
    ref: string;
    name: string;
    appointments: number;
    visits: number;
    no_shows: number;
    last_visit: string | null;
};

type Visit = {
    id: number;
    starts_at: string;
    status: 'booked' | 'cancelled' | 'completed' | 'no_show';
    service_name: string | null;
    note: string | null;
};

export default function CustomerPage({
    customer,
    appointments,
    note,
    timezone,
}: {
    customer: Customer;
    appointments: Visit[];
    note: string;
    timezone: string;
}) {
    const t = useTranslate();
    const { locale, status } = usePage<{ locale: string; status?: string | null }>().props;
    const form = useForm({ body: note });

    const labels: Record<Visit['status'], string> = {
        booked: t('Booked'),
        cancelled: t('Cancelled'),
        completed: t('Done'),
        no_show: t('Not shown up'),
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.put(`/vendor/customers/${customer.ref}/note`, { preserveScroll: true });
    };

    return (
        <AppLayout width="form">
            <Head title={customer.name || t('Former customer')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{customer.name || t('Former customer')}</h1>
            <p className="mt-3 text-base text-muted">
                {t(':visits visits, :missed not shown up', { visits: customer.visits, missed: customer.no_shows })}
                {customer.last_visit && ` · ${t('Last visit')}: ${formatMoment(customer.last_visit, timezone, locale)}`}
            </p>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-6">
                <form onSubmit={submit} className="space-y-3">
                    <Field
                        label={t('Your private note')}
                        htmlFor="note"
                        error={form.errors.body}
                        hint={t('Only you can read this. The customer never sees it.')}
                    >
                        <textarea
                            id="note"
                            rows={4}
                            maxLength={2000}
                            value={form.data.body}
                            onChange={(e) => form.setData('body', e.target.value)}
                            className={inputClass}
                        />
                    </Field>
                    <Button type="submit" disabled={form.processing}>
                        {t('Save note')}
                    </Button>
                </form>
            </Sheet>

            <h2 className="mt-10 font-display text-2xl font-bold">{t('Appointments')}</h2>
            <ul className="mt-4 divide-y divide-line rounded-2xl border border-line bg-white">
                {appointments.map((visit) => (
                    <li key={visit.id} className="p-4">
                        <p className="font-semibold">{formatMoment(visit.starts_at, timezone, locale)}</p>
                        <p className="text-base text-muted">
                            {labels[visit.status]}
                            {visit.service_name && ` · ${visit.service_name}`}
                        </p>
                        {visit.note && <p className="mt-1 text-base">{visit.note}</p>}
                    </li>
                ))}
            </ul>

            <Link href="/vendor/customers" className={`${buttonClass('secondary')} mt-6`}>
                {t('Back to customers')}
            </Link>
        </AppLayout>
    );
}
