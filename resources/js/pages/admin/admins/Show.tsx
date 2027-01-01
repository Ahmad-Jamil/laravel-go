import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import ReasonField from '../../../components/admin/ReasonField';
import StatusBadge from '../../../components/admin/StatusBadge';
import { Avatar, Button, buttonClass, ConfirmDialog, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import PageHeader from '../../../components/admin/PageHeader';
import { useAdminTime } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { AdminActivity, AdminDetail } from '../../../types/adminAccounts';
import { statusLabels } from './Index';

type Action = 'deactivate' | 'reactivate' | 'sessions' | 'invitation';

export default function Show({
    target: admin,
    recent_activity,
    can,
    is_self,
}: {
    target: AdminDetail;
    recent_activity: AdminActivity[];
    can: { edit: boolean; invite: boolean; deactivate: boolean };
    is_self: boolean;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const { status, errors } = usePage<{ status?: string | null; errors: Record<string, string> }>().props;
    const [action, setAction] = useState<Action | null>(null);
    const [reason, setReason] = useState('');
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
        invitation: {
            title: t('Resend the invitation?'),
            description: t('A new setup link is emailed and the old one stops working.'),
            label: t('Resend invitation'),
        },
        sessions: {
            title: t('End all sessions?'),
            description: t('They are logged out on every device and must log in again.'),
            label: t('End all sessions'),
        },
    };

    const close = () => {
        setAction(null);
        setReason('');
    };

    const confirm = () => {
        if (!action) return;
        setProcessing(true);

        const options = {
            preserveScroll: true,
            onSuccess: close,
            onError: (problems: Record<string, string>) => {
                if (!problems.reason) close();
            },
            onFinish: () => setProcessing(false),
        };
        const base = `/admin/admins/${admin.id}`;
        const data = { reason };

        if (action === 'deactivate') router.post(`${base}/deactivation`, data, options);
        if (action === 'reactivate') router.delete(`${base}/deactivation`, { ...options, data });
        if (action === 'invitation') router.post(`${base}/invitation`, data, options);
        if (action === 'sessions') router.delete(`${base}/sessions`, { ...options, data });
    };

    const details: [string, string][] = [
        [t('Email'), admin.email],
        [t('Phone'), admin.phone_masked || '—'],
        [t('Country'), admin.country],
        [t('Roles'), admin.roles.join(', ') || '—'],
        [t('Status'), t(statusLabels[admin.status])],
        [t('Last login'), admin.last_login_at ? time.dateTime(admin.last_login_at) : '—'],
        [t('Invited by'), admin.invited_by ?? '—'],
        [t('Created'), time.dateTime(admin.created_at)],
    ];

    return (
        <AdminLayout>
            <Head title={admin.name} />

            <PageHeader
                title={admin.name}
                eyebrow={<Avatar src={admin.picture} name={admin.name} size="lg" />}
                action={<StatusBadge status={admin.status} />}
            />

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
                            <Button variant="secondary" onClick={() => setAction('invitation')}>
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

            <ConfirmDialog
                open={action !== null}
                title={action ? copy[action].title : ''}
                description={action ? copy[action].description : ''}
                confirmLabel={action ? copy[action].label : ''}
                processing={processing}
                onConfirm={confirm}
                onCancel={close}
            >
                <ReasonField value={reason} onChange={setReason} error={errors.reason ?? errors.admin} />
            </ConfirmDialog>
        </AdminLayout>
    );
}
