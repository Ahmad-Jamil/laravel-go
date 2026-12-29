import { Head, Link, router, usePage } from '@inertiajs/react';

import { Avatar, Button, buttonClass, Notice } from '../../components/ui';
import { momentPart } from '../../lib/appointments';
import type { AppointmentItem } from '../../lib/appointments';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';
import type { Vendor } from '../../types/vendor';

type ShowProps = {
    vendor: Vendor | null;
    logo_url: string | null;
    upcoming: AppointmentItem[];
    upcoming_total: number;
};

const statusStyles: Record<Vendor['status'], { dot: string; label: string }> = {
    pending: { dot: 'bg-saffron', label: 'Pending' },
    active: { dot: 'bg-success', label: 'Active' },
    disabled: { dot: 'bg-muted', label: 'Disabled' },
};

function Row({ label, value }: { label: string; value: string | null | undefined }) {
    return (
        <div className="border-b border-line py-3">
            <dt className="text-sm text-muted">{label}</dt>
            <dd className="text-lg font-semibold">{value || '—'}</dd>
        </div>
    );
}

function MenuLink({ href, label }: { href: string; label: string }) {
    return (
        <li>
            <Link
                href={href}
                className="flex items-center justify-between gap-3 border-b border-line py-4 font-display text-xl font-bold hover:text-lapis"
            >
                {label}
                <svg viewBox="0 0 24 24" aria-hidden="true" className="size-5 shrink-0 rtl:-scale-x-100">
                    <path
                        d="m9 5 7 7-7 7"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2.2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </svg>
            </Link>
        </li>
    );
}

/** A booking a customer made, as a compact ticket. */
function Booking({ item }: { item: AppointmentItem }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const part = (options: Intl.DateTimeFormatOptions) => momentPart(item.starts_at, item.timezone, options, locale);

    return (
        <li className="flex items-stretch overflow-hidden rounded-2xl border border-line bg-white">
            <span className="flex w-20 shrink-0 flex-col items-center justify-center bg-lapis px-2 py-3 text-white">
                <span className="text-sm font-semibold">{part({ month: 'short' })}</span>
                <span className="font-display text-3xl font-bold leading-none">{part({ day: 'numeric' })}</span>
            </span>
            <span className="min-w-0 flex-1 border-s-2 border-dashed border-line px-4 py-3">
                <span className="block truncate font-display text-xl font-bold">
                    {item.name || t('Former customer')}
                </span>
                <span className="block text-base">
                    {part({ weekday: 'long' })}, {part({ hour: '2-digit', minute: '2-digit' })}
                </span>
                {item.note && <span className="block truncate text-sm text-muted">{item.note}</span>}
            </span>
        </li>
    );
}

