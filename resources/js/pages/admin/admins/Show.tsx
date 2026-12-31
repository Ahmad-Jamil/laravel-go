import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import CriticalActionDialog from '../../../components/admin/CriticalActionDialog';
import type { Confirmation } from '../../../components/admin/CriticalActionDialog';
import { Button, buttonClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useAdminTime } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { AdminActivity, AdminDetail } from '../../../types/adminAccounts';
import { statusLabels } from './Index';

type Action = 'deactivate' | 'reactivate' | 'reset' | 'sessions';

export default function Show({
    admin,
    recent_activity,
    can,
    is_self,
}: {
    admin: AdminDetail;
    recent_activity: AdminActivity[];
    can: { edit: boolean; invite: boolean; deactivate: boolean };
    is_self: boolean;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const { status, errors } = usePage<{ status?: string | null; errors: Record<string, string> }>().props;
    const [action, setAction] = useState<Action | null>(null);
    const [processing, setProcessing] = useState(false);

    const copy: Record<Action, { title: string; description: string; label: string }> = {
        deactivate: {
            title: t('Deactivate this admin?'),
            description: t('They are logged out now and cannot log in until you reactivate them.'),
            label: t('Deactivate'),
        },
        reactivate: {
            title: t('Reactivate this admin?'),
            description: t('They can log in again. Their old sessions stay ended.'),
            label: t('Reactivate'),
        },
        reset: {
            title: t('Reset two-factor authentication?'),
            description: t(
                'Their password and authenticator are removed, their sessions end, and a new setup link is emailed.',
            ),
            label: t('Reset 2FA'),
        },
        sessions: {
            title: t('End all sessions?'),
            description: t('They are logged out on every device and must log in again.'),
            label: t('End all sessions'),
        },
    };

    const confirm = (confirmation: Confirmation) => {
        if (!action) return;
        setProcessing(true);

        const options = {
            preserveScroll: true,
            data: confirmation,
            onSuccess: () => setAction(null),
            onError: (problems: Record<string, string>) => {
                if (!problems.reason && !problems.code) setAction(null);
            },
            onFinish: () => setProcessing(false),
        };
        const base = `/admin/admins/${admin.id}`;

        if (action === 'deactivate') router.post(`${base}/deactivation`, confirmation, options);
        if (action === 'reactivate') router.delete(`${base}/deactivation`, options);
        if (action === 'reset') router.post(`${base}/two-factor-reset`, confirmation, options);
        if (action === 'sessions') router.delete(`${base}/sessions`, options);
    };

    const details: [string, string][] = [
        [t('Email'), admin.email],
        [t('Country'), admin.country],
        [t('Roles'), admin.roles.join(', ') || '—'],
        [t('Status'), t(statusLabels[admin.status])],
        [t('Two-factor'), admin.two_factor ? t('On') : t('Off')],
        [t('Last login'), admin.last_login_at ? time.dateTime(admin.last_login_at) : '—'],
        [t('Invited by'), admin.invited_by ?? '—'],
        [t('Created'), time.dateTime(admin.created_at)],
    ];

    return (
        <AdminLayout>
            <Head title={admin.name} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{admin.name}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}
            {errors.admin && (
                <Notice tone="error" className="mt-6">
                    {errors.admin}
                </Notice>
            )}
            {is_self && <Notice className="mt-6">{t('This is your own account.')}</Notice>}

            <Sheet className="mt-8">
                <dl className="grid gap-4 sm:grid-cols-2">
                    {details.map(([label, value]) => (
                        <div key={label}>
                            <dt className="text-sm text-muted">{label}</dt>
                            <dd className="text-base font-semibold">{value}</dd>
                        </div>
                    ))}
                </dl>

                {!is_self && (
                    <div className="mt-8 flex flex-wrap gap-3">
                        {can.edit && (
                            <Link href={`/admin/admins/${admin.id}/edit`} className={buttonClass('secondary')}>
                                {t('Edit roles and country')}
                            </Link>
                        )}
                        {can.invite && admin.status === 'invited' && (
                            <Button
                                variant="secondary"
                                onClick={() =>
                                    router.post(`/admin/admins/${admin.id}/invitation`, {}, { preserveScroll: true })
                                }
                            >
                                {t('Resend invitation')}
                            </Button>
                        )}
                        {can.deactivate && (
                            <>
                                {admin.status === 'deactivated' ? (
                                    <Button variant="secondary" onClick={() => setAction('reactivate')}>
                                        {t('Reactivate')}
                                    </Button>
                                ) : (
                                    <Button variant="danger" onClick={() => setAction('deactivate')}>
                                        {t('Deactivate')}
                                    </Button>
                                )}
                                <Button variant="danger" onClick={() => setAction('reset')}>
                                    {t('Reset 2FA')}
                                </Button>
                                <Button variant="danger" onClick={() => setAction('sessions')}>
                                    {t('End all sessions')}
                                </Button>
                            </>
                        )}
                    </div>
                )}
            </Sheet>

            <h2 className="mt-10 font-display text-2xl font-bold">{t('Recent activity')}</h2>
            <Sheet className="mt-4 !p-0">
                {recent_activity.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('Nothing yet.')}</p>
                ) : (
                    <ul className="divide-y divide-line">
                        {recent_activity.map((entry, index) => (
                            <li key={index} className="flex flex-wrap items-center justify-between gap-2 p-4 sm:px-6">
                                <span dir="ltr" className="font-semibold">
                                    {entry.action}
                                    {entry.subject && (
                                        <span className="font-normal text-muted"> · {entry.subject}</span>
                                    )}
                                </span>
                                <span className="text-sm text-muted">{time.dateTime(entry.created_at)}</span>
                            </li>
                        ))}
                    </ul>
                )}
            </Sheet>

            <Link
                href="/admin/admins"
                className="mt-6 inline-block font-semibold text-lapis underline underline-offset-4"
            >
                {t('Back to admins')}
            </Link>

            <CriticalActionDialog
                open={action !== null}
                title={action ? copy[action].title : ''}
                description={action ? copy[action].description : ''}
                confirmLabel={action ? copy[action].label : ''}
                processing={processing}
                errors={{ reason: errors.reason ?? errors.admin, code: errors.code }}
                onConfirm={confirm}
                onCancel={() => setAction(null)}
            />
        </AdminLayout>
    );
}
