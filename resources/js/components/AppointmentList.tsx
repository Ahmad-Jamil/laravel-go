import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { formatMoment } from '../lib/appointments';
import type { AppointmentItem } from '../lib/appointments';
import { useTranslate } from '../lib/i18n';
import SlotPicker from './SlotPicker';
import { Button, ConfirmDialog, Sheet } from './ui';

function Reschedule({ item, onDone }: { item: AppointmentItem; onDone: () => void }) {
    const t = useTranslate();
    const form = useForm({ starts_at: '' });

    return (
        <form
            className="mt-4 border-t border-line pt-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.put(`/appointments/${item.id}`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <SlotPicker
                vendorId={item.vendor_id}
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

function Row({ item, canReschedule, upcoming }: { item: AppointmentItem; canReschedule: boolean; upcoming: boolean }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const [moving, setMoving] = useState(false);
    const [confirming, setConfirming] = useState(false);
    const [processing, setProcessing] = useState(false);

    const cancelledLabel =
        item.cancelled_by === 'vendor'
            ? t('Cancelled by the vendor')
            : item.cancelled_by === 'user'
              ? t('Cancelled by the customer')
              : t('Cancelled');

    return (
        <li className="rounded-xl border border-line bg-white p-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                    <p className="text-lg font-semibold">{item.name}</p>
                    <p className="text-base">{formatMoment(item.starts_at, item.timezone, locale)}</p>
                    {item.note && <p className="mt-1 text-base text-muted">{item.note}</p>}
                    {item.status === 'cancelled' && (
                        <p className="mt-1 text-base font-semibold text-danger">{cancelledLabel}</p>
                    )}
                </div>

                {upcoming && (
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

            {moving && <Reschedule item={item} onDone={() => setMoving(false)} />}

            <ConfirmDialog
                open={confirming}
                title={t('Cancel this appointment?')}
                description={t('The time becomes free for other customers.')}
                confirmLabel={t('Cancel appointment')}
                processing={processing}
                onCancel={() => setConfirming(false)}
                onConfirm={() => {
                    setProcessing(true);
                    router.delete(`/appointments/${item.id}`, {
                        preserveScroll: true,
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
    canReschedule,
    nested = false,
}: {
    upcoming: AppointmentItem[];
    past: AppointmentItem[];
    canReschedule: boolean;
    /** Headings sit one level lower when the list is inside a titled section. */
    nested?: boolean;
}) {
    const t = useTranslate();
    const Heading = nested ? 'h3' : 'h2';

    return (
        <div className="space-y-10">
            <section>
                <Heading className="font-display text-2xl font-bold">{t('Upcoming')}</Heading>
                {upcoming.length === 0 ? (
                    <Sheet className="mt-4 !p-6">
                        <p className="text-base text-muted">{t('No upcoming appointments.')}</p>
                    </Sheet>
                ) : (
                    <ul className="mt-4 space-y-3">
                        {upcoming.map((item) => (
                            <Row key={item.id} item={item} canReschedule={canReschedule} upcoming />
                        ))}
                    </ul>
                )}
            </section>

            {past.length > 0 && (
                <section>
                    <Heading className="font-display text-2xl font-bold">{t('Past and cancelled')}</Heading>
                    <ul className="mt-4 space-y-3">
                        {past.map((item) => (
                            <Row key={item.id} item={item} canReschedule={false} upcoming={false} />
                        ))}
                    </ul>
                </section>
            )}
        </div>
    );
}
