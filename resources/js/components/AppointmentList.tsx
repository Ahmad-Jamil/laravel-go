import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import {
    closeAppointment,
    keepView,
    localEquivalent,
    momentPart,
    needsOutcome,
    reminderLabel,
    zoneName,
} from '../lib/appointments';
import type { AppointmentItem } from '../lib/appointments';
import { NO_SHOW_LIMIT, NO_SHOW_WARNING } from '../lib/appointments';
import { useTranslate } from '../lib/i18n';
import SlotPicker from './SlotPicker';
import { Button, buttonClass, ConfirmDialog } from './ui';

export function Reschedule({
    item,
    onDone,
    onMoved = onDone,
}: {
    item: AppointmentItem;
    onDone: () => void;
    /** What to do once the appointment was moved. Defaults to closing the form. */
    onMoved?: () => void;
}) {
    const t = useTranslate();
    const { url } = usePage();
    const form = useForm({ starts_at: '' });

    return (
        <form
            className="mt-4 border-t border-line pt-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.put(keepView(`/appointments/${item.id}`, url), {
                    preserveScroll: true,
                    preserveState: true,
                    onSuccess: onMoved,
                });
            }}
        >
            <SlotPicker
                vendorId={item.vendor_id}
                appointmentId={item.id}
                timezone={item.timezone}
                value={form.data.starts_at}
                onChange={(startsAt) => form.setData('starts_at', startsAt)}
            />

            {form.errors.starts_at && (
                <p role="alert" className="mt-2 text-sm font-semibold text-danger">
                    {form.errors.starts_at}
                </p>
            )}

            <div className="mt-4 flex gap-3">
                <Button type="submit" size="sm" disabled={!form.data.starts_at || form.processing}>
                    {t('Move appointment')}
                </Button>
                <Button variant="secondary" size="sm" onClick={onDone}>
                    {t('Keep current time')}
                </Button>
            </div>
        </form>
    );
}

/** Who the appointment is with, when, the note, and whether it was cancelled. Shared by the list and the calendar popup. */
export function Details({ item }: { item: AppointmentItem }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;

    const cancelledLabel =
        item.cancelled_by === 'vendor'
            ? t('Cancelled by the vendor')
            : item.cancelled_by === 'user'
              ? t('Cancelled by the customer')
              : t('Cancelled');

    const part = (options: Intl.DateTimeFormatOptions) => momentPart(item.starts_at, item.timezone, options, locale);
    const yourTime = localEquivalent(item.starts_at, item.timezone, locale);

    return (
        <div className="min-w-0">
            <p className="truncate font-display text-xl font-bold">{item.name || t('Former customer')}</p>
            <p className="text-base">
                {part({ weekday: 'long' })}, {part({ hour: '2-digit', minute: '2-digit' })}{' '}
                {zoneName(item.starts_at, item.timezone, locale)}
            </p>
            {yourTime && <p className="text-sm text-muted">{t('Your time: :time', { time: yourTime })}</p>}
            {item.service && <p className="mt-1 text-base font-semibold">{item.service}</p>}
            {item.note && <p className="mt-1 text-base text-muted">{item.note}</p>}
            {item.reminder_minutes && item.status === 'booked' && (
                <p className="mt-1 text-sm text-muted">
                    {t('Reminder')}: {reminderLabel(t, item.reminder_minutes)}
                </p>
            )}
            {(item.status === 'completed' || item.status === 'no_show') && (
                <p
                    className={`mt-2 inline-block rounded-full px-3 py-1 text-sm font-semibold ${
                        item.status === 'completed' ? 'bg-success/10 text-success' : 'bg-danger/10 text-danger'
                    }`}
                >
                    {item.status === 'completed' ? t('Done') : t('Not shown up')}
                </p>
            )}
            {item.booked_by === 'vendor' && <p className="mt-1 text-sm text-muted">{t('Booked by the vendor')}</p>}
            {item.customer_rating !== null && item.customer_rating !== undefined && (
                <p className="mt-1 text-sm text-muted">
                    {t('Customer rating from vendors: :rating out of 5', { rating: item.customer_rating.toFixed(1) })}
                </p>
            )}
            {item.status === 'cancelled' && (
                <p className="mt-2 inline-block rounded-full bg-danger/10 px-3 py-1 text-sm font-semibold text-danger">
                    {cancelledLabel}
                </p>
            )}
            {item.status === 'pending' && (
                <p className="mt-2 text-sm">
                    <span className="inline-block rounded-full bg-caution/10 px-3 py-1 font-semibold text-caution">
                        {t('Request')}
                    </span>
                    {item.expires_at && (
                        <span className="ms-2 text-muted">
                            {t('Waiting for an answer until :time', {
                                time: momentPart(
                                    item.expires_at,
                                    item.timezone,
                                    { dateStyle: 'medium', timeStyle: 'short' },
                                    locale,
                                ),
                            })}
                        </span>
                    )}
                </p>
            )}
        </div>
    );
}

