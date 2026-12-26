import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Footer from '../components/Footer';
import { Sheet, Wordmark } from '../components/ui';
import { useDocumentLocale, useTranslate } from '../lib/i18n';

type Props = {
    title: string;
    intro?: string;
    children: ReactNode;
    /** Content under the sheet, such as legal text. */
    note?: ReactNode;
    /** Forms with many fields take at least three quarters of the screen. */
    wide?: boolean;
};

/** One left-aligned column for sign-in style pages: the wordmark, a heading, then the form. */
export default function AuthLayout({ title, intro, children, note, wide = false }: Props) {
    const { name } = usePage<{ name: string }>().props;
    const t = useTranslate();
    useDocumentLocale();

    return (
        <div className="flex min-h-screen flex-col">
            <div className="flex-1 px-5 py-8 sm:py-12">
                <div className={`mx-auto w-full ${wide ? 'lg:w-3/4' : 'max-w-md'}`}>
                    <Link href="/" aria-label={t(':name home', { name })} className="inline-block">
                        <Wordmark name={name} />
                    </Link>

                    <h1 className="mt-10 font-display text-4xl font-bold leading-tight sm:text-5xl">{title}</h1>
                    {intro && <p className="mt-3 max-w-[48ch] text-base text-muted">{intro}</p>}

                    <Sheet className="mt-8">{children}</Sheet>

                    {note && <div className="mt-6 text-sm text-muted">{note}</div>}
                </div>
            </div>

            <Footer />
        </div>
    );
}
