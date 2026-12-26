import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import AccountMenu, { type Account } from '../components/AccountMenu';
import Footer from '../components/Footer';
import NotificationBell from '../components/NotificationBell';
import { buttonClass, Wordmark } from '../components/ui';
import { useDocumentLocale, useTranslate } from '../lib/i18n';

type Props = {
    /** `form` pages take at least three quarters of the screen, the rest stay compact. */
    width?: 'wide' | 'form';
    children: ReactNode;
};

export default function AppLayout({ width = 'wide', children }: Props) {
    const { name, auth } = usePage<{ name: string; auth: Account | null }>().props;
    const t = useTranslate();
    useDocumentLocale();

    const frame = width === 'form' ? 'w-full lg:w-3/4' : 'w-full max-w-5xl';

    return (
        <div className="flex min-h-screen flex-col">
            <header className="sticky top-0 z-30 border-b border-line bg-white/95 backdrop-blur">
                <div className={`mx-auto flex items-center justify-between gap-4 px-5 py-2.5 ${frame}`}>
                    <Link href="/" aria-label={t(':name home', { name })}>
                        <Wordmark name={name} />
                    </Link>

                    <nav aria-label={t('Main')} className="flex items-center gap-3">
                        <Link
                            href="/vendors"
                            className="hidden px-2 text-base font-semibold hover:text-lapis sm:inline"
                        >
                            {t('Find a vendor')}
                        </Link>

                        {auth ? (
                            <>
                                <NotificationBell />
                                <AccountMenu account={auth} />
                            </>
                        ) : (
                            <>
                                <Link href="/login" className={buttonClass('secondary', 'sm')}>
                                    {t('Log in')}
                                </Link>
                                <Link href="/register" className={buttonClass('primary', 'sm')}>
                                    {t('Create account')}
                                </Link>
                            </>
                        )}
                    </nav>
                </div>
            </header>

            <main className={`mx-auto flex-1 px-5 py-10 sm:py-14 ${frame}`}>{children}</main>

            <Footer />
        </div>
    );
}
