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

/** Sign-in style pages: a brand panel beside the form on wide screens. Wide forms stay a single column. */
export default function AuthLayout({ title, intro, children, note, wide = false }: Props) {
    const { name } = usePage<{ name: string }>().props;
    const t = useTranslate();
    useDocumentLocale();

    const header = (
        <>
            <Link href="/" aria-label={t(':name home', { name })} className="inline-block">
                <Wordmark name={name} />
            </Link>

            <h1 className="mt-10 font-display text-4xl font-bold leading-tight sm:text-5xl">{title}</h1>
            {intro && <p className="mt-3 max-w-[48ch] text-base text-muted">{intro}</p>}
        </>
    );

    if (wide) {
        return (
            <div className="flex min-h-screen flex-col">
                <div className="flex-1 px-5 py-8 sm:py-12">
                    <div className="mx-auto w-full lg:w-3/4">
                        {header}
                        <Sheet className="mt-8">{children}</Sheet>
                        {note && <div className="mt-6 text-sm text-muted">{note}</div>}
                    </div>
                </div>

                <Footer />
            </div>
        );
    }

    return (
        <div className="flex min-h-screen flex-col">
            <div className="grid flex-1 lg:grid-cols-2">
                <aside className="relative hidden overflow-hidden bg-lapis p-14 text-white lg:flex lg:flex-col lg:justify-end">
                    <span
                        aria-hidden="true"
                        className="pointer-events-none absolute -top-16 start-8 select-none font-display text-[22rem] font-bold leading-none text-white/10"
                    >
                        A
                    </span>
                    <p className="font-display relative max-w-[16ch] text-5xl font-bold leading-[1.05]">
                        {t('Find a local professional. Book your appointment.')}
                    </p>
                    <span aria-hidden="true" className="relative mt-8 block h-1.5 w-20 bg-saffron" />
                </aside>

                <div className="flex flex-col px-5 py-8 sm:px-10 sm:py-12">
                    <div className="mx-auto w-full max-w-md lg:my-auto">
                        {header}
                        <div className="mt-8">{children}</div>
                        {note && <div className="mt-6 text-sm text-muted">{note}</div>}
                    </div>
                </div>
            </div>

            <Footer />
        </div>
    );
}
