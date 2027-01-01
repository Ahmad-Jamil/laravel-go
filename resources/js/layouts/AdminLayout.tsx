import { Head, Link, router, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import { Button, inputClass, Wordmark } from '../components/ui';
import { useAdminTime, useCan } from '../lib/adminTime';
import { useDocumentLocale, useTranslate } from '../lib/i18n';

type Item = { label: string; href: string; permission: string };

/** The side navigation: a group shows only the links the admin may open. */
const groups: { label: string; items: Item[] }[] = [
    { label: 'Analytics', items: [{ label: 'Overview', href: '/admin/overview', permission: 'analytics.view' }] },
    { label: 'Users', items: [{ label: 'Users', href: '/admin/users', permission: 'users.view' }] },
    { label: 'Vendors', items: [{ label: 'Vendors', href: '/admin/vendors', permission: 'vendors.view' }] },
    {
        label: 'Reviews',
        items: [{ label: 'Reported reviews', href: '/admin/review-reports', permission: 'reviews.view' }],
    },
    {
        label: 'Content',
        items: [
            { label: 'Categories', href: '/admin/categories', permission: 'categories.view' },
            { label: 'Countries', href: '/admin/countries', permission: 'countries.manage' },
        ],
    },
    {
        label: 'Administration',
        items: [
            { label: 'Roles', href: '/admin/roles', permission: 'roles.view' },
            { label: 'Admins', href: '/admin/admins', permission: 'admins.view' },
        ],
    },
];

export default function AdminLayout({ children }: { children: ReactNode }) {
    const { url, props } = usePage<{ name: string }>();
    const { name } = props;
    const t = useTranslate();
    const can = useCan();
    const { zone } = useAdminTime();
    useDocumentLocale();

    const path = url.split('?')[0];
    const searching = path === '/admin/search' ? (new URLSearchParams(url.split('?')[1] ?? '').get('q') ?? '') : '';
    const canSearch = can('users.view') || can('vendors.view') || can('appointments.view');
    const search = (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const q = new FormData(e.currentTarget).get('q');
        router.get('/admin/search', { q: typeof q === 'string' ? q.trim() : '' });
    };
    const visible = groups
        .map((group) => ({ ...group, items: group.items.filter((item) => can(item.permission)) }))
        .filter((group) => group.items.length > 0);

    return (
        <div className="flex min-h-screen flex-col">
            <Head>
                <meta name="robots" content="noindex" />
            </Head>

            <header className="sticky top-0 z-30 border-b border-line bg-white/95 backdrop-blur">
                <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-4 px-5 py-2.5">
                    <Link href="/admin" className="flex items-center gap-3" aria-label={t('Admin')}>
                        <Wordmark name={name} />
                        <span className="text-base font-semibold text-muted">{t('Admin')}</span>
                    </Link>

                    {canSearch && (
                        <form role="search" onSubmit={search} className="min-w-0 flex-1 sm:max-w-sm">
                            <label htmlFor="admin-search" className="sr-only">
                                {t('Search users, vendors or an appointment number')}
                            </label>
                            <input
                                key={searching}
                                id="admin-search"
                                name="q"
                                type="search"
                                defaultValue={searching}
                                maxLength={100}
                                placeholder={t('Search users, vendors or an appointment number')}
                                className={`${inputClass} !min-h-9 !py-1.5 text-sm`}
                            />
                        </form>
                    )}

                    <div className="flex items-center gap-3">
                        <Link
                            href="/admin/account"
                            className="hidden text-base font-semibold hover:text-lapis sm:inline"
                        >
                            {t('My account')}
                        </Link>
                        <Button size="sm" variant="secondary" onClick={() => router.post('/admin/logout')}>
                            {t('Log out')}
                        </Button>
                    </div>
                </div>
            </header>

            <div className="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-8 px-5 py-8 md:flex-row">
                <nav aria-label={t('Admin')} className="shrink-0 md:w-52">
                    {visible.map((group) => (
                        <div key={group.label} className="mb-5">
                            <p className="mb-1 text-sm font-semibold uppercase tracking-wide text-muted">
                                {t(group.label)}
                            </p>
                            <ul>
                                {group.items.map((item) => (
                                    <li key={item.href}>
                                        <Link
                                            href={item.href}
                                            aria-current={path.startsWith(item.href) ? 'page' : undefined}
                                            className={`block rounded-lg px-3 py-1.5 text-base font-semibold hover:text-lapis ${
                                                path.startsWith(item.href) ? 'bg-paper text-lapis' : ''
                                            }`}
                                        >
                                            {t(item.label)}
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    ))}
                </nav>

                <main className="min-w-0 flex-1">{children}</main>
            </div>

            <footer className="border-t border-line px-5 py-4 text-center text-sm text-muted">
                {t('All times :zone', { zone })}
            </footer>
        </div>
    );
}
