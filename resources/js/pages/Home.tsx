import { Head, Link } from '@inertiajs/react';

import HeroArt from '../components/HeroArt';
import SearchForm from '../components/SearchForm';
import { buttonClass, Sheet } from '../components/ui';
import VendorCard from '../components/VendorCard';
import AppLayout from '../layouts/AppLayout';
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
};

export default function Home({ user, categories, my_area }: HomeProps) {
    const t = useTranslate();

    return (
        <AppLayout>
            <Head title={t('Home')} />

            <section className="grid items-center gap-10 py-4 md:grid-cols-2 md:gap-14 md:py-12">
                <div className="min-w-0">
                    {user ? (
                        <>
                            <h1 className="font-display wrap-break-word text-4xl font-bold leading-[1.05] min-[26rem]:text-5xl sm:text-6xl">
                                {t('Welcome, :name.', { name: user.name })}
                            </h1>
                            <p className="mt-5 max-w-[44ch] text-lg text-muted">
                                {t('Keep your details up to date, or manage the service you offer.')}
                            </p>
                            <div className="mt-8 flex flex-wrap gap-3">
                                <Link href="/profile" className={buttonClass('primary')}>
                                    {t('Profile')}
                                </Link>
                                <Link href="/vendor" className={buttonClass('secondary')}>
                                    {t('Vendor')}
                                </Link>
                            </div>
                        </>
                    ) : (
                        <>
                            <h1 className="font-display wrap-break-word text-4xl font-bold leading-[1.05] min-[26rem]:text-5xl sm:text-6xl">
                                {t('Find a local professional. Book your appointment.')}
                            </h1>
                            <p className="mt-5 max-w-[44ch] text-lg text-muted">
                                {t(
                                    'Plumbers, barbers, electricians and more, listed in one directory. Create an account to list your own service.',
                                )}
                            </p>
                            <div className="mt-8 flex flex-wrap gap-3">
                                <Link href="/register" className={buttonClass('primary')}>
                                    {t('Create account')}
                                </Link>
                                <Link href="/login" className={buttonClass('secondary')}>
                                    {t('Log in')}
                                </Link>
                            </div>
                        </>
                    )}
                </div>

                <HeroArt className="mx-auto w-full max-w-md md:max-w-none" />
            </section>

            <Sheet className="mt-6">
                <SearchForm compact myArea={my_area} />
            </Sheet>

            {categories.map((category) => (
                <section key={category.id} className="mt-12" aria-labelledby={`category-${category.id}`}>
                    <div className="flex items-baseline justify-between gap-4">
                        <h2 id={`category-${category.id}`} className="font-display text-2xl font-bold">
                            {t(category.name)}
                        </h2>
                        <Link
                            href={`/vendors?category=${category.id}`}
                            className="text-base font-semibold text-lapis underline underline-offset-4"
                        >
                            {t('See all')}
                        </Link>
                    </div>

                    <ul className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {category.vendors.map((vendor) => (
                            <li key={vendor.id}>
                                <VendorCard vendor={vendor} />
                            </li>
                        ))}
                    </ul>
                </section>
            ))}
        </AppLayout>
    );
}