export default function Show({ vendor, logo_url, upcoming, upcoming_total }: ShowProps) {
    const t = useTranslate();
    const [before, after] = t(
        "Verify your business email :email to activate this vendor. Until then it won't appear in search.",
    ).split(':email');
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AppLayout>
            <Head title={t('Vendor')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Vendor')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            {vendor === null ? (
                <div className="mt-8 rounded-2xl border border-dashed border-edge p-8 sm:p-10">
                    <h2 className="font-display text-3xl font-bold">{t('No vendor yet')}</h2>
                    <p className="mt-2 max-w-[48ch] text-base text-muted">
                        {t('Register your business or service to appear in search.')}
                    </p>
                    <Link href="/vendor/create" className={`${buttonClass('primary')} mt-6`}>
                        {t('Create vendor')}
                    </Link>
                </div>
            ) : (
                <>
                    {!vendor.email_verified_at && (
                        <Notice tone="warning" className="mt-6">
                            <p>
                                {before}
                                <strong>{vendor.email}</strong>
                                {after}
                            </p>
                            <Button
                                size="sm"
                                variant="secondary"
                                className="mt-3"
                                onClick={() => router.post('/vendor/verification-notification')}
                            >
                                {t('Resend verification email')}
                            </Button>
                        </Notice>
                    )}

                    {vendor.status === 'disabled' && (
                        <Notice tone="error" className="mt-6">
                            {t('This vendor was disabled by the platform and is hidden from search.')}
                        </Notice>
                    )}

                    <header className="mt-8 flex flex-wrap items-center gap-5 border-b-2 border-ink pb-6">
                        <Avatar src={logo_url} name={vendor.name} size="lg" shape="square" />

                        <div className="min-w-0 flex-1">
                            <h2 className="font-display wrap-break-word text-3xl font-bold leading-tight sm:text-4xl">
                                {vendor.name}
                            </h2>
                            <p className="mt-2 flex flex-wrap items-center gap-2 text-sm font-semibold">
                                <span className="inline-flex items-center gap-1.5 rounded-full border border-line bg-white px-3 py-1">
                                    <span
                                        aria-hidden="true"
                                        className={`size-2.5 rounded-full ${statusStyles[vendor.status].dot}`}
                                    />
                                    {t(statusStyles[vendor.status].label)}
                                </span>
                                <span className="rounded-full border border-line bg-white px-3 py-1">
                                    {t(vendor.type === 'company' ? 'Company' : 'Individual')}
                                </span>
                            </p>
                        </div>

                        <div className="flex flex-wrap gap-3">
                            {vendor.status === 'active' && (
                                <Link
                                    href={`/vendors/${vendor.id}?from=vendor`}
                                    className={buttonClass('secondary', 'sm')}
                                >
                                    {t('View public page')}
                                </Link>
                            )}
                            <Link href="/vendor/edit" className={buttonClass('primary', 'sm')}>
                                {t('Edit vendor')}
                            </Link>
                        </div>
                    </header>

                    {vendor.status === 'active' && (
                        <div className="mt-8 grid items-start gap-10 lg:grid-cols-[1fr_18rem]">
                            <section aria-labelledby="upcoming-bookings">
                                <div className="flex items-baseline justify-between gap-4 border-b border-line pb-2">
                                    <h2 id="upcoming-bookings" className="font-display text-2xl font-bold">
                                        {t('Upcoming')}
                                    </h2>
                                    <Link
                                        href="/appointments"
                                        className="text-base font-semibold text-lapis underline underline-offset-4"
                                    >
                                        {t('See all')}
                                        {upcoming_total > upcoming.length && ` (${upcoming_total})`}
                                    </Link>
                                </div>

                                {upcoming.length === 0 ? (
                                    <p className="mt-4 rounded-2xl border border-dashed border-edge px-5 py-6 text-base text-muted">
                                        {t('No upcoming appointments.')}
                                    </p>
                                ) : (
                                    <ul className="mt-4 space-y-3">
                                        {upcoming.map((item) => (
                                            <Booking key={item.id} item={item} />
                                        ))}
                                    </ul>
                                )}
                            </section>

                            <nav aria-label={t('Vendor')}>
                                <ul className="border-t border-line">
                                    <MenuLink href="/vendor/dashboard" label={t('Dashboard')} />
                                    <MenuLink href="/vendor/services" label={t('Services')} />
                                    <MenuLink href="/vendor/availability" label={t('Availability')} />
                                    <MenuLink href="/appointments" label={t('Appointments')} />
                                    <MenuLink href="/vendor/customers" label={t('Customers')} />
                                    <MenuLink href="/vendor/reviews" label={t('Reviews')} />
                                    <MenuLink href="/vendor/settings" label={t('Settings')} />
                                </ul>
                            </nav>
                        </div>
                    )}

                    {vendor.description && (
                        <p className="mt-10 max-w-[60ch] whitespace-pre-line text-lg">{vendor.description}</p>
                    )}

                    <dl className="mt-8 grid gap-x-10 md:grid-cols-2">
                        <Row label={t('Category')} value={vendor.category ? t(vendor.category.name) : null} />
                        <Row label={t('Working country')} value={vendor.country?.country_name} />
                        <Row label={t('Business email')} value={vendor.email} />
                        <Row
                            label={t('Business phone')}
                            value={`${vendor.country?.phone_extension ?? ''} ${vendor.phone}`.trim()}
                        />
                        <Row
                            label={t('Spoken languages')}
                            value={vendor.languages?.map((language) => language.name).join(', ')}
                        />
                        <Row
                            label={t('Services offered')}
                            value={vendor.services?.map((service) => service.name).join(', ')}
                        />
                        <Row
                            label={t('Address')}
                            value={[vendor.street, vendor.area, vendor.city, vendor.postal_code]
                                .filter(Boolean)
                                .join(', ')}
                        />
                    </dl>
                </>
            )}
        </AppLayout>
    );
}
