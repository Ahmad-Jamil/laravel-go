import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { useTranslate } from '../../lib/i18n';
import type { AdminProp } from '../../types/admin';
import { Button } from '../ui';

const warnWhenLeft = 5 * 60;

/**
 * Warns when five minutes remain before the idle timeout (or the 12 hour limit) ends the session, and lets the
 * admin keep it going. Only its own timer re-renders, once a second.
 */
export default function SessionWarning() {
    const t = useTranslate();
    const { admin } = usePage<{ admin: AdminProp }>().props;
    const [deadline, setDeadline] = useState(
        () => Date.now() + Math.min(admin.idle_seconds, admin.lifetime_seconds) * 1000,
    );
    const [now, setNow] = useState(() => Date.now());
    const [working, setWorking] = useState(false);

    // A new `admin` object comes with every page the server renders, and each of those was activity.
    useEffect(() => {
        setDeadline(Date.now() + Math.min(admin.idle_seconds, admin.lifetime_seconds) * 1000);
        setNow(Date.now());
    }, [admin]);

    useEffect(() => {
        const tick = window.setInterval(() => setNow(Date.now()), 1000);

        return () => window.clearInterval(tick);
    }, []);

    const left = Math.ceil((deadline - now) / 1000);

    if (left > warnWhenLeft) return null;

    if (left <= 0) {
        return (
            <div role="alert" className="border-b border-danger/30 bg-[#fbe4e1] px-5 py-3 text-base text-ink">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3">
                    <p className="font-semibold">{t('Your session has ended.')}</p>
                    <Link
                        href="/admin/login"
                        className="min-h-11 content-center font-semibold text-lapis underline underline-offset-4"
                    >
                        {t('Log in again')}
                    </Link>
                </div>
            </div>
        );
    }

    const keep = () => {
        setWorking(true);
        router.post(
            '/admin/session/keep-alive',
            {},
            { only: ['admin'], preserveScroll: true, preserveState: true, onFinish: () => setWorking(false) },
        );
    };

    return (
        <div role="status" className="border-b border-caution/30 bg-[#fdf0d5] px-5 py-3 text-base text-ink">
            <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3">
                <p className="font-semibold">{t('You will be logged out soon.')}</p>
                <Button size="sm" variant="secondary" disabled={working} onClick={keep} className="min-h-11">
                    {working ? t('Saving...') : t('Stay logged in')}
                </Button>
            </div>
        </div>
    );
}
