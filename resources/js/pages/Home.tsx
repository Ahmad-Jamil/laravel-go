import { Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import HeroArt from '../components/HeroArt';
import SearchForm from '../components/SearchForm';
import { TabList, TabPanel } from '../components/Tabs';
import { Avatar, buttonClass } from '../components/ui';
import AppLayout from '../layouts/AppLayout';
import { momentPart } from '../lib/appointments';
import type { AppointmentItem } from '../lib/appointments';
import { useTranslate } from '../lib/i18n';
import type { VendorCard as Card } from '../types/vendor';

type User = {
    id: number;
    name: string;
    email: string;
};

type Overview = {
    users: number;
    vendors: number;
    categories: {
        id: number;
        name: string;
        vendors: number;
        reviews: number;
        rating: number;
        areas: { name: string; vendors: number }[];
    }[];
};

type HomeProps = {
    user: User | null;
    categories: { id: number; name: string; vendors: Card[] }[];
    my_area: string | null;
    next: AppointmentItem | null;
    has_vendor: boolean;
    category_names: string[];
    overview: Overview;
};

/** One entry in the directory: the name leads, like a headword. */
function Entry({ vendor }: { vendor: Card }) {
    const place = [vendor.area, vendor.city].filter(Boolean).join(', ');

    return (
        <Link
            href={`/vendors/${vendor.id}`}
            className="group flex items-center gap-4 border-b border-line py-4 transition-colors hover:bg-white/70"
        >
            <Avatar src={vendor.logo_url} name={vendor.name} size="md" shape="square" />
            <span className="min-w-0 flex-1">
                <span className="block truncate font-display text-xl font-semibold group-hover:text-lapis">
                    {vendor.name}
                </span>
                {place && <span className="block truncate text-sm text-muted">{place}</span>}
            </span>
        </Link>
    );
}

/** The signed-in user's soonest booking as a ticket, or a nudge to find someone. */
function NextAppointment({ next }: { next: AppointmentItem | null }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;

    if (!next) {
        return (
            <p className="rounded-2xl border border-dashed border-edge px-5 py-4 text-base text-muted">
                {t('No upcoming appointments.')}
            </p>
        );
    }

    const part = (options: Intl.DateTimeFormatOptions) => momentPart(next.starts_at, next.timezone, options, locale);

    return (
        <Link
            href="/appointments"
            className="group flex max-w-xl items-stretch overflow-hidden rounded-2xl border border-line bg-white transition-colors hover:border-lapis"
        >
            <span className="flex w-24 shrink-0 flex-col items-center justify-center bg-lapis px-3 py-4 text-white">
                <span className="text-sm font-semibold">{part({ month: 'short' })}</span>
                <span className="font-display text-4xl font-bold leading-none">{part({ day: 'numeric' })}</span>
            </span>
            <span className="min-w-0 flex-1 border-s-2 border-dashed border-line px-5 py-4">
                <span className="block text-sm font-semibold text-muted">{t('Upcoming')}</span>
                <span className="block truncate font-display text-2xl font-bold group-hover:text-lapis">
                    {next.name}
                </span>
                <span className="block text-base">
                    {part({ weekday: 'long' })}, {part({ hour: '2-digit', minute: '2-digit' })}
                </span>
            </span>
        </Link>
    );
}

/** A tick drawn in the brand colours, for lists of what the site does. */
function Tick({ onDark = false }: { onDark?: boolean }) {
    return (
        <svg viewBox="0 0 20 20" aria-hidden="true" className="mt-1 size-5 shrink-0">
            <circle cx="10" cy="10" r="10" fill={onDark ? '#f2a900' : '#dbe4f6'} />
            <path
                d="m6 10.5 2.6 2.6L14.2 7.4"
                fill="none"
                stroke={onDark ? '#0f1b2d' : '#1e3a8a'}
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function Benefits({ items, onDark = false }: { items: string[]; onDark?: boolean }) {
    return (
        <ul className="mt-6 space-y-4">
            {items.map((item) => (
                <li key={item} className="flex gap-3 text-base leading-relaxed">
                    <Tick onDark={onDark} />
                    <span>{item}</span>
                </li>
            ))}
        </ul>
    );
}

/** The three steps of a booking, in the order a customer meets them. */
function HowBookingWorks() {
    const t = useTranslate();
    const steps = [
        {
            title: t('Search'),
            text: t('Look by service, name or area. You only see businesses in your own country.'),
        },
        {
            title: t('Pick a free time'),
            text: t('Every business keeps its own calendar here, so the times you see are really free.'),
        },
        {
            title: t('Get a confirmation and a reminder'),
            text: t(
                'We email you the details with a calendar file and remind you before you go. Plans change? Cancel or move it from your appointments.',
            ),
        },
    ];

    return (
        <section className="mt-20" aria-labelledby="how-booking-works">
            <h2 id="how-booking-works" className="font-display text-3xl font-bold sm:text-4xl">
                {t('How booking works')}
            </h2>
            <ol className="mt-8 grid gap-8 md:grid-cols-3 md:gap-10">
                {steps.map((step, index) => (
                    <li key={step.title} className="border-t-2 border-ink pt-4">
                        <span className="font-display text-5xl font-bold leading-none text-lapis" aria-hidden="true">
                            {index + 1}
                        </span>
                        <h3 className="mt-3 text-xl font-semibold">{step.title}</h3>
                        <p className="mt-2 text-base leading-relaxed text-muted">{step.text}</p>
                    </li>
                ))}
            </ol>
        </section>
    );
}

/** What a business gets, with the way in: register first for a guest, the vendor form for a user. */
function ForBusinesses({ signedIn }: { signedIn: boolean }) {
    const t = useTranslate();

    return (
        <section
            className="rounded-3xl bg-lapis-dark px-6 py-8 text-white sm:px-10 sm:py-10"
            aria-labelledby="for-businesses"
        >
            <h2 id="for-businesses" className="font-display text-3xl font-bold">
                {t('For businesses')}
            </h2>
            <p className="mt-3 max-w-[48ch] text-lg text-white/85">{t('Run all your bookings from one calendar.')}</p>
            <Benefits
                onDark
                items={[
                    t('Set your working hours, days off and services with their prices.'),
                    t('Take bookings online and add the ones that come by phone.'),
                    t('Reminders go out on their own, so fewer customers forget.'),
                    t('See your busy hours, no-shows and each customer’s history.'),
                ]}
            />
            <Link
                href={signedIn ? '/vendor/create' : '/register'}
                className="mt-8 inline-flex min-h-12 items-center justify-center rounded-lg bg-saffron px-6 text-base font-semibold text-ink hover:bg-white"
            >
                {t('List your business')}
            </Link>
        </section>
    );
}

function ForCustomers() {
    const t = useTranslate();

    return (
        <section className="py-2 sm:py-10" aria-labelledby="for-customers">
            <h2 id="for-customers" className="font-display text-3xl font-bold">
                {t('For customers')}
            </h2>
            <p className="mt-3 max-w-[48ch] text-lg text-muted">
                {t('Book the people you need without phoning around.')}
            </p>
            <Benefits
                items={[
                    t('Book at any hour, from your phone or computer.'),
                    t('Read reviews from people who had an appointment there.'),
                    t('When a day is full, join the waiting list and hear when a time frees up.'),
                    t('Keep all your appointments and their history in one place.'),
                ]}
            />
        </section>
    );
}

function CategoryChips({ categories }: { categories: HomeProps['categories'] }) {
    const t = useTranslate();

    if (categories.length === 0) {
        return null;
    }

    return (
        <ul className="mt-5 flex max-w-3xl flex-wrap gap-2" aria-label={t('Category')}>
            {categories.map((category) => (
                <li key={category.id}>
                    <Link
                        href={`/vendors?category=${category.id}`}
                        className="inline-flex min-h-10 items-center rounded-full border border-edge bg-white px-4 text-sm font-semibold hover:border-lapis hover:text-lapis"
                    >
                        {t(category.name)}
                    </Link>
                </li>
            ))}
        </ul>
    );
}

/** Headline numbers for the platform, then one tab per category with that category's statistics. */
function PlatformOverview({ overview }: { overview: Overview }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const [active, setActive] = useState(String(overview.categories[0]?.id ?? ''));
    const number = new Intl.NumberFormat(locale);
    const percent = new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 0 });
    const decimal = new Intl.NumberFormat(locale, { minimumFractionDigits: 1, maximumFractionDigits: 1 });

    const headline = [
        { label: t('Active users'), value: overview.users },
        { label: t('Vendors'), value: overview.vendors },
        { label: t('Categories'), value: overview.categories.length },
    ];

    return (
        <section className="mt-16" aria-labelledby="platform-overview">
            <h2 id="platform-overview" className="font-display text-3xl font-bold sm:text-4xl">
                {t('Our community in numbers')}
            </h2>

            <dl className="mt-8 grid gap-4 sm:grid-cols-3">
                {headline.map((item, index) => (
                    <div
                        key={item.label}
                        className={`rounded-2xl border p-6 ${
                            index === 0 ? 'border-lapis-dark bg-lapis-dark text-white' : 'border-line bg-white'
                        }`}
                    >
                        <dt className={`text-sm font-semibold ${index === 0 ? 'text-white/80' : 'text-muted'}`}>
                            {item.label}
                        </dt>
                        <dd className="mt-1 font-display text-5xl font-bold leading-none tabular-nums">
                            {number.format(item.value)}
                        </dd>
                    </div>
                ))}
            </dl>

            {overview.categories.length > 0 && (
                <div className="mt-8 overflow-hidden rounded-2xl border border-line bg-white">
                    <div className="px-4 pt-2 sm:px-6">
                        <TabList
                            label={t('Vendors by category')}
                            active={active}
                            onChange={setActive}
                            tabs={overview.categories.map((c) => ({ id: String(c.id), label: t(c.name) }))}
                        />
                    </div>

                    {overview.categories.map((category) => {
                        const share = overview.vendors > 0 ? category.vendors / overview.vendors : 0;
                        const most = Math.max(1, ...category.areas.map((a) => a.vendors));
                        const figures = [
                            { label: t('Vendors'), value: number.format(category.vendors) },
                            {
                                label: t('Share of all vendors'),
                                value: percent.format(share),
                            },
                            {
                                label: t('Average rating'),
                                value: category.reviews > 0 ? `${decimal.format(category.rating)} / 5` : '—',
                            },
                            { label: t('Reviews'), value: number.format(category.reviews) },
                        ];

                        return (
                            <TabPanel key={category.id} id={String(category.id)} active={active}>
                                <div className="grid gap-8 p-6 sm:p-8 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                                    <dl className="grid grid-cols-2 gap-x-6 gap-y-6">
                                        {figures.map((figure) => (
                                            <div key={figure.label} className="border-t-2 border-ink pt-3">
                                                <dt className="text-sm font-semibold text-muted">{figure.label}</dt>
                                                <dd className="mt-1 font-display text-4xl font-bold leading-none tabular-nums">
                                                    {figure.value}
                                                </dd>
                                            </div>
                                        ))}
                                    </dl>

                                    <div>
                                        <h3 className="text-sm font-semibold text-muted">{t('Busiest cities')}</h3>
                                        {category.areas.length === 0 ? (
                                            <p className="mt-3 text-base text-muted">{t('No vendors yet.')}</p>
                                        ) : (
                                            <ul className="mt-3 space-y-3">
                                                {category.areas.map((area) => (
                                                    <li key={area.name}>
                                                        <span className="flex items-baseline justify-between gap-3 text-base">
                                                            <span className="truncate font-semibold">{area.name}</span>
                                                            <span className="font-semibold tabular-nums">
                                                                {number.format(area.vendors)}
                                                            </span>
                                                        </span>
                                                        <span
                                                            aria-hidden="true"
                                                            className="mt-1.5 block h-2 overflow-hidden rounded-full bg-edge/50"
                                                        >
                                                            <span
                                                                className="block h-full rounded-full bg-lapis"
                                                                style={{ width: `${(area.vendors / most) * 100}%` }}
                                                            />
                                                        </span>
                                                    </li>
                                                ))}
                                            </ul>
                                        )}

                                        <Link
                                            href={`/vendors?category=${category.id}`}
                                            className="mt-6 inline-block text-base font-semibold text-lapis underline underline-offset-4"
                                        >
                                            {t('Browse :category', { category: t(category.name) })}
                                        </Link>
                                    </div>
                                </div>
                            </TabPanel>
                        );
                    })}
                </div>
            )}
        </section>
    );
}

export default function Home({ user, categories, category_names, overview, my_area, next, has_vendor }: HomeProps) {
    const t = useTranslate();
    const { name, locale } = usePage<{ name: string; locale: string }>().props;
    const supported = new Intl.ListFormat(locale, { type: 'conjunction' }).format(
        category_names.map((c) => t(c).toLocaleLowerCase(locale)),
    );

    return (
        <AppLayout>
            <Head title={t('Home')} />

            {user ? (
                <section className="py-4 md:py-10">
                    <h1 className="font-display wrap-break-word max-w-[20ch] text-4xl font-bold leading-[1.05] min-[26rem]:text-5xl sm:text-6xl">
                        {t('What do you need today?')}
                    </h1>
                    <div className="mt-8 max-w-3xl">
                        <SearchForm bar myArea={my_area} />
                    </div>
                    <CategoryChips categories={categories} />
                    <div className="mt-8">
                        <NextAppointment next={next} />
                    </div>
                </section>
            ) : (
                <section className="grid items-center gap-10 py-4 md:grid-cols-[minmax(0,1fr)_17rem] md:py-12 lg:grid-cols-[minmax(0,1fr)_21rem]">
                    <div className="min-w-0">
                        <h1 className="font-display wrap-break-word max-w-[18ch] text-4xl font-bold leading-[1.05] min-[26rem]:text-5xl sm:text-6xl">
                            {t('Find a local professional. Book your appointment.')}
                        </h1>
                        <p className="mt-6 max-w-[56ch] text-lg leading-relaxed text-muted">
                            {category_names.length > 0 &&
                                t(':app lists local businesses in :categories, with the times they are really free.', {
                                    app: name,
                                    categories: supported,
                                })}{' '}
                            {t('Choose a time, book it in a minute, and get a reminder before you go.')}
                        </p>
                        <div className="mt-8 max-w-3xl">
                            <SearchForm bar myArea={my_area} />
                        </div>
                        <CategoryChips categories={categories} />
                        <div className="mt-6 flex flex-wrap gap-3">
                            <Link href="/register" className={buttonClass('primary', 'sm')}>
                                {t('Create account')}
                            </Link>
                            <Link href="/login" className={buttonClass('secondary', 'sm')}>
                                {t('Log in')}
                            </Link>
                        </div>
                    </div>
                    <HeroArt className="mx-auto hidden w-full max-w-xs md:block md:max-w-none" />
                </section>
            )}

            <PlatformOverview overview={overview} />

            {!user && <HowBookingWorks />}

            {(!user || !has_vendor) && (
                <div className={`mt-20 grid items-start gap-10 ${user ? '' : 'md:grid-cols-2'}`}>
                    {!user && <ForCustomers />}
                    <ForBusinesses signedIn={user !== null} />
                </div>
            )}

            {categories.map((category) => (
                <section key={category.id} className="mt-14" aria-labelledby={`category-${category.id}`}>
                    <div className="flex items-baseline justify-between gap-4 border-b-2 border-ink pb-2">
                        <h2 id={`category-${category.id}`} className="font-display text-3xl font-bold">
                            {t(category.name)}
                        </h2>
                        <Link
                            href={`/vendors?category=${category.id}`}
                            className="text-base font-semibold text-lapis underline underline-offset-4"
                        >
                            {t('See all')}
                        </Link>
                    </div>

                    <ul className="grid gap-x-10 md:grid-cols-2">
                        {category.vendors.map((vendor) => (
                            <li key={vendor.id}>
                                <Entry vendor={vendor} />
                            </li>
                        ))}
                    </ul>
                </section>
            ))}
        </AppLayout>
    );
}
