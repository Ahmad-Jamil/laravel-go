import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, Field, FormSection, inputClass, Notice, Sheet, Wide } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';

type Day = { weekday: number; enabled: boolean; opens_at: string; closes_at: string };

type DayOff = { id: number; date: string; reason: string | null };

type AvailabilityProps = {
    availability: { timezone: string; slot_minutes: number; hours: Day[] };
    days_off: DayOff[];
};

// Monday first, as most calendars show the week. Weekday 0 is Sunday.
const weekOrder = [1, 2, 3, 4, 5, 6, 0];
const weekdayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
const slotLengths = Array.from({ length: 22 }, (_, i) => 15 + i * 5);

function timezones(current: string): string[] {
    const names = typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : [];

    return current && !names.includes(current) ? [current, ...names] : names;
}

export default function Availability({ availability, days_off }: AvailabilityProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    const form = useForm({
        timezone: availability.timezone || Intl.DateTimeFormat().resolvedOptions().timeZone,
        slot_minutes: availability.slot_minutes,
        hours: availability.hours,
    });
    const dayOff = useForm({ date: '', reason: '' });

    const setDay = (weekday: number, change: Partial<Day>) =>
        form.setData(
            'hours',
            form.data.hours.map((day) => (day.weekday === weekday ? { ...day, ...change } : day)),
        );

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.put('/vendor/availability', { preserveScroll: true });
    };

    const addDayOff = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        dayOff.post('/vendor/days-off', { preserveScroll: true, onSuccess: () => dayOff.reset() });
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

                        <Field label={t('Appointment length')} htmlFor="slot_minutes" error={form.errors.slot_minutes}>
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
                        description={t('Days left unticked are days off every week.')}
                    >
                        <Wide>
                            <ul className="space-y-3">
                                {weekOrder.map((weekday) => {
                                    const day = form.data.hours.find((d) => d.weekday === weekday)!;
                                    const index = form.data.hours.indexOf(day);
                                    const error =
                                        form.errors[`hours.${index}.opens_at` as keyof typeof form.errors] ??
                                        form.errors[`hours.${index}.closes_at` as keyof typeof form.errors];

                                    return (
                                        <li key={weekday} className="flex flex-wrap items-center gap-3">
                                            <label className="flex min-h-10 w-40 items-center gap-3 text-base">
                                                <input
                                                    type="checkbox"
                                                    checked={day.enabled}
                                                    onChange={(e) => setDay(weekday, { enabled: e.target.checked })}
                                                    className="size-5 accent-lapis"
                                                />
                                                {t(weekdayNames[weekday])}
                                            </label>

                                            <input
                                                type="time"
                                                aria-label={t('Opens at')}
                                                value={day.opens_at}
                                                disabled={!day.enabled}
                                                onChange={(e) => setDay(weekday, { opens_at: e.target.value })}
                                                className={`${inputClass} !w-32`}
                                                dir="ltr"
                                            />
                                            <span aria-hidden>–</span>
                                            <input
                                                type="time"
                                                aria-label={t('Closes at')}
                                                value={day.closes_at}
                                                disabled={!day.enabled}
                                                onChange={(e) => setDay(weekday, { closes_at: e.target.value })}
                                                className={`${inputClass} !w-32`}
                                                dir="ltr"
                                            />

                                            {error && (
                                                <p role="alert" className="w-full text-sm font-semibold text-danger">
                                                    {error}
                                                </p>
                                            )}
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
        </AppLayout>
    );
}
