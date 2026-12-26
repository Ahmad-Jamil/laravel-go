import { Head, Link, usePage } from '@inertiajs/react';

import SearchForm from '../components/SearchForm';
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

type HomeProps = {
    user: User | null;
    categories: { id: number; name: string; vendors: Card[] }[];
    my_area: string | null;
    next: AppointmentItem | null;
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

export default function Home({ user, categories, my_area, next }: HomeProps) {
    const t = useTranslate();

    return (
        <AppLayout>
            <Head title={t('Home')} />

            <section className="py-4 md:py-10">
                <h1 className="font-display wrap-break-word max-w-[20ch] text-4xl font-bold leading-[1.05] min-[26rem]:text-5xl sm:text-6xl">
                    {user ? t('What do you need today?') : t('Find a local professional. Book your appointment.')}
                </h1>

                <div className="mt-8 max-w-3xl">
                    <SearchForm bar myArea={my_area} />
                </div>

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

                {user ? (
                    <div className="mt-8">
                        <NextAppointment next={next} />
                    </div>
                ) : (
                    <>
                        <p className="mt-6 max-w-[60ch] text-base text-muted">
                            {t(
                                'Plumbers, barbers, electricians and more, listed in one directory. Create an account to list your own service.',
                            )}
                        </p>

                        <div className="mt-4 flex flex-wrap gap-3">
                            <Link href="/register" className={buttonClass('primary', 'sm')}>
                                {t('Create account')}
                            </Link>
                            <Link href="/login" className={buttonClass('secondary', 'sm')}>
                                {t('Log in')}
                            </Link>
                        </div>
                    </>
                )}
            </section>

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
