import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { closeAppointment, keepView, needsOutcome, NO_SHOW_LIMIT, NO_SHOW_WARNING } from '../lib/appointments';
import type { AppointmentItem } from '../lib/appointments';
import { useTranslate } from '../lib/i18n';
import { Details, RequestAnswer, Reschedule } from './AppointmentList';
import AppointmentHistory from './AppointmentHistory';
import { Button, buttonClass } from './ui';

/**
 * An appointment's details and actions in a modal, opened from the calendar.
 * Built on the native dialog, so focus stays inside, Escape closes it and focus goes back to where it was opened.
 * Cancelling asks for confirmation in the same dialog, so only one is ever open.
 */
export default function AppointmentPopup({ item, onClose }: { item: AppointmentItem; onClose: () => void }) {
    const t = useTranslate();
    const { url } = usePage();
    const dialog = useRef<HTMLDialogElement>(null);
    const [moving, setMoving] = useState(false);
    const [confirming, setConfirming] = useState(false);
    const [absent, setAbsent] = useState(false);
    const [processing, setProcessing] = useState(false);

    useEffect(() => {
        const element = dialog.current;
        if (element && !element.open) element.showModal();

        return () => element?.close();
    }, []);

    const upcoming = item.status === 'booked' && new Date(item.starts_at) > new Date();
    const minutes = Math.round((new Date(item.ends_at).getTime() - new Date(item.starts_at).getTime()) / 60000);

    return (
        <dialog
            ref={dialog}
            aria-labelledby="appointment-popup-title"
            onCancel={(e) => {
                e.preventDefault();
                if (confirming || absent) {
                    setConfirming(false);
                    setAbsent(false);
                } else onClose();
            }}
            onClick={(e) => e.target === dialog.current && !confirming && !absent && onClose()}
            className="m-0 mt-auto max-h-[90dvh] w-full max-w-none overflow-y-auto rounded-t-2xl border border-line bg-white p-6 text-ink shadow-xl backdrop:bg-ink/40 sm:m-auto sm:max-w-lg sm:rounded-2xl sm:p-8"
        >
            {absent ? (
                <>
                    <h2 id="appointment-popup-title" className="font-display text-xl font-bold">
                        {t('Mark as not shown up?')}
                    </h2>
                    <p className="mt-2 text-base text-muted">{t(NO_SHOW_WARNING, { count: NO_SHOW_LIMIT })}</p>
                    <div className="mt-8 flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                        <Button variant="secondary" onClick={() => setAbsent(false)} disabled={processing}>
                            {t('Go back')}
                        </Button>
                        <Button
                            variant="danger"
                            disabled={processing}
                            onClick={() => {
                                setProcessing(true);
                                closeAppointment(item, 'no_show', url, {
                                    onSuccess: onClose,
                                    onFinish: () => setProcessing(false),
                                });
                            }}
                        >
                            {t('Not shown up')}
                        </Button>
                    </div>
                </>
            ) : confirming ? (
                <>
                    <h2 id="appointment-popup-title" className="font-display text-xl font-bold">
                        {t('Cancel this appointment?')}
                    </h2>
                    <p className="mt-2 text-base text-muted">{t('The time becomes free for other customers.')}</p>
                    <div className="mt-8 flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                        <Button variant="secondary" onClick={() => setConfirming(false)} disabled={processing}>
                            {t('Keep it')}
                        </Button>
                        <Button
                            variant="danger"
                            disabled={processing}
                            onClick={() => {
                                setProcessing(true);
                                router.delete(keepView(`/appointments/${item.id}`, url), {
                                    preserveScroll: true,
                                    preserveState: true,
                                    onSuccess: onClose,
                                    onFinish: () => setProcessing(false),
                                });
                            }}
                        >
                            {t('Cancel appointment')}
                        </Button>
                    </div>
                </>
            ) : (
                <>
                    <div className="flex items-start justify-between gap-3">
                        <h2 id="appointment-popup-title" className="font-display text-2xl font-bold">
                            {t('Appointment')}
                        </h2>
                        <Button variant="secondary" size="sm" onClick={onClose}>
                            {t('Close')}
                        </Button>
                    </div>

                    <div className="mt-4">
                        <Details item={item} />
                        <p className="mt-1 text-base text-muted">
                            {t('Duration')}: {t(':minutes minutes', { minutes })}
                        </p>
                    </div>

                    {item.status === 'pending' && new Date(item.starts_at) > new Date() && (
                        <div className="mt-6">
                            <RequestAnswer item={item} onDone={onClose} />
                        </div>
                    )}

                    {upcoming && (
                        <div className="mt-6 flex flex-wrap gap-2">
                            <Button variant="secondary" size="sm" onClick={() => setMoving(!moving)}>
                                {t('Change time')}
                            </Button>
                            <Button variant="danger" size="sm" onClick={() => setConfirming(true)}>
                                {t('Cancel appointment')}
                            </Button>
                        </div>
                    )}

                    {item.can_rate && (
                        <div className="mt-6">
                            <Link href={`/appointments/${item.id}/rating`} className={buttonClass('secondary', 'sm')}>
                                {t('Rate customer')}
                            </Link>
                        </div>
                    )}

                    {needsOutcome(item) && (
                        <div className="mt-6 flex flex-wrap gap-2">
                            <Button
                                variant="secondary"
                                size="sm"
                                disabled={processing}
                                onClick={() => {
                                    setProcessing(true);
                                    closeAppointment(item, 'completed', url, {
                                        onSuccess: onClose,
                                        onFinish: () => setProcessing(false),
                                    });
                                }}
                            >
                                {t('Done')}
                            </Button>
                            <Button variant="danger" size="sm" onClick={() => setAbsent(true)}>
                                {t('Not shown up')}
                            </Button>
                        </div>
                    )}

                    {moving && <Reschedule item={item} onDone={() => setMoving(false)} onMoved={onClose} />}

                    <AppointmentHistory appointmentId={item.id} timezone={item.timezone} />
                </>
            )}
        </dialog>
    );
}