/** The vendor's answer to a request: accept it, which books it, or decline it, which frees the time. */
export function RequestAnswer({ item, onDone }: { item: AppointmentItem; onDone?: () => void }) {
    const t = useTranslate();
    const { url } = usePage();
    const [processing, setProcessing] = useState(false);

    const answer = (decision: 'accept' | 'decline') => {
        setProcessing(true);
        router.put(
            keepView(`/appointments/${item.id}/approval`, url),
            { decision },
            { preserveScroll: true, onSuccess: onDone, onFinish: () => setProcessing(false) },
        );
    };

    return (
        <div className="flex gap-2">
            <Button size="sm" disabled={processing} onClick={() => answer('accept')}>
                {t('Accept')}
            </Button>
            <Button variant="danger" size="sm" disabled={processing} onClick={() => answer('decline')}>
                {t('Decline')}
            </Button>
        </div>
    );
}

/** One appointment with its actions. */
export function Row({
    item,
    canReschedule,
    canClose = false,
    customer = false,
    upcoming,
}: {
    item: AppointmentItem;
    canReschedule: boolean;
    /** The vendor may say what happened at an appointment whose time has come. */
    canClose?: boolean;
    /** The list is the customer's own, where an appointment the vendor booked can be confirmed or refused. */
    customer?: boolean;
    upcoming: boolean;
}) {
    const t = useTranslate();
    const page = usePage<{ locale: string }>();
    const { locale } = page.props;
    const { url } = page;
    const [moving, setMoving] = useState(false);
    const [confirming, setConfirming] = useState(false);
    const [processing, setProcessing] = useState(false);
    const [absent, setAbsent] = useState(false);
    const [refusing, setRefusing] = useState(false);

    const part = (options: Intl.DateTimeFormatOptions) => momentPart(item.starts_at, item.timezone, options, locale);
    const cancelled = item.status === 'cancelled';

    return (
        <li className="overflow-hidden rounded-2xl border border-line bg-white">
            <div className="flex items-stretch">
                <div
                    className={`flex w-20 shrink-0 flex-col items-center justify-center px-2 py-4 sm:w-24 ${
                        upcoming ? 'bg-lapis text-white' : 'bg-paper text-muted'
                    } ${cancelled ? 'line-through' : ''}`}
                >
                    <span className="text-sm font-semibold">{part({ month: 'short' })}</span>
                    <span className="font-display text-4xl font-bold leading-none">{part({ day: 'numeric' })}</span>
                    <span className="mt-1 text-xs">{part({ year: 'numeric' })}</span>
                </div>

                <div className="flex min-w-0 flex-1 flex-wrap items-start justify-between gap-3 border-s-2 border-dashed border-line px-4 py-4 sm:px-5">
                    <Details item={item} />

                    {canClose && needsOutcome(item) && (
                        <div className="flex gap-2">
                            <Button
                                variant="secondary"
                                size="sm"
                                onClick={() => closeAppointment(item, 'completed', url)}
                            >
                                {t('Done')}
                            </Button>
                            <Button variant="danger" size="sm" onClick={() => setAbsent(true)}>
                                {t('Not shown up')}
                            </Button>
                        </div>
                    )}

                    {customer && item.book_again_url && (
                        <Link href={item.book_again_url} className={buttonClass('secondary', 'sm')}>
                            {t('Book again')}
                        </Link>
                    )}
                    {customer && item.can_review && (
                        <Link href={`/appointments/${item.id}/review`} className={buttonClass('secondary', 'sm')}>
                            {t('Write a review')}
                        </Link>
                    )}
                    {!customer && item.can_rate && (
                        <Link href={`/appointments/${item.id}/rating`} className={buttonClass('secondary', 'sm')}>
                            {t('Rate customer')}
                        </Link>
                    )}
                    {!customer && item.rated && <p className="text-sm text-muted">{t('Customer rated')}</p>}
                    {customer && item.reviewed && <p className="text-sm text-muted">{t('Reviewed')}</p>}

                    {customer && upcoming && item.booked_by === 'vendor' && !item.confirmed && (
                        <div className="flex gap-2">
                            <Button
                                variant="secondary"
                                size="sm"
                                onClick={() =>
                                    router.put(`/appointments/${item.id}/confirmation`, {}, { preserveScroll: true })
                                }
                            >
                                {t('Confirm')}
                            </Button>
                            <Button variant="danger" size="sm" onClick={() => setRefusing(true)}>
                                {t('This is not mine')}
                            </Button>
                        </div>
                    )}

                    {upcoming && customer && item.changes_closed && (
                        <p className="max-w-52 text-sm text-muted">
                            {t('This appointment can no longer be changed online. Please contact the vendor.')}
                        </p>
                    )}

                    {upcoming && !customer && item.status === 'pending' && <RequestAnswer item={item} />}

                    {upcoming && customer && item.status === 'pending' && (
                        <Button variant="danger" size="sm" onClick={() => setConfirming(true)}>
                            {t('Cancel request')}
                        </Button>
                    )}

                    {upcoming && item.status === 'booked' && !(customer && item.changes_closed) && (
                        <div className="flex gap-2">
                            {canReschedule && (
                                <Button variant="secondary" size="sm" onClick={() => setMoving(!moving)}>
                                    {t('Change time')}
                                </Button>
                            )}
                            <Button variant="danger" size="sm" onClick={() => setConfirming(true)}>
                                {t('Cancel appointment')}
                            </Button>
                        </div>
                    )}
                </div>
            </div>

            <div className={moving ? 'px-5 pb-5' : undefined}>
                {moving && <Reschedule item={item} onDone={() => setMoving(false)} />}
            </div>

            <ConfirmDialog
                open={refusing}
                title={t('Is this appointment not yours?')}
                description={t('It is cancelled and the vendor is told.')}
                confirmLabel={t('Cancel appointment')}
                processing={processing}
                onCancel={() => setRefusing(false)}
                onConfirm={() => {
                    setProcessing(true);
                    router.delete(keepView(`/appointments/${item.id}`, url), {
                        preserveScroll: true,
                        preserveState: true,
                        onFinish: () => {
                            setProcessing(false);
                            setRefusing(false);
                        },
                    });
                }}
            />

            <ConfirmDialog
                open={absent}
                title={t('Mark as not shown up?')}
                description={t(NO_SHOW_WARNING, { count: NO_SHOW_LIMIT })}
                confirmLabel={t('Not shown up')}
                processing={processing}
                onCancel={() => setAbsent(false)}
                onConfirm={() => {
                    setProcessing(true);
                    closeAppointment(item, 'no_show', url, {
                        onFinish: () => {
                            setProcessing(false);
                            setAbsent(false);
                        },
                    });
                }}
            />

            <ConfirmDialog
                open={confirming}
                title={t('Cancel this appointment?')}
                description={t('The time becomes free for other customers.')}
                confirmLabel={t('Cancel appointment')}
                processing={processing}
                onCancel={() => setConfirming(false)}
                onConfirm={() => {
                    setProcessing(true);
                    router.delete(keepView(`/appointments/${item.id}`, url), {
                        preserveScroll: true,
                        preserveState: true,
                        onFinish: () => {
                            setProcessing(false);
                            setConfirming(false);
                        },
                    });
                }}
            />
        </li>
    );
}

