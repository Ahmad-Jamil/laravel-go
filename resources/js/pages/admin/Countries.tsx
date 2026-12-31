import { Head, Link, router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import type { SyntheticEvent } from 'react';

import CriticalActionDialog from '../../components/admin/CriticalActionDialog';
import { Button, buttonClass, Notice, Sheet, inputClass } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import { useTranslate } from '../../lib/i18n';

type Country = {
    id: number;
    name: string;
    code: string;
    supported: boolean;
    timezone: string | null;
    admins_count: number;
};

type Filters = { search: string; supported: 'all' | 'yes' | 'no' };

type CountriesProps = {
    countries: {
        data: Country[];
        current_page: number;
        last_page: number;
        total: number;
        prev_page_url: string | null;
        next_page_url: string | null;
    };
    filters: Filters;
};

type Edit = { country: Country; supported: boolean; timezone: string };

/** Browsers without Intl.supportedValuesOf (older Safari) get a plain text field; the server checks the value. */
function timeZoneNames(): string[] {
    const intl = Intl as unknown as { supportedValuesOf?: (key: string) => string[] };

    try {
        return intl.supportedValuesOf?.('timeZone') ?? [];
    } catch {
        return [];
    }
}

function CountryRow({ country, onSave }: { country: Country; onSave: (edit: Edit) => void }) {
    const t = useTranslate();
    const [supported, setSupported] = useState(country.supported);
    const [timezone, setTimezone] = useState(country.timezone ?? '');
    const dirty = supported !== country.supported || timezone !== (country.timezone ?? '');

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        onSave({ country, supported, timezone });
    };

    return (
        <li className="p-4 sm:px-6">
            <form onSubmit={submit} className="flex flex-wrap items-center gap-4">
                <div className="min-w-0 flex-1 basis-48">
                    <p className="truncate font-semibold">{country.name}</p>
                    <p className="text-sm text-muted">
                        {country.code} · {t(':count admins', { count: country.admins_count })}
                    </p>
                </div>

                <label className="inline-flex items-center gap-2 text-base font-semibold">
                    <input
                        type="checkbox"
                        role="switch"
                        checked={supported}
                        onChange={(e) => setSupported(e.target.checked)}
                        className="size-5 accent-lapis"
                    />
                    {t('Supported')}
                </label>

                <input
                    aria-label={t('Time zone')}
                    dir="ltr"
                    list="time-zones"
                    maxLength={64}
                    value={timezone}
                    onChange={(e) => setTimezone(e.target.value)}
                    className={`${inputClass} w-64`}
                />

                <Button type="submit" variant="secondary" disabled={!dirty}>
                    {t('Save')}
                </Button>
            </form>
        </li>
    );
}

export default function Countries({ countries, filters }: CountriesProps) {
    const t = useTranslate();
    const { status, errors } = usePage<{ status?: string | null; errors: Record<string, string> }>().props;
    const zones = useMemo(timeZoneNames, []);
    const [search, setSearch] = useState(filters.search);
    const [editing, setEditing] = useState<Edit | null>(null);
    const [processing, setProcessing] = useState(false);

    const filter = (values: Partial<Filters>) => {
        const next = { search, supported: filters.supported, ...values };
        router.get(
            '/admin/countries',
            { search: next.search || undefined, supported: next.supported === 'all' ? undefined : next.supported },
            { preserveState: true, replace: true },
        );
    };

    const save = (confirmation: { reason: string; code: string }) => {
        if (!editing) return;
        setProcessing(true);
        router.put(
            `/admin/countries/${editing.country.id}`,
            { supported: editing.supported, timezone: editing.timezone, ...confirmation },
            {
                preserveScroll: true,
                onSuccess: () => setEditing(null),
                onFinish: () => setProcessing(false),
            },
        );
    };

    return (
        <AdminLayout>
            <Head title={t('Countries')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Countries')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}
            {(errors.supported || errors.timezone) && (
                <Notice tone="error" className="mt-6">
                    {errors.supported ?? errors.timezone}
                </Notice>
            )}

            <Sheet className="mt-8">
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        filter({});
                    }}
                    className="flex flex-wrap items-end gap-3"
                >
                    <input
                        aria-label={t('Search countries')}
                        placeholder={t('Name or code')}
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        className={`${inputClass} min-w-0 flex-1`}
                    />
                    <select
                        aria-label={t('Show')}
                        value={filters.supported}
                        onChange={(e) => filter({ supported: e.target.value as Filters['supported'] })}
                        className={inputClass + ' w-auto'}
                    >
                        <option value="all">{t('All countries')}</option>
                        <option value="yes">{t('Supported')}</option>
                        <option value="no">{t('Not supported')}</option>
                    </select>
                    <Button type="submit" variant="secondary">
                        {t('Search')}
                    </Button>
                </form>
            </Sheet>

            <datalist id="time-zones">
                {zones.map((zone) => (
                    <option key={zone} value={zone} />
                ))}
            </datalist>

            <Sheet className="mt-8 !p-0">
                {countries.data.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('No countries found.')}</p>
                ) : (
                    <ul className="divide-y divide-line">
                        {countries.data.map((country) => (
                            <CountryRow
                                key={`${country.id}-${country.supported}-${country.timezone}`}
                                country={country}
                                onSave={setEditing}
                            />
                        ))}
                    </ul>
                )}
            </Sheet>

            <CriticalActionDialog
                open={editing !== null}
                title={t('Save this country?')}
                description={t(
                    'Admins in a country see their dates in its time zone. A country that admins use cannot be un-supported.',
                )}
                confirmLabel={t('Save country')}
                processing={processing}
                errors={errors}
                onConfirm={save}
                onCancel={() => setEditing(null)}
            />

            {countries.last_page > 1 && (
                <nav aria-label={t('Pages')} className="mt-6 flex items-center justify-between gap-3">
                    {countries.prev_page_url ? (
                        <Link href={countries.prev_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Previous')}
                        </Link>
                    ) : (
                        <span />
                    )}

                    <span className="text-sm text-muted">
                        {t('Page :page of :pages', { page: countries.current_page, pages: countries.last_page })}
                    </span>

                    {countries.next_page_url ? (
                        <Link href={countries.next_page_url} className={buttonClass('secondary', 'sm')}>
                            {t('Next')}
                        </Link>
                    ) : (
                        <span />
                    )}
                </nav>
            )}
        </AdminLayout>
    );
}
