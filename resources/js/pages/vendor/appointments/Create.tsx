import { Head, Link, useForm } from '@inertiajs/react';
import { useState, type SyntheticEvent } from 'react';

import SlotPicker from '../../../components/SlotPicker';
import { spanLabel } from '../../../lib/appointments';
import type { BookableService } from '../../../lib/appointments';
import { Button, Field, inputClass, Notice, Sheet } from '../../../components/ui';
import AppLayout from '../../../layouts/AppLayout';
import { useTranslate } from '../../../lib/i18n';

type Country = { id: number; country_name: string; phone_extension: string };

type Candidate = {
    kind: 'user' | 'vendor' | 'customer';
    user_id: number | null;
    vendor_customer_id: number | null;
    name: string;
    phone: string;
    country_id: number;
    vendor_name?: string;
    mine: boolean;
};

type CreateProps = { countries: Country[]; country_id: number; timezone: string; services: BookableService[] };

type Found = { phone: string; name: string; country: number } | null;

/** A vendor books an appointment for someone who phoned. The phone finds an existing customer, and a new one is added by name. */
export default function Create({ countries, country_id, timezone, services }: CreateProps) {
    const t = useTranslate();
    const form = useForm({
        service_id: null as number | null,
        starts_at: '',
        note: '',
        country_id,
        phone: '',
        name: '',
        user_id: null as number | null,
        vendor_customer_id: null as number | null,
    });
    const [candidates, setCandidates] = useState<Candidate[] | null>(null);
    const [searched, setSearched] = useState<Found>(null);
    const [searching, setSearching] = useState(false);
    const [failed, setFailed] = useState(false);
    // 'new' is "none of these"; otherwise the index of the chosen candidate.
    const [choice, setChoice] = useState<'new' | number | null>(null);

    const phoneOk = /^[0-9]{4,15}$/.test(form.data.phone);
    const nameOk = form.data.name.trim().length >= 2;

    const search = async () => {
        setSearching(true);
        setFailed(false);
        setChoice(null);
        form.setData((data) => ({ ...data, user_id: null, vendor_customer_id: null }));

        const query = new URLSearchParams({ country_id: String(form.data.country_id) });
        if (phoneOk) query.set('phone', form.data.phone);
        else if (nameOk) query.set('name', form.data.name.trim());

        try {
            const response = await fetch(`/vendor/customers/lookup?${query}`, {
                headers: { Accept: 'application/json' },
            });
            if (!response.ok) throw new Error(String(response.status));

            const data: { candidates: Candidate[] } = await response.json();
            setCandidates(data.candidates);
            setSearched({ phone: form.data.phone, name: form.data.name, country: form.data.country_id });
            setChoice(data.candidates.length === 0 ? 'new' : null);
        } catch {
            setFailed(true);
        } finally {
            setSearching(false);
        }
    };

    const pick = (next: 'new' | number) => {
        setChoice(next);

        if (next === 'new' || !candidates) {
            form.setData((data) => ({ ...data, user_id: null, vendor_customer_id: null }));
            return;
        }

        const candidate = candidates[next];
        form.setData((data) => ({
            ...data,
            user_id: candidate.user_id,
            vendor_customer_id: candidate.vendor_customer_id,
            country_id: candidate.country_id || data.country_id,
            phone: candidate.kind === 'customer' ? candidate.phone : data.phone,
            name: candidate.kind === 'customer' ? candidate.name : data.name,
        }));
    };

    const chosenCustomer = typeof choice === 'number';
    const ready =
        form.data.starts_at !== '' && phoneOk && choice !== null && (chosenCustomer || nameOk) && !form.processing;

    // A changed phone or name means the shown candidates are no longer the answer.
    const stale =
        searched !== null &&
        (searched.phone !== form.data.phone || searched.country !== form.data.country_id) &&
        choice !== 'new' &&
        !chosenCustomer;

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post('/vendor/appointments');
    };

    return (
        <AppLayout width="form">
            <Head title={t('New appointment')} />

            <Link
                href="/appointments?tab=with-me"
                className="text-base font-semibold text-lapis underline underline-offset-4"
            >
                {t('Back to appointments')}
            </Link>

            <h1 className="mt-4 font-display text-4xl font-bold sm:text-5xl">{t('New appointment')}</h1>
            <p className="mt-2 text-base text-muted">
                {t('Book a time for a customer who phoned you. They are told if they have an account.')}
            </p>

            <form onSubmit={submit} className="mt-8 space-y-8">
                <Sheet>
                    <h2 className="font-display text-2xl font-bold">{t('Who is the customer?')}</h2>

                    <div className="mt-4 grid gap-4 sm:grid-cols-2">
                        <Field label={t('Country of the phone')} htmlFor="country_id" error={form.errors.country_id}>
                            <select
                                id="country_id"
                                value={form.data.country_id}
                                onChange={(e) => form.setData('country_id', Number(e.target.value))}
                                className={inputClass}
                            >
                                {countries.map((country) => (
                                    <option key={country.id} value={country.id}>
                                        {country.country_name} ({country.phone_extension})
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field label={t('Phone')} htmlFor="phone" error={form.errors.phone}>
                            <input
                                id="phone"
                                type="tel"
                                inputMode="numeric"
                                value={form.data.phone}
                                onChange={(e) => form.setData('phone', e.target.value.replace(/\D/g, ''))}
                                className={inputClass}
                            />
                        </Field>

                        <Field
                            label={t('Name')}
                            htmlFor="name"
                            error={form.errors.name}
                            hint={t('For a new customer. To find one of your customers, type part of their name.')}
                            wide
                        >
                            <input
                                id="name"
                                type="text"
                                maxLength={100}
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                className={inputClass}
                            />
                        </Field>
                    </div>

                    <div className="mt-4">
                        <Button variant="secondary" disabled={searching || (!phoneOk && !nameOk)} onClick={search}>
                            {searching ? t('Searching...') : t('Find customer')}
                        </Button>
                    </div>

                    {failed && (
                        <Notice tone="error" className="mt-4">
                            {t('The search failed. Try again in a moment.')}
                        </Notice>
                    )}

                    {candidates !== null && (
                        <fieldset className="mt-6">
                            <legend className="text-base font-semibold">
                                {candidates.length > 0
                                    ? t('Is it one of these?')
                                    : t('Nobody found. Add a new customer.')}
                            </legend>

                            <ul className="mt-3 space-y-2">
                                {candidates.map((candidate, index) => (
                                    <li key={`${candidate.kind}-${candidate.user_id}-${candidate.vendor_customer_id}`}>
                                        <label className="flex min-h-11 cursor-pointer items-start gap-3 rounded-lg border border-line px-4 py-3 has-[:checked]:border-lapis has-[:checked]:bg-paper">
                                            <input
                                                type="radio"
                                                name="customer"
                                                checked={choice === index}
                                                onChange={() => pick(index)}
                                                className="mt-1"
                                            />
                                            <span>
                                                <span className="block font-semibold">{candidate.name}</span>
                                                <span className="block text-sm text-muted">
                                                    {candidate.phone}
                                                    {candidate.kind === 'vendor' && candidate.vendor_name
                                                        ? ` · ${t('Vendor')}: ${candidate.vendor_name}`
                                                        : ''}
                                                    {candidate.mine ? ` · ${t('Your customer')}` : ''}
                                                    {candidate.kind === 'user' || candidate.kind === 'vendor'
                                                        ? ` · ${t('Has an account')}`
                                                        : ''}
                                                </span>
                                            </span>
                                        </label>
                                    </li>
                                ))}

                                <li>
                                    <label className="flex min-h-11 cursor-pointer items-center gap-3 rounded-lg border border-line px-4 py-3 has-[:checked]:border-lapis has-[:checked]:bg-paper">
                                        <input
                                            type="radio"
                                            name="customer"
                                            checked={choice === 'new'}
                                            onChange={() => pick('new')}
                                        />
                                        <span className="font-semibold">{t('None of these, a new customer')}</span>
                                    </label>
                                </li>
                            </ul>

                            {candidates.some((c) => c.kind !== 'customer') && (
                                <p className="mt-3 text-sm text-muted">
                                    {t('Only part of the name is shown. Ask the caller to confirm who they are.')}
                                </p>
                            )}
                        </fieldset>
                    )}

                    {stale && (
                        <p className="mt-3 text-sm text-muted">{t('The phone changed. Find the customer again.')}</p>
                    )}
                    {form.errors.user_id && (
                        <p role="alert" className="mt-3 text-sm font-semibold text-danger">
                            {form.errors.user_id}
                        </p>
                    )}
                </Sheet>

                <Sheet>
                    <h2 className="font-display text-2xl font-bold">{t('When?')}</h2>

                    <div className="mt-4 space-y-4">
                        {services.length > 0 && (
                            <Field label={t('Service')} htmlFor="service" error={form.errors.service_id}>
                                <select
                                    id="service"
                                    value={form.data.service_id ?? ''}
                                    onChange={(e) =>
                                        form.setData((data) => ({
                                            ...data,
                                            service_id: e.target.value ? Number(e.target.value) : null,
                                            starts_at: '',
                                        }))
                                    }
                                    className={inputClass}
                                >
                                    <option value="">{t('Choose a service')}</option>
                                    {services.map((service) => (
                                        <option key={service.id} value={service.id}>
                                            {service.name} · {spanLabel(t, service.duration_minutes)}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                        )}

                        {(services.length === 0 || form.data.service_id !== null) && (
                            <SlotPicker
                                key={form.data.service_id ?? 'none'}
                                vendorId={0}
                                slotsUrl="/vendor/slots"
                                serviceId={form.data.service_id}
                                timezone={timezone}
                                value={form.data.starts_at}
                                onChange={(startsAt) => form.setData('starts_at', startsAt)}
                            />
                        )}

                        {form.errors.starts_at && (
                            <p role="alert" className="text-sm font-semibold text-danger">
                                {form.errors.starts_at}
                            </p>
                        )}

                        <Field label={t('Note (optional)')} htmlFor="note" error={form.errors.note}>
                            <textarea
                                id="note"
                                rows={3}
                                maxLength={500}
                                value={form.data.note}
                                onChange={(e) => form.setData('note', e.target.value)}
                                className={inputClass}
                            />
                        </Field>
                    </div>
                </Sheet>

                <Button type="submit" disabled={!ready || stale}>
                    {t('Book appointment')}
                </Button>
            </form>
        </AppLayout>
    );
}
