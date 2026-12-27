import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import { Rating } from '../../components/Stars';
import { Button, Field, inputClass, Notice, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';

type Review = {
    id: number;
    author: string;
    verified: boolean;
    rating: number;
    body: string | null;
    private_note: string | null;
    reply: string | null;
    reported: boolean;
    created_at: string;
};

const reasons = ['abusive', 'not_about_service', 'fake', 'other'] as const;

function ReplyForm({ review }: { review: Review }) {
    const t = useTranslate();
    const form = useForm({ reply: '' });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.put(`/vendor/reviews/${review.id}/reply`, { preserveScroll: true });
    };

    return (
        <form onSubmit={submit} className="mt-3 space-y-3">
            <Field
                label={t('Your reply')}
                htmlFor={`reply-${review.id}`}
                error={form.errors.reply}
                hint={t('Everyone can read it. You can reply once, and you cannot change or delete a review.')}
            >
                <textarea
                    id={`reply-${review.id}`}
                    rows={3}
                    maxLength={1000}
                    value={form.data.reply}
                    onChange={(e) => form.setData('reply', e.target.value)}
                    className={inputClass}
                />
            </Field>
            <Button type="submit" size="sm" disabled={form.data.reply.trim() === '' || form.processing}>
                {t('Send reply')}
            </Button>
        </form>
    );
}

function ReportForm({ review, onDone }: { review: Review; onDone: () => void }) {
    const t = useTranslate();
    const form = useForm({ reason: 'abusive' as string, details: '' });
    const labels: Record<(typeof reasons)[number], string> = {
        abusive: t('Abusive or hateful'),
        not_about_service: t('Not about the service'),
        fake: t('Fake or not a real customer'),
        other: t('Something else'),
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post(`/vendor/reviews/${review.id}/report`, { preserveScroll: true, onSuccess: onDone });
    };

    return (
        <form onSubmit={submit} className="mt-3 space-y-3">
            <Field label={t('Why are you reporting it?')} htmlFor={`reason-${review.id}`} error={form.errors.reason}>
                <select
                    id={`reason-${review.id}`}
                    value={form.data.reason}
                    onChange={(e) => form.setData('reason', e.target.value)}
                    className={inputClass}
                >
                    {reasons.map((reason) => (
                        <option key={reason} value={reason}>
                            {labels[reason]}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label={t('Details (optional)')} htmlFor={`details-${review.id}`} error={form.errors.details}>
                <textarea
                    id={`details-${review.id}`}
                    rows={2}
                    maxLength={1000}
                    value={form.data.details}
                    onChange={(e) => form.setData('details', e.target.value)}
                    className={inputClass}
                />
            </Field>
            <div className="flex gap-2">
                <Button type="submit" size="sm" disabled={form.processing}>
                    {t('Report review')}
                </Button>
                <Button type="button" variant="secondary" size="sm" onClick={onDone}>
                    {t('Cancel')}
                </Button>
            </div>
        </form>
    );
}

function Item({ review }: { review: Review }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const [reporting, setReporting] = useState(false);

    return (
        <li className="border-b border-line py-5 last:border-b-0">
            <p className="flex flex-wrap items-center gap-x-3 gap-y-1">
                <span className="font-semibold">{review.author || t('Former customer')}</span>
                <Rating rating={review.rating} count={1} single />
            </p>
            <p className="mt-1 text-sm text-muted">
                {review.verified ? t('Verified appointment') : t('Not a verified customer')} ·{' '}
                {new Date(review.created_at).toLocaleDateString(locale, { dateStyle: 'long' })}
            </p>
            {review.body && <p className="mt-2 max-w-[60ch] whitespace-pre-line text-base">{review.body}</p>}

            {review.private_note && (
                <div className="mt-3 max-w-[60ch] rounded-lg bg-paper p-3">
                    <p className="text-sm font-semibold">{t('Private note to you')}</p>
                    <p className="whitespace-pre-line text-base">{review.private_note}</p>
                </div>
            )}

            {review.reply ? (
                <div className="mt-3 max-w-[60ch] border-s-4 border-line ps-4">
                    <p className="text-sm font-semibold">{t('Your reply')}</p>
                    <p className="whitespace-pre-line text-base">{review.reply}</p>
                </div>
            ) : (
                <ReplyForm review={review} />
            )}

            <div className="mt-3">
                {review.reported ? (
                    <p className="text-sm text-muted">{t('Reported. An admin will look at it.')}</p>
                ) : reporting ? (
                    <ReportForm review={review} onDone={() => setReporting(false)} />
                ) : (
                    <Button variant="secondary" size="sm" onClick={() => setReporting(true)}>
                        {t('Report this review')}
                    </Button>
                )}
            </div>
        </li>
    );
}

export default function Reviews({
    reviews,
    rating,
    review_count,
}: {
    reviews: Review[];
    rating: number;
    review_count: number;
}) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AppLayout>
            <Head title={t('Reviews')} />

            <Link href="/vendor" className="text-base font-semibold text-lapis underline underline-offset-4">
                {t('Back to vendor')}
            </Link>

            <h1 className="mt-6 font-display text-4xl font-bold sm:text-5xl">{t('Reviews')}</h1>
            <p className="mt-3">
                <Rating rating={rating} count={review_count} />
            </p>
            <p className="mt-2 max-w-[60ch] text-base text-muted">
                {t(
                    'This is feedback to help you improve. You can reply and report a review, but you cannot change or remove it.',
                )}
            </p>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8">
                {reviews.length === 0 ? (
                    <p className="text-base text-muted">{t('No reviews yet.')}</p>
                ) : (
                    <ul>
                        {reviews.map((review) => (
                            <Item key={review.id} review={review} />
                        ))}
                    </ul>
                )}
            </Sheet>
        </AppLayout>
    );
}
