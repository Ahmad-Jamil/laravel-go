import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import AvatarMenu from '../components/admin/AvatarMenu';
import { icons } from '../components/admin/icons';
import NotificationBell from '../components/admin/NotificationBell';
import SessionWarning from '../components/admin/SessionWarning';
import { Avatar, inputClass, Wordmark } from '../components/ui';
import { useAdminTime, useCan } from '../lib/adminTime';
import { useDocumentLocale, useTranslate } from '../lib/i18n';
import type { AdminNotificationsProp, AdminProp } from '../types/admin';

type Item = { label: string; href: string; permission: string; icon: keyof typeof icons };

/** The navigation: a group shows only the links the admin may open. */
const groups: { label: string; items: Item[] }[] = [
    {
        label: 'Analytics',
        items: [{ label: 'Overview', href: '/admin/overview', permission: 'analytics.view', icon: 'overview' }],
    },
    { label: 'Users', items: [{ label: 'Users', href: '/admin/users', permission: 'users.view', icon: 'users' }] },
    {
        label: 'Vendors',
        items: [{ label: 'Vendors', href: '/admin/vendors', permission: 'vendors.view', icon: 'vendors' }],
    },
    {
        label: 'Reviews',
        items: [
            { label: 'Reported reviews', href: '/admin/review-reports', permission: 'reviews.view', icon: 'reviews' },
        ],
    },
    {
        label: 'Content',
        items: [
            { label: 'Categories', href: '/admin/categories', permission: 'categories.view', icon: 'categories' },
            { label: 'Countries', href: '/admin/countries', permission: 'countries.manage', icon: 'countries' },
        ],
    },
    {
        label: 'Administration',
        items: [
            { label: 'Roles', href: '/admin/roles', permission: 'roles.view', icon: 'roles' },
            { label: 'Admins', href: '/admin/admins', permission: 'admins.view', icon: 'admins' },
        ],
    },
];

const linkClass = 'flex min-h-11 items-center gap-3 rounded-lg px-3 py-2 text-base font-semibold';

function NavGroups({ path }: { path: string }) {
    const t = useTranslate();
    const can = useCan();
    const visible = groups
        .map((group) => ({ ...group, items: group.items.filter((item) => can(item.permission)) }))
        .filter((group) => group.items.length > 0);

    return (
        <>
            {visible.map((group) => (
                <div key={group.label} className="mb-5">
                    <p className="mb-1 px-3 text-sm font-semibold text-muted">{t(group.label)}</p>
                    <ul>
                        {group.items.map((item) => {
                            const current = path === item.href || path.startsWith(`${item.href}/`);

                            return (
                                <li key={item.href}>
                                    <Link
                                        href={item.href}
                                        aria-current={current ? 'page' : undefined}
                                        className={`${linkClass} ${
                                            current
                                                ? 'bg-lapis/10 text-lapis shadow-[inset_3px_0_0_var(--color-lapis)] rtl:shadow-[inset_-3px_0_0_var(--color-lapis)]'
                                                : 'text-ink hover:bg-paper hover:text-lapis'
                                        }`}
                                    >
                                        {icons[item.icon]({ className: 'size-5' })}
                                        {t(item.label)}
                                    </Link>
                                </li>
                            );
                        })}
                    </ul>
                </div>
            ))}
        </>
    );
}

/** The menu for phones: it holds the navigation and the admin's own links. It is a native dialog, so focus stays inside, Escape closes it and focus returns to the menu button. */
function Drawer({ open, onClose, path }: { open: boolean; onClose: () => void; path: string }) {
    const t = useTranslate();
    const { admin, notifications } = usePage<{ admin: AdminProp; notifications: AdminNotificationsProp | null }>()
        .props;
    const dialog = useRef<HTMLDialogElement>(null);
    const unread = notifications?.unread ?? 0;

    useEffect(() => {
        const element = dialog.current;
        if (!element) return;

        if (open && !element.open) element.showModal();
        else if (!open && element.open) element.close();
    }, [open]);

    // Going to another page closes the menu.
    useEffect(
        () =>
            router.on('navigate', () => {
                if (dialog.current?.open) onClose();
            }),
        [onClose],
    );

    return (
        <dialog
            ref={dialog}
            id="admin-drawer"
            aria-label={t('Menu')}
            onClose={onClose}
            onClick={(e) => e.target === dialog.current && onClose()}
            className="m-0 me-auto h-dvh max-h-none w-80 max-w-[88vw] bg-white p-0 text-ink shadow-xl backdrop:bg-ink/40 md:hidden"
        >
            <div className="flex h-full flex-col">
                <div className="flex items-center justify-between gap-3 border-b border-line px-4 py-3">
                    <Wordmark name={t('Admin')} />
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label={t('Close menu')}
                        className="flex size-11 items-center justify-center rounded-full hover:bg-paper"
                    >
                        {icons.close({ className: 'size-6' })}
                    </button>
                </div>

                <div className="flex-1 overflow-y-auto px-3 py-4">
                    <div className="mb-4 flex items-center gap-3 px-3">
                        <Avatar src={admin.picture} name={admin.name} size="md" />
                        <div className="min-w-0">
                            <p className="truncate font-semibold">{admin.name}</p>
                            <p className="truncate text-sm text-muted">{admin.roles.join(', ') || admin.email}</p>
                        </div>
                    </div>

                    <ul className="mb-5 border-b border-line pb-4">
                        <li>
                            <Link
                                href="/admin/account"
                                aria-current={path === '/admin/account' ? 'page' : undefined}
                                className={`${linkClass} hover:bg-paper`}
                            >
                                {icons.account({ className: 'size-5' })}
                                {t('My account')}
                            </Link>
                        </li>
                        <li>
                            <Link
                                href="/admin/notifications"
                                aria-current={path === '/admin/notifications' ? 'page' : undefined}
                                className={`${linkClass} hover:bg-paper`}
                            >
                                {icons.bell({ className: 'size-5' })}
                                {t('Notifications')}
                                {unread > 0 && (
                                    <span className="ms-auto rounded-full bg-danger px-2 py-0.5 text-sm font-bold text-white">
                                        {unread > 99 ? '99+' : unread}
                                        <span className="sr-only"> {t('unread')}</span>
                                    </span>
                                )}
                            </Link>
                        </li>
                    </ul>

                    <nav aria-label={t('Admin')}>
                        <NavGroups path={path} />
                    </nav>
                </div>

                <div className="border-t border-line p-3">
                    <button
                        type="button"
                        onClick={() => router.post('/admin/logout')}
                        className={`${linkClass} w-full hover:bg-paper`}
                    >
                        {icons.logout({ className: 'size-5' })}
                        {t('Log out')}
                    </button>
                </div>
            </div>
        </dialog>
    );
}

