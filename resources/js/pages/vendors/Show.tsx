import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import SlotPicker from '../../components/SlotPicker';
import { Avatar, Button, buttonClass, inputClass } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { reminderChoices, reminderLabel } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';
import type { VendorCard } from '../../types/vendor';

type PublicVendor = VendorCard & {
    country: string;
    description: string | null;
    languages: string[];
    services: string[];
    booking_enabled: boolean;
    timezone: string | null;
    is_own: boolean;
    contact: { email: string; phone_prefix: string; phone: string } | null;
    has_contact: boolean;
};

function Booking({ vendor, timezone }: { vendor: PublicVendor; timezone: string }) {
    const t = useTranslate();
    const { auth } = usePage<{ auth: unknown }>().props;
    const form = useForm<{ starts_at: string; note: string; reminder_minutes: number | null }>({
        starts_at: '',
        note: '',
        reminder_minutes: null,
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post(`/vendors/${vendor.id}/appointments`);
    };

    return (
        <section className="rounded-2xl border border-line border-t-4 border-t-saffron bg-white p-5 sm:p-6 lg:sticky lg:top-24">
            <h2 className="font-display text-2xl font-bold">{t('Book an appointment')}</h2>

            {!auth ? (
                <p className="mt-2 text-base">
                    <Link href="/login" className="font-semibold text-lapis underline underline-offset-4">
                        {t('Log in')}
                    </Link>{' '}
                    {t('to book an appointment.')}
                </p>
            ) : vendor.is_own ? (
                <p className="mt-2 text-base text-muted">{t('You cannot book your own vendor.')}</p>
            ) : (
                <form onSubmit={submit} className="mt-4 space-y-4">
                    <SlotPicker
                        vendorId={vendor.id}
                        timezone={timezone}
                        value={form.data.starts_at}
                        onChange={(startsAt) => form.setData('starts_at', startsAt)}
                    />

                    {form.errors.starts_at && (
                        <p role="alert" className="text-sm font-semibold text-danger">
                            {form.errors.starts_at}
                        </p>
                    )}

                    <div>
                        <label htmlFor="note" className="mb-1.5 block text-sm font-semibold">
                            {t('Note (optional)')}
                        </label>
                        <textarea
                            id="note"
                            rows={3}
                            maxLength={500}
                            value={form.data.note}
                            onChange={(e) => form.setData('note', e.target.value)}
                            className={inputClass}
                        />
                    </div>

                    <div>
                        <label htmlFor="reminder" className="mb-1.5 block text-sm font-semibold">
                            {t('Email reminder (optional)')}
                        </label>
                        <select
                            id="reminder"
                            aria-describedby="reminder-help"
                            value={form.data.reminder_minutes ?? ''}
                            onChange={(e) =>
                                form.setData('reminder_minutes', e.target.value ? Number(e.target.value) : null)
                            }
                            className={inputClass}
                        >
                            <option value="">{t('No reminder')}</option>
                            {reminderChoices.map((minutes) => (
                                <option key={minutes} value={minutes}>
                                    {reminderLabel(t, minutes)}
                                </option>
                            ))}
                        </select>
                        <p id="reminder-help" className="mt-1 text-sm text-muted">
                            {t(
                                'We email you before the appointment. No email is sent if that time has already passed.',
                            )}
                        </p>
                        {form.errors.reminder_minutes && (
                            <p role="alert" className="mt-1 text-sm font-semibold text-danger">
                                {form.errors.reminder_minutes}
                            </p>
                        )}
                    </div>

                    <Button type="submit" disabled={!form.data.starts_at || form.processing}>
                        {t('Book appointment')}
                    </Button>
                </form>
            )}
        </section>
    );
}

export default function Show({ vendor }: { vendor: PublicVendor }) {
    const t = useTranslate();
    const { auth } = usePage<{ auth: unknown }>().props;
    const { url } = usePage();
    const fromOwnPage = vendor.is_own && new URLSearchParams(url.split('?')[1]).get('from') === 'vendor';
    const place = [vendor.area, vendor.city, vendor.country].filter(Boolean).join(', ');

    const bookable = vendor.booking_enabled && vendor.timezone;

    return (
        <AppLayout>
            <Head title={vendor.name} />

            <Link
                href={fromOwnPage ? '/vendor' : '/vendors'}
                className="text-base font-semibold text-lapis underline underline-offset-4"
            >
                {fromOwnPage ? t('Back to vendor') : t('Back to search')}
            </Link>

            <header className="mt-6 flex flex-wrap items-center gap-5 border-b-2 border-ink pb-6">
                <Avatar src={vendor.logo_url} name={vendor.name} size="lg" shape="square" />

                <div className="min-w-0 flex-1">
                    <h1 className="font-display wrap-break-word text-4xl font-bold leading-tight sm:text-5xl">
                        {vendor.name}
                    </h1>
                    <ul className="mt-3 flex flex-wrap gap-2 text-sm font-semibold">
                        <li className="rounded-full bg-lapis/10 px-3 py-1 text-lapis">{t(vendor.category)}</li>
                        <li className="rounded-full border border-line bg-white px-3 py-1">
                            {t(vendor.type === 'company' ? 'Company' : 'Individual')}
                        </li>
                        {place && <li className="rounded-full border border-line bg-white px-3 py-1">{place}</li>}
                    </ul>
                </div>
            </header>

            <div className="mt-8 grid gap-10 lg:grid-cols-[1fr_22rem]">
                <div className="min-w-0 space-y-10 lg:order-1">
                    {vendor.description && (
                        <p className="max-w-[60ch] whitespace-pre-line text-lg">{vendor.description}</p>
                    )}

                    {vendor.services.length > 0 && (
                        <section>
                            <h2 className="border-b border-line pb-2 font-display text-2xl font-bold">
                                {t('Services offered')}
                            </h2>
                            <ul>
                                {vendor.services.map((service) => (
                                    <li key={service} className="border-b border-line py-3 text-lg">
                                        {service}
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}

                    {vendor.languages.length > 0 && (
                        <section>
                            <h2 className="border-b border-line pb-2 font-display text-2xl font-bold">
                                {t('Spoken languages')}
                            </h2>
                            <p className="mt-3 text-lg">{vendor.languages.join(', ')}</p>
                        </section>
                    )}

                    <section>
                        <h2 className="border-b border-line pb-2 font-display text-2xl font-bold">{t('Contact')}</h2>

                        {vendor.contact ? (
                            <div className="mt-4 flex flex-wrap gap-3">
                                <a
                                    href={`mailto:${vendor.contact.email}`}
                                    className={buttonClass('secondary')}
                                    dir="ltr"
                                >
                                    {vendor.contact.email}
                                </a>
                                <a
                                    href={`tel:${vendor.contact.phone_prefix}${vendor.contact.phone}`}
                                    className={buttonClass('secondary')}
                                    dir="ltr"
                                >
                                    {vendor.contact.phone_prefix} {vendor.contact.phone}
                                </a>
                            </div>
                        ) : vendor.has_contact && !auth ? (
                            <p className="mt-3 text-base">
                                <Link href="/login" className="font-semibold text-lapis underline underline-offset-4">
                                    {t('Log in')}
                                </Link>{' '}
                                {t('to see the contact details.')}
                            </p>
                        ) : (
                            <p className="mt-3 text-base text-muted">
                                {t('This vendor has not shared public contact details.')}
                            </p>
                        )}
                    </section>
                </div>

                {bookable && (
                    <div className="lg:order-2">
                        <Booking vendor={vendor} timezone={vendor.timezone!} />
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
