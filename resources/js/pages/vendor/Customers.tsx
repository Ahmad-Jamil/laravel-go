import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, Field, inputClass, Sheet } from '../../components/ui';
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

type CustomersProps = {
    customers: {
        data: Customer[];
        total: number;
        current_page: number;
        last_page: number;
        prev_page_url: string | null;
        next_page_url: string | null;
    };
    search: string;
    timezone: string;
};

export default function Customers({ customers, search, timezone }: CustomersProps) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const [term, setTerm] = useState(search);

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        router.get('/vendor/customers', term ? { search: term } : {}, { preserveState: true });
    };

    return (
        <AppLayout>
            <Head title={t('Customers')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Customers')}</h1>
            <p className="mt-3 text-base text-muted">
                {t('People you have appointments with. Notes you write about them are private to you.')}
            </p>

            <form onSubmit={submit} role="search" className="mt-6 flex flex-wrap items-end gap-3">
                <Field label={t('Search by name')} htmlFor="search">
                    <input
                        id="search"
                        type="search"
                        value={term}
                        onChange={(e) => setTerm(e.target.value)}
                        className={inputClass}
                    />
                </Field>
                <Button type="submit">{t('Search')}</Button>
            </form>

            <Sheet className="mt-6">
                {customers.data.length === 0 ? (
                    <p className="text-base text-muted">{t('No customers found.')}</p>
                ) : (
                    <table className="w-full text-start text-base">
                        <caption className="sr-only">{t('Customers')}</caption>
                        <thead>
                            <tr className="text-sm text-muted">
                                <th scope="col" className="py-2 text-start font-semibold">
                                    {t('Name')}
                                </th>
                                <th scope="col" className="py-2 text-start font-semibold">
                                    {t('Visits')}
                                </th>
                                <th scope="col" className="py-2 text-start font-semibold">
                                    {t('Not shown up')}
                                </th>
                                <th scope="col" className="py-2 text-start font-semibold">
                                    {t('Last visit')}
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {customers.data.map((customer) => (
                                <tr key={customer.ref} className="border-t border-line">
                                    <th scope="row" className="py-3 text-start font-semibold">
                                        <Link href={`/vendor/customers/${customer.ref}`} className="underline">
                                            {customer.name || t('Former customer')}
                                        </Link>
                                    </th>
                                    <td className="py-3 tabular-nums">{customer.visits}</td>
                                    <td className="py-3 tabular-nums">{customer.no_shows}</td>
                                    <td className="py-3">
                                        {customer.last_visit
                                            ? formatMoment(customer.last_visit, timezone, locale)
                                            : '–'}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </Sheet>

            {customers.last_page > 1 && (
                <nav aria-label={t('Pages')} className="mt-6 flex items-center justify-between gap-3">
                    {customers.prev_page_url ? (
                        <Link href={customers.prev_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Previous')}
                        </Link>
                    ) : (
                        <span />
                    )}
                    <span className="text-sm text-muted">
                        {t('Page :page of :pages', { page: customers.current_page, pages: customers.last_page })}
                    </span>
                    {customers.next_page_url ? (
                        <Link href={customers.next_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Next')}
                        </Link>
                    ) : (
                        <span />
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