export default function AdminLayout({ children }: { children: ReactNode }) {
    const { url, props } = usePage<{ name: string }>();
    const { name } = props;
    const t = useTranslate();
    const can = useCan();
    const { zone } = useAdminTime();
    const [menuOpen, setMenuOpen] = useState(false);
    const menuButton = useRef<HTMLButtonElement>(null);
    useDocumentLocale();

    const path = url.split('?')[0];
    const searching = path === '/admin/search' ? (new URLSearchParams(url.split('?')[1] ?? '').get('q') ?? '') : '';
    const canSearch = can('users.view') || can('vendors.view') || can('appointments.view');
    const search = (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const q = new FormData(e.currentTarget).get('q');
        router.get('/admin/search', { q: typeof q === 'string' ? q.trim() : '' });
    };

    const closeMenu = () => {
        setMenuOpen(false);
        menuButton.current?.focus();
    };

    return (
        <div className="flex min-h-screen flex-col">
            <Head>
                <meta name="robots" content="noindex" />
            </Head>

            <a
                href="#admin-main"
                className="sr-only rounded-lg bg-white px-4 py-2 font-semibold text-lapis focus:not-sr-only focus:absolute focus:start-3 focus:top-3 focus:z-50"
            >
                {t('Skip to content')}
            </a>

            <header className="sticky top-0 z-30 border-b border-line bg-white/95 backdrop-blur">
                <SessionWarning />
                <div className="mx-auto flex w-full max-w-7xl flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2 sm:px-5">
                    <button
                        ref={menuButton}
                        type="button"
                        aria-label={t('Open menu')}
                        aria-expanded={menuOpen}
                        aria-controls="admin-drawer"
                        onClick={() => setMenuOpen(true)}
                        className="flex size-11 items-center justify-center rounded-lg hover:bg-paper md:hidden"
                    >
                        {icons.menu({ className: 'size-6' })}
                    </button>

                    <Link href="/admin" className="flex min-h-11 items-center gap-2">
                        <Wordmark name={name} />
                        <span className="hidden text-base font-semibold text-muted sm:inline">{t('Admin')}</span>
                    </Link>

                    {canSearch && (
                        <form
                            role="search"
                            onSubmit={search}
                            className="relative order-last min-w-0 basis-full md:order-none md:ms-4 md:max-w-md md:flex-1 md:basis-auto"
                        >
                            <label htmlFor="admin-search" className="sr-only">
                                {t('Search users, vendors or an appointment number')}
                            </label>
                            <span className="pointer-events-none absolute inset-y-0 start-3 flex items-center text-muted">
                                {icons.search({ className: 'size-4' })}
                            </span>
                            <input
                                key={searching}
                                id="admin-search"
                                name="q"
                                type="search"
                                defaultValue={searching}
                                maxLength={100}
                                placeholder={t('Search users, vendors or an appointment number')}
                                className={`${inputClass} !bg-paper !ps-9 text-sm`}
                            />
                        </form>
                    )}

                    <div className="ms-auto flex items-center gap-1">
                        <NotificationBell />
                        <div className="hidden md:block">
                            <AvatarMenu />
                        </div>
                    </div>
                </div>
            </header>

            <Drawer open={menuOpen} onClose={closeMenu} path={path} />

            <div className="mx-auto flex w-full max-w-7xl flex-1 flex-col gap-8 px-4 py-6 sm:px-5 md:flex-row md:py-8">
                <nav
                    aria-label={t('Admin')}
                    className="hidden shrink-0 md:sticky md:top-24 md:block md:max-h-[calc(100dvh-7rem)] md:w-60 md:self-start md:overflow-y-auto"
                >
                    <NavGroups path={path} />
                </nav>

                <main id="admin-main" tabIndex={-1} className="min-w-0 flex-1 outline-none">
                    {children}
                </main>
            </div>

            <footer className="border-t border-line px-5 py-4 text-center text-sm text-muted">
                {t('All times :zone', { zone })}
            </footer>
        </div>
    );
}
