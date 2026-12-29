import { usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import { formatTime, localEquivalent, zoneName } from '../lib/appointments';
import { useTranslate } from '../lib/i18n';
import { inputClass } from './ui';

const horizonDays = 60;

function localDate(offsetDays: number, timezone: string): string {
    const moment = new Date(Date.now() + offsetDays * 86_400_000);

    return new Intl.DateTimeFormat('en-CA', { timeZone: timezone }).format(moment);
}

/** Picks a day, lists the vendor's free slots for it and reports the chosen start time. */
export default function SlotPicker({
    vendorId,
    slotsUrl = `/vendors/${vendorId}/slots`,
    serviceId = null,
    appointmentId = null,
    timezone,
    value,
    onChange,
    whenEmpty,
}: {
    vendorId: number;
    /** What to offer under "No free times on this day.", given the day. */
    whenEmpty?: (day: string) => ReactNode;
    /** What the slots are for, when the vendor offers services: it sets how long they are. Remount the picker when it changes. */
    serviceId?: number | null;
    /** An appointment of the user's that is being moved. It keeps its length and does not block its own new time. */
    appointmentId?: number | null;
    /** Where the free slots of a day come from. A vendor books its own slots from a different address. */
    slotsUrl?: string;
    timezone: string;
    value: string;
    onChange: (startsAt: string) => void;
}) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const [day, setDay] = useState('');
    const [slots, setSlots] = useState<string[] | null>(null);

    useEffect(() => {
        if (!day) {
            return;
        }

        const controller = new AbortController();

        const query = new URLSearchParams({ date: day });
        if (serviceId !== null) query.set('service_id', String(serviceId));
        if (appointmentId !== null) query.set('appointment_id', String(appointmentId));

        fetch(`${slotsUrl}?${query}`, {
            headers: { Accept: 'application/json' },
            signal: controller.signal,
        })
            .then((response) => (response.ok ? response.json() : { slots: [] }))
            .then((data: { slots: string[] }) => setSlots(data.slots))
            .catch(() => undefined);

        return () => controller.abort();
    }, [day, slotsUrl, serviceId, appointmentId]);

    const pickDay = (next: string) => {
        setSlots(null);
        setDay(next);
        onChange('');
    };

    return (
        <div>
            <label htmlFor={`day-${vendorId}`} className="mb-1.5 block text-sm font-semibold">
                {t('Day')}
            </label>
            <input
                id={`day-${vendorId}`}
                type="date"
                value={day}
                min={localDate(0, timezone)}
                max={localDate(horizonDays, timezone)}
                onChange={(e) => pickDay(e.target.value)}
                className={`${inputClass} sm:max-w-56`}
            />

            {day && slots === null && <p className="mt-3 text-base text-muted">{t('Loading...')}</p>}

            {slots !== null && slots.length === 0 && (
                <div className="mt-3">
                    <p className="text-base text-muted">{t('No free times on this day.')}</p>
                    {whenEmpty?.(day)}
                </div>
            )}

            {slots !== null && slots.length > 0 && (
                <ul className="mt-3 flex flex-wrap gap-2" aria-label={t('Free times')}>
                    {slots.map((slot) => (
                        <li key={slot}>
                            <button
                                type="button"
                                aria-pressed={value === slot}
                                onClick={() => onChange(slot)}
                                className={`min-h-10 rounded-lg border px-4 text-base font-semibold ${
                                    value === slot
                                        ? 'border-lapis bg-lapis text-white'
                                        : 'border-edge bg-white text-ink hover:bg-paper'
                                }`}
                            >
                                {formatTime(slot, timezone, locale)}
                            </button>
                        </li>
                    ))}
                </ul>
            )}

            {slots !== null && slots.length > 0 && (
                <p className="mt-2 text-sm text-muted">
                    {t('Times are in :zone.', { zone: zoneName(slots[0], timezone, locale) })}
                    {value && localEquivalent(value, timezone, locale) && (
                        <> {t('Your time: :time', { time: localEquivalent(value, timezone, locale)! })}</>
                    )}
                </p>
            )}
        </div>
    );
}
