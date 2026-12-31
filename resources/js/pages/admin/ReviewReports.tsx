import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Rating } from '../../components/Stars';
import { Button, Field, inputClass, Notice, Sheet } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import { useAdminTime } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';

type Report = {
    id: number;
    reason: string;
    details: string | null;
    vendor: string;
    author: string;
    verified: boolean;
    rating: number;
    body: string | null;
    reply: string | null;
    reported_at: string;
};

const labels: Record<string, string> = {
    abusive: 'Abusive or hateful',
    not_about_service: 'Not about the service',
    fake: 'Fake or not a real customer',
    other: 'Something else',
};

function Item({ report }: { report: Report }) {
    const t = useTranslate();
    const time = useAdminTime();
    const [reason, setReason] = useState('');
    const [processing, setProcessing] = useState(false);

    const decide = (decision: 'hide' | 'keep') => {
        setProcessing(true);
        router.put(
            `/admin/review-reports/${report.id}`,
            { decision, reason },
            { preserveScroll: true, onFinish: () => setProcessing(false) },
        );
    };

    return (
        <li className="border-b border-line py-5 last:border-b-0">
            <p className="font-semibold">{t('Reported by :vendor', { vendor: report.vendor })}</p>
            <p className="mt-1 text-sm text-muted">
                {labels[report.reason] ? t(labels[report.reason]) : report.reason}
                {report.details ? ` — ${report.details}` : ''}
            </p>
            <p className="mt-1 text-sm text-muted">{time.dateTime(report.reported_at)}</p>

            <div className="mt-3 max-w-[60ch] rounded-lg bg-paper p-3">
                <p className="flex flex-wrap items-center gap-x-3">
                    <span className="font-semibold">{report.author || t('Former customer')}</span>
                    <Rating rating={report.rating} count={1} single />
                    <span className="text-sm text-muted">
                        {report.verified ? t('Verified appointment') : t('Not a verified customer')}
                    </span>
                </p>
                {report.body && <p className="mt-2 whitespace-pre-line text-base">{report.body}</p>}
            </div>

            <div className="mt-3 max-w-[60ch]">
                <Field label={t('Reason for hiding it (kept in the log)')} htmlFor={`reason-${report.id}`}>
                    <input
                        id={`reason-${report.id}`}
                        value={reason}
                        maxLength={500}
                        onChange={(e) => setReason(e.target.value)}
                        className={inputClass}
                    />
                </Field>
            </div>
            <div className="mt-3 flex gap-2">
                <Button
                    variant="danger"
                    size="sm"
                    disabled={processing || reason.trim() === ''}
                    onClick={() => decide('hide')}
                >
                    {t('Hide the review')}
                </Button>
                <Button variant="secondary" size="sm" disabled={processing} onClick={() => decide('keep')}>
                    {t('Keep the review')}
                </Button>
            </div>
        </li>
    );
}

export default function ReviewReports({ reports }: { reports: Report[] }) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AdminLayout>
            <Head title={t('Reported reviews')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Reported reviews')}</h1>
            <p className="mt-2 max-w-[60ch] text-base text-muted">
                {t(
                    'Hide a review only if it is abusive, not about the service, or fake. Say why: the reason is kept. Disliking a review is not a reason.',
                )}
            </p>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8">
                {reports.length === 0 ? (
                    <p className="text-base text-muted">{t('No reported reviews.')}</p>
                ) : (
                    <ul>
                        {reports.map((report) => (
                            <Item key={report.id} report={report} />
                        ))}
                    </ul>
                )}
            </Sheet>
        </AdminLayout>
    );
}
