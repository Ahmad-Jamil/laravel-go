import { Head, Link } from '@inertiajs/react';

import HeroArt from '../components/HeroArt';
import { buttonClass } from '../components/ui';
import AppLayout from '../layouts/AppLayout';
import { useTranslate } from '../lib/i18n';

type User = {
    id: number;
    name: string;
    email: string;
};

type HomeProps = {
    user: User | null;
};

export default function Home({ user }: HomeProps) {
    const t = useTranslate();

    return (
        <AppLayout>
            <Head title={t('Home')} />

            <section className="grid items-center gap-10 py-4 md:grid-cols-2 md:gap-14 md:py-12">
                <div>
                    {user ? (
                        <>
                            <h1 className="font-display text-5xl font-bold leading-[1.05] sm:text-6xl">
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
                            <h1 className="font-display text-5xl font-bold leading-[1.05] sm:text-6xl">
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
        </AppLayout>
    );
}
