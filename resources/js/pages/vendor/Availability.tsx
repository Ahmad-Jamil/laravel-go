import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, Field, FormSection, inputClass, Notice, Sheet, Wide } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';

type Interval = { opens_at: string; closes_at: string };
type Day = { weekday: number; enabled: boolean; intervals: Interval[] };

/** How many intervals one weekday can have. Keep in step with availability.MaxIntervals. */
const maxIntervals = 4;

type DayOff = { id: number; date: string; reason: string | null };

type TimeOff = { id: number; date: string; from_time: string; until_time: string; reason: string | null };

type AvailabilityProps = {
    availability: { timezone: string; slot_minutes: number; hours: Day[] };
    days_off: DayOff[];
    time_off: TimeOff[];
};

// Monday first, as most calendars show the week. Weekday 0 is Sunday.
const weekOrder = [1, 2, 3, 4, 5, 6, 0];
const templateDay = 1;
const weekdayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
const slotLengths = Array.from({ length: 22 }, (_, i) => 15 + i * 5);

function timezones(current: string): string[] {
    const names = typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : [];

    return current && !names.includes(current) ? [current, ...names] : names;
}

export default function Availability({ availability, days_off, time_off }: AvailabilityProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    const form = useForm({
        timezone: availability.timezone || Intl.DateTimeFormat().resolvedOptions().timeZone,
        slot_minutes: availability.slot_minutes,
        hours: availability.hours,
    });
    const dayOff = useForm({ date: '', reason: '' });
    const away = useForm({ date: '', from_time: '', until_time: '', reason: '' });

    const setDay = (weekday: number, change: Partial<Day>) =>
        form.setData(
            'hours',
            form.data.hours.map((day) => (day.weekday === weekday ? { ...day, ...change } : day)),
        );

    // Monday is the template: its intervals are copied to every ticked day. Editing any other day changes only that day.
    const setIntervals = (weekday: number, intervals: Interval[]) =>
        form.setData(
            'hours',
            form.data.hours.map((day) =>
                day.weekday === weekday || (weekday === templateDay && day.enabled)
                    ? { ...day, intervals: intervals.map((interval) => ({ ...interval })) }
                    : day,
            ),
        );

    const dayOf = (weekday: number) => form.data.hours.find((d) => d.weekday === weekday)!;

    const changeInterval = (weekday: number, position: number, change: Partial<Interval>) =>
        setIntervals(
            weekday,
            dayOf(weekday).intervals.map((interval, i) => (i === position ? { ...interval, ...change } : interval)),
        );

    const addInterval = (weekday: number) => {
        const { intervals } = dayOf(weekday);
        const last = intervals[intervals.length - 1];
        const opens = last.closes_at < '22:00' ? last.closes_at : '22:00';
        const closes =
            opens < '23:00' ? `${String(Number(opens.slice(0, 2)) + 1).padStart(2, '0')}:${opens.slice(3)}` : '23:59';
        setIntervals(weekday, [...intervals, { opens_at: opens, closes_at: closes }]);
    };

    const removeInterval = (weekday: number, position: number) =>
        setIntervals(
            weekday,
            dayOf(weekday).intervals.filter((_, i) => i !== position),
        );

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        // A day off is sent without intervals, so what was typed in it is not kept.
        form.transform((data) => ({
            ...data,
            hours: data.hours.map((day) => (day.enabled ? day : { ...day, intervals: [] })),
        }));
        form.put('/vendor/availability', { preserveScroll: true });
    };

    const addDayOff = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        dayOff.post('/vendor/days-off', { preserveScroll: true, onSuccess: () => dayOff.reset() });
    };

    const addTimeOff = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        away.post('/vendor/time-off', { preserveScroll: true, onSuccess: () => away.reset() });
    };

    return (
        <AppLayout width="form">
            <Head title={t('Availability')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Availability')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8">
                <form onSubmit={submit}>
                    <FormSection title={t('Time and slots')} description={t('Customers book one slot at a time.')}>
                        <Field label={t('Timezone')} htmlFor="timezone" error={form.errors.timezone}>
                            <select
                                id="timezone"
                                value={form.data.timezone}
                                onChange={(e) => form.setData('timezone', e.target.value)}
                                className={inputClass}
                            >
                                {timezones(form.data.timezone).map((name) => (
                                    <option key={name} value={name}>
                                        {name}
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field
                            label={t('Appointment length')}
                            htmlFor="slot_minutes"
                            error={form.errors.slot_minutes}
                            hint={t(
                                'Without services, every appointment lasts this long. With services, each lasts as long as its service, and this is how often a time can start.',
                            )}
                        >
                            <select
                                id="slot_minutes"
                                value={form.data.slot_minutes}
                                onChange={(e) => form.setData('slot_minutes', Number(e.target.value))}
                                className={inputClass}
                            >
                                {slotLengths.map((minutes) => (
                                    <option key={minutes} value={minutes}>
                                        {t(':minutes minutes', { minutes })}
                                    </option>
                                ))}
                            </select>
                        </Field>
                    </FormSection>

                    <FormSection
                        title={t('Working hours')}
                        description={t(
                            'Days left unticked are days off every week. Hours set on Monday are applied to every ticked day; change any other day to override just that day.',
                        )}
                    >
                        <Wide>
                            {form.errors.hours && (
                                <p role="alert" className="mb-3 text-sm font-semibold text-danger">
                                    {form.errors.hours}
                                </p>
                            )}
                            <ul className="space-y-3">
                                {weekOrder.map((weekday) => {
                                    const day = form.data.hours.find((d) => d.weekday === weekday)!;
                                    const index = form.data.hours.indexOf(day);
                                    const error = form.errors[`hours.${index}.intervals` as keyof typeof form.errors];
                                    const name = t(weekdayNames[weekday]);

                                    return (
                                        <li key={weekday} className="flex flex-wrap items-start gap-3">
                                            <label className="flex min-h-10 w-40 items-center gap-3 text-base">
                                                <input
                                                    type="checkbox"
                                                    checked={day.enabled}
                                                    onChange={(e) => setDay(weekday, { enabled: e.target.checked })}
                                                    className="size-5 accent-lapis"
                                                />
                                                {name}
                                            </label>

                                            <div className="space-y-2">
                                                {day.intervals.map((interval, position) => {
                                                    const problem =
                                                        form.errors[
                                                            `hours.${index}.intervals.${position}.opens_at` as keyof typeof form.errors
                                                        ] ??
                                                        form.errors[
                                                            `hours.${index}.intervals.${position}.closes_at` as keyof typeof form.errors
                                                        ];

                                                    return (
                                                        <div key={position}>
                                                            <div className="flex flex-wrap items-center gap-3">
                                                                <input
                                                                    type="time"
                                                                    aria-label={t(':day opens at', { day: name })}
                                                                    value={interval.opens_at}
                                                                    disabled={!day.enabled}
                                                                    onChange={(e) =>
                                                                        changeInterval(weekday, position, {
                                                                            opens_at: e.target.value,
                                                                        })
                                                                    }
                                                                    className={`${inputClass} !w-32`}
                                                                    dir="ltr"
                                                                />
                                                                <span aria-hidden>–</span>
                                                                <input
                                                                    type="time"
                                                                    aria-label={t(':day closes at', { day: name })}
                                                                    value={interval.closes_at}
                                                                    disabled={!day.enabled}
                                                                    onChange={(e) =>
                                                                        changeInterval(weekday, position, {
                                                                            closes_at: e.target.value,
                                                                        })
                                                                    }
                                                                    className={`${inputClass} !w-32`}
                                                                    dir="ltr"
                                                                />
                                                                {day.enabled && day.intervals.length > 1 && (
                                                                    <Button
                                                                        variant="secondary"
                                                                        size="sm"
                                                                        onClick={() =>
                                                                            removeInterval(weekday, position)
                                                                        }
                                                                    >
                                                                        {t('Remove')}
                                                                        <span className="sr-only"> {name}</span>
                                                                    </Button>
                                                                )}
                                                            </div>
                                                            {problem && (
                                                                <p
                                                                    role="alert"
                                                                    className="text-sm font-semibold text-danger"
                                                                >
                                                                    {problem}
                                                                </p>
                                                            )}
                                                        </div>
                                                    );
                                                })}

                                                {day.enabled && day.intervals.length < maxIntervals && (
                                                    <Button
                                                        variant="secondary"
                                                        size="sm"
                                                        onClick={() => addInterval(weekday)}
                                                    >
                                                        {t('Add another interval')}
                                                        <span className="sr-only"> {name}</span>
                                                    </Button>
                                                )}

                                                {error && (
                                                    <p role="alert" className="text-sm font-semibold text-danger">
                                                        {error}
                                                    </p>
                                                )}
                                            </div>
                                        </li>
                                    );
                                })}
                            </ul>
                        </Wide>
                    </FormSection>

                    <div className="flex flex-wrap gap-3 border-t border-line pt-8">
                        <Button type="submit" disabled={form.processing} className="flex-1">
                            {form.processing ? t('Saving...') : t('Save availability')}
                        </Button>
                        <Link href="/vendor" className={buttonClass('secondary')}>
                            {t('Back to vendor')}
                        </Link>
                    </div>
                </form>
            </Sheet>

            <Sheet className="mt-8">
                <FormSection title={t('Days off')} description={t('Days when nobody can book you, such as holidays.')}>
                    <Wide>
                        <form onSubmit={addDayOff} className="flex flex-wrap items-start gap-3">
                            <Field label={t('Date')} htmlFor="day-off-date" error={dayOff.errors.date}>
                                <input
                                    id="day-off-date"
                                    type="date"
                                    value={dayOff.data.date}
                                    onChange={(e) => dayOff.setData('date', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>
                            <Field label={t('Reason (optional)')} htmlFor="day-off-reason" error={dayOff.errors.reason}>
                                <input
                                    id="day-off-reason"
                                    value={dayOff.data.reason}
                                    onChange={(e) => dayOff.setData('reason', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>
                            <Button type="submit" disabled={dayOff.processing} className="mt-7">
                                {t('Add day off')}
                            </Button>
                        </form>

                        {days_off.length > 0 && (
                            <ul className="mt-6 divide-y divide-line rounded-lg border border-line">
                                {days_off.map((item) => (
                                    <li key={item.id} className="flex items-center justify-between gap-3 px-4 py-2">
                                        <span className="text-base">
                                            <span dir="ltr">{item.date}</span>
                                            {item.reason && <span className="text-muted"> · {item.reason}</span>}
                                        </span>
                                        <Button
                                            variant="secondary"
                                            size="sm"
                                            onClick={() =>
                                                router.delete(`/vendor/days-off/${item.id}`, { preserveScroll: true })
                                            }
                                        >
                                            {t('Remove')}
                                        </Button>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Wide>
                </FormSection>
            </Sheet>

            <Sheet className="mt-8">
                <FormSection
                    title={t('Time off')}
                    description={t('Part of a day when nobody can book you, such as an errand.')}
                >
                    <Wide>
                        <form onSubmit={addTimeOff} className="flex flex-wrap items-start gap-3">
                            <Field label={t('Date')} htmlFor="time-off-date" error={away.errors.date}>
                                <input
                                    id="time-off-date"
                                    type="date"
                                    value={away.data.date}
                                    onChange={(e) => away.setData('date', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>
                            <Field label={t('From')} htmlFor="time-off-from" error={away.errors.from_time}>
                                <input
                                    id="time-off-from"
                                    type="time"
                                    value={away.data.from_time}
                                    onChange={(e) => away.setData('from_time', e.target.value)}
                                    className={`${inputClass} !w-32`}
                                    dir="ltr"
                                />
                            </Field>
                            <Field label={t('Until')} htmlFor="time-off-until" error={away.errors.until_time}>
                                <input
                                    id="time-off-until"
                                    type="time"
                                    value={away.data.until_time}
                                    onChange={(e) => away.setData('until_time', e.target.value)}
                                    className={`${inputClass} !w-32`}
                                    dir="ltr"
                                />
                            </Field>
                            <Field label={t('Reason (optional)')} htmlFor="time-off-reason" error={away.errors.reason}>
                                <input
                                    id="time-off-reason"
                                    value={away.data.reason}
                                    onChange={(e) => away.setData('reason', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>
                            <Button type="submit" disabled={away.processing} className="mt-7">
                                {t('Add time off')}
                            </Button>
                        </form>

                        {time_off.length > 0 && (
                            <ul className="mt-6 divide-y divide-line rounded-lg border border-line">
                                {time_off.map((item) => (
                                    <li key={item.id} className="flex items-center justify-between gap-3 px-4 py-2">
                                        <span className="text-base">
                                            <span dir="ltr">
                                                {item.date} {item.from_time}–{item.until_time}
                                            </span>
                                            {item.reason && <span className="text-muted"> · {item.reason}</span>}
                                        </span>
                                        <Button
                                            variant="secondary"
                                            size="sm"
                                            onClick={() =>
                                                router.delete(`/vendor/time-off/${item.id}`, { preserveScroll: true })
                                            }
                                        >
                                            {t('Remove')}
                                            <span className="sr-only">
                                                {' '}
                                                {item.date} {item.from_time}
                                            </span>
                                        </Button>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Wide>
                </FormSection>
            </Sheet>
        </AppLayout>
    );
}
