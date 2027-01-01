import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import ReasonField from '../../components/admin/ReasonField';
import { Button, Notice, Sheet, inputClass } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import { Pagination } from '../../components/admin/DataTable';
import PageHeader from '../../components/admin/PageHeader';
import { useAdminTime } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';

type Country = {
    id: number;
    name: string;
    code: string;
    timezone: string | null;
    supported_since: string | null;
};

type Page = {
    data: Country[];
    current_page: number;
    last_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
};

type Filters = { supported_search: string; available_search: string };

type CountriesProps = { supported: Page; available: Page; filters: Filters };

type Search = 'supported_search' | 'available_search';

const headClass = 'p-4 text-start font-semibold';

function SearchBox({ name, label, filters }: { name: Search; label: string; filters: Filters }) {
    const t = useTranslate();
    const [value, setValue] = useState(filters[name]);

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        const next = { ...filters, [name]: value };
        // A new search starts its own list on page one and leaves the other list where it is.
        const page = new URLSearchParams(window.location.search);
        page.delete(name === 'supported_search' ? 'supported_page' : 'available_page');
        router.get(
            '/admin/countries',
            {
                supported_search: next.supported_search || undefined,
                available_search: next.available_search || undefined,
                supported_page: page.get('supported_page') ?? undefined,
                available_page: page.get('available_page') ?? undefined,
            },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    };

    return (
        <form onSubmit={submit} className="flex flex-wrap items-end gap-3 p-4 sm:px-6">
            <input
                aria-label={label}
                placeholder={t('Name or code')}
                maxLength={100}
                value={value}
                onChange={(e) => setValue(e.target.value)}
                className={`${inputClass} min-w-0 flex-1`}
            />
            <Button type="submit" variant="secondary">
                {t('Search')}
            </Button>
        </form>
    );
}

function SupportedRow({ country }: { country: Country }) {
    const { date } = useAdminTime();

    return (
        <tr>
            <th scope="row" className="p-4 text-start font-semibold sm:px-6">
                {country.name}
            </th>
            <td className="p-4" dir="ltr">
                {country.code}
            </td>
            <td className="p-4" dir="ltr">
                {country.timezone}
            </td>
            <td className="p-4">{country.supported_since ? date(country.supported_since) : ''}</td>
        </tr>
    );
}

function AvailableRow({ country }: { country: Country }) {
    const t = useTranslate();
    const { errors } = usePage<{ errors: Record<string, string> }>().props;
    const [support, setSupport] = useState(false);
    const [reason, setReason] = useState('');
    const [submitted, setSubmitted] = useState(false);
    const [processing, setProcessing] = useState(false);

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        setSubmitted(true);
        setProcessing(true);
        router.put(
            `/admin/countries/${country.id}`,
            { supported: true, reason },
            { preserveScroll: true, onFinish: () => setProcessing(false) },
        );
    };

    return (
        <tr>
            <th scope="row" className="p-4 text-start font-semibold sm:px-6">
                {country.name}
            </th>
            <td className="p-4" dir="ltr">
                {country.code}
            </td>
            <td className="p-4">
                <form onSubmit={submit} className="flex flex-col gap-3">
                    <div className="flex flex-wrap items-center gap-4">
                        <label className="inline-flex items-center gap-2 text-base font-semibold">
                            <input
                                type="checkbox"
                                checked={support}
                                onChange={(e) => setSupport(e.target.checked)}
                                className="size-5 accent-lapis"
                            />
                            {t('Support')}
                            <span className="sr-only"> {country.name}</span>
                        </label>

                        <Button type="submit" variant="secondary" disabled={!support || processing}>
                            {t('Save')}
                        </Button>
                    </div>

                    {support && (
                        <div className="max-w-md">
                            <ReasonField
                                id={`reason-${country.id}`}
                                value={reason}
                                onChange={setReason}
                                error={submitted ? errors.reason : undefined}
                            />
                        </div>
                    )}

                    {submitted && errors.supported && <Notice tone="error">{errors.supported}</Notice>}
                </form>
            </td>
        </tr>
    );
}

export default function Countries({ supported, available, filters }: CountriesProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AdminLayout>
            <Head title={t('Countries')} />

            <PageHeader title={t('Countries')} />

            {status && <Notice className="mt-6">{status}</Notice>}

            <section aria-labelledby="supported-countries" className="mt-8">
                <h2 id="supported-countries" className="font-display text-2xl font-bold">
                    {t('Supported countries')}
                </h2>
                <p className="mt-1 text-base text-muted">{t('A supported country cannot be removed.')}</p>

                <Sheet className="mt-4 !p-0">
                    <SearchBox name="supported_search" label={t('Search supported countries')} filters={filters} />
                    {supported.data.length === 0 ? (
                        <p className="p-6 text-base text-muted">{t('No countries found.')}</p>
                    ) : (
                        <div
                            className="overflow-x-auto"
                            role="region"
                            tabIndex={0}
                            aria-labelledby="supported-countries"
                        >
                            <table className="w-full text-start text-base">
                                <thead>
                                    <tr className="border-y border-line text-sm text-muted">
                                        <th scope="col" className={`${headClass} sm:px-6`}>
                                            {t('Name')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Code')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Time zone')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Supported since')}
                                        </th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-line">
                                    {supported.data.map((country) => (
                                        <SupportedRow key={country.id} country={country} />
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                    <Pagination page={supported} className="p-4 sm:px-6" />
                </Sheet>
            </section>

            <section aria-labelledby="available-countries" className="mt-10">
                <h2 id="available-countries" className="font-display text-2xl font-bold">
                    {t('Not supported')}
                </h2>

                <Sheet className="mt-4 !p-0">
                    <SearchBox name="available_search" label={t('Search countries to support')} filters={filters} />
                    {available.data.length === 0 ? (
                        <p className="p-6 text-base text-muted">{t('No countries found.')}</p>
                    ) : (
                        <div
                            className="overflow-x-auto"
                            role="region"
                            tabIndex={0}
                            aria-labelledby="available-countries"
                        >
                            <table className="w-full text-start text-base">
                                <thead>
                                    <tr className="border-y border-line text-sm text-muted">
                                        <th scope="col" className={`${headClass} sm:px-6`}>
                                            {t('Name')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Code')}
                                        </th>
                                        <th scope="col" className={headClass}>
                                            {t('Support')}
                                        </th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-line">
                                    {available.data.map((country) => (
                                        <AvailableRow key={country.id} country={country} />
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                    <Pagination page={available} className="p-4 sm:px-6" />
                </Sheet>
            </section>
        </AdminLayout>
    );
}
