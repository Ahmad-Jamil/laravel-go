import { Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { useTranslate } from '../lib/i18n';
import { Avatar } from './ui';

export type Account = {
    name: string;
    email: string;
    picture_url: string | null;
    is_admin: boolean;
};

const itemClass = 'flex min-h-11 w-full items-center rounded-lg px-3 text-start text-base font-medium hover:bg-paper';

/** The signed-in user's picture, opening a list of the places they can go. */
export default function AccountMenu({ account }: { account: Account }) {
    const t = useTranslate();
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);
    const button = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        if (!open) return;

        const close = (e: MouseEvent) => {
            if (root.current && !root.current.contains(e.target as Node)) setOpen(false);
        };
        const escape = (e: KeyboardEvent) => {
            if (e.key === 'Escape') {
                setOpen(false);
                button.current?.focus();
            }
        };

        document.addEventListener('mousedown', close);
        document.addEventListener('keydown', escape);

        return () => {
            document.removeEventListener('mousedown', close);
            document.removeEventListener('keydown', escape);
        };
    }, [open]);

    return (
        <div ref={root} className="relative">
            <button
                ref={button}
                type="button"
                aria-label={t('Account menu')}
                aria-expanded={open}
                aria-controls="account-menu"
                onClick={() => setOpen((value) => !value)}
                className="flex items-center gap-1.5 rounded-full p-0.5 pe-2 hover:bg-paper"
            >
                <Avatar src={account.picture_url} name={account.name} size="sm" />
                <svg
                    viewBox="0 0 20 20"
                    aria-hidden="true"
                    className={`size-4 text-muted transition-transform ${open ? 'rotate-180' : ''}`}
                >
                    <path
                        d="m5 7.5 5 5 5-5"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </svg>
            </button>

            {open && (
                <div
                    id="account-menu"
                    className="absolute end-0 z-40 mt-2 w-64 rounded-xl border border-line bg-white p-2 shadow-[0_14px_32px_-10px_rgba(15,27,45,0.28)]"
                >
                    <div className="border-b border-line px-3 pb-3 pt-2">
                        <p className="truncate font-semibold">{account.name}</p>
                        <p className="truncate text-sm text-muted">{account.email}</p>
                    </div>

                    <ul className="mt-2 space-y-0.5">
                        <li>
                            <Link href="/profile" className={itemClass} onClick={() => setOpen(false)}>
                                {t('Profile')}
                            </Link>
                        </li>
                        <li>
                            <Link href="/appointments" className={itemClass} onClick={() => setOpen(false)}>
                                {t('My appointments')}
                            </Link>
                        </li>
                        <li>
                            <Link href="/favourites" className={itemClass} onClick={() => setOpen(false)}>
                                {t('Favourites')}
                            </Link>
                        </li>
                        <li>
                            <Link href="/vendor" className={itemClass} onClick={() => setOpen(false)}>
                                {t('Vendor')}
                            </Link>
                        </li>
                    </ul>

                    {account.is_admin && (
                        <ul className="mt-2 space-y-0.5 border-t border-line pt-2">
                            <li>
                                <Link href="/admin/overview" className={itemClass} onClick={() => setOpen(false)}>
                                    {t('Platform overview')}
                                </Link>
                                <Link href="/admin/vendors" className={itemClass} onClick={() => setOpen(false)}>
                                    {t('Manage vendors')}
                                </Link>
                            </li>
                            <li>
                                <Link href="/admin/blocked-users" className={itemClass} onClick={() => setOpen(false)}>
                                    {t('Blocked users')}
                                </Link>
                            </li>
                            <li>
                                <Link href="/admin/review-reports" className={itemClass} onClick={() => setOpen(false)}>
                                    {t('Reported reviews')}
                                </Link>
                            </li>
                            <li>
                                <Link href="/admin/categories" className={itemClass} onClick={() => setOpen(false)}>
                                    {t('Manage categories')}
                                </Link>
                            </li>
                        </ul>
                    )}

                    <div className="mt-2 border-t border-line pt-2">
                        <Link href="/logout" method="post" as="button" className={itemClass}>
                            {t('Log out')}
                        </Link>
                    </div>
                </div>
            )}
        </div>
    );
}
