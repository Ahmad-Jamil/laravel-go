import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { useTranslate } from '../../lib/i18n';
import type { AdminProp } from '../../types/admin';
import { Avatar } from '../ui';
import { icons } from './icons';

const itemClass = 'flex min-h-11 w-full items-center gap-3 rounded-lg px-3 py-2 text-start text-base hover:bg-paper';

/** The admin's name and picture in the header. It opens their name, role, My account and Log out. */
export default function AvatarMenu() {
    const t = useTranslate();
    const { admin } = usePage<{ admin: AdminProp }>().props;
    const role = admin.roles.join(', ');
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
        // Tabbing out of the menu closes it, so it is never left open behind the page.
        const leave = (e: FocusEvent) => {
            if (root.current && e.target instanceof Node && !root.current.contains(e.target)) setOpen(false);
        };

        document.addEventListener('mousedown', close);
        document.addEventListener('keydown', escape);
        document.addEventListener('focusin', leave);

        return () => {
            document.removeEventListener('mousedown', close);
            document.removeEventListener('keydown', escape);
            document.removeEventListener('focusin', leave);
        };
    }, [open]);

    return (
        <div ref={root} className="relative">
            <button
                ref={button}
                type="button"
                aria-expanded={open}
                aria-controls="admin-account-menu"
                onClick={() => setOpen((value) => !value)}
                className="flex min-h-11 items-center gap-2 rounded-full py-0.5 pe-2 ps-0.5 hover:bg-paper"
            >
                <Avatar src={admin.picture} name={admin.name} size="sm" />
                <span className="sr-only">
                    {t('Account menu')}: {admin.name}
                </span>
                <span className="hidden max-w-32 truncate text-base font-semibold lg:block" aria-hidden="true">
                    {admin.name}
                </span>
                {icons.chevron({ className: 'size-4 text-muted' })}
            </button>

            {open && (
                <div
                    id="admin-account-menu"
                    className="absolute end-0 z-40 mt-2 w-72 rounded-xl border border-line bg-white p-2 shadow-[0_14px_32px_-10px_rgba(15,27,45,0.28)]"
                >
                    <div className="flex items-center gap-3 border-b border-line px-3 pb-3 pt-2">
                        <Avatar src={admin.picture} name={admin.name} size="md" />
                        <div className="min-w-0">
                            <p className="truncate font-semibold">{admin.name}</p>
                            {role && <p className="truncate text-sm text-muted">{role}</p>}
                        </div>
                    </div>
                    <div className="mt-2">
                        <Link href="/admin/account" className={itemClass} onClick={() => setOpen(false)}>
                            {icons.account({ className: 'size-5 text-muted' })}
                            {t('My account')}
                        </Link>
                        <button
                            type="button"
                            className={itemClass}
                            onClick={() => {
                                setOpen(false);
                                router.post('/admin/logout');
                            }}
                        >
                            {icons.logout({ className: 'size-5 text-muted' })}
                            {t('Log out')}
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}