/** Upcoming appointments with their actions, then the past and cancelled ones. */
export default function AppointmentList({
    upcoming,
    past,
    more_upcoming = false,
    canReschedule,
    canClose = false,
    customer = false,
    nested = false,
}: {
    upcoming: AppointmentItem[];
    past: AppointmentItem[];
    /** More upcoming appointments exist than the list shows. */
    more_upcoming?: boolean;
    canReschedule: boolean;
    /** Show the vendor's "Needs an outcome" appointments, with their Done and Not shown up buttons. */
    canClose?: boolean;
    /** The list is the customer's own. */
    customer?: boolean;
    /** Headings sit one level lower when the list is inside a titled section. */
    nested?: boolean;
}) {
    const t = useTranslate();
    const Heading = nested ? 'h3' : 'h2';
    const open = canClose ? past.filter(needsOutcome) : [];
    const closed = canClose ? past.filter((item) => !needsOutcome(item)) : past;

    return (
        <div className="space-y-10">
            {open.length > 0 && (
                <section>
                    <Heading className="font-display text-2xl font-bold">{t('Needs an outcome')}</Heading>
                    <ul className="mt-4 space-y-3">
                        {open.map((item) => (
                            <Row key={item.id} item={item} canReschedule={false} canClose upcoming={false} />
                        ))}
                    </ul>
                </section>
            )}

            {upcoming.length > 0 && (
                <section>
                    <Heading className="font-display text-2xl font-bold">{t('Upcoming')}</Heading>
                    <ul className="mt-4 space-y-3">
                        {upcoming.map((item) => (
                            <Row key={item.id} item={item} canReschedule={canReschedule} customer={customer} upcoming />
                        ))}
                    </ul>
                    {more_upcoming && (
                        <p className="mt-3 text-sm text-muted">
                            {t('Only the first :count upcoming appointments are listed.', { count: upcoming.length })}
                        </p>
                    )}
                </section>
            )}

            {upcoming.length === 0 && past.length === 0 && (
                <p className="rounded-2xl border border-dashed border-edge px-5 py-6 text-base text-muted">
                    {t('No upcoming appointments.')}
                </p>
            )}

            {closed.length > 0 && (
                <section>
                    <Heading className="font-display text-2xl font-bold">{t('Past and cancelled')}</Heading>
                    <ul className="mt-4 space-y-3">
                        {closed.map((item) => (
                            <Row key={item.id} item={item} canReschedule={false} customer={customer} upcoming={false} />
                        ))}
                    </ul>
                </section>
            )}
        </div>
    );
}
