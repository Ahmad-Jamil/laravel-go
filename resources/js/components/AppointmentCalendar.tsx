import { usePage } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';

import { needsOutcome, type AppointmentItem } from '../lib/appointments';
import {
    clock,
    daysIn,
    describeDate,
    isOpen,
    lanesFor,
    localParts,
    move,
    rangeFor,
    rowsFor,
    todayIn,
    weekdayOf,
    type CalendarData,
    type Mode,
} from '../lib/calendar';
import { useTranslate } from '../lib/i18n';
import AppointmentPopup from './AppointmentPopup';
import { Button, inputClass } from './ui';

const modes: Mode[] = ['day', 'week', 'month'];

/**
 * The vendor's booked appointments as a calendar, by day, week or month, in the vendor's timezone.
 * It loads only the days on screen. `refreshKey` changes when the appointments do, so it loads again.
 */
export default function AppointmentCalendar({ timezone, refreshKey }: { timezone: string; refreshKey: string }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const [mode, setMode] = useState<Mode>('day');
    const [date, setDate] = useState<string | null>(null);
    const [data, setData] = useState<CalendarData | null>(null);
    const [failed, setFailed] = useState(false);
    const [selectedId, setSelectedId] = useState<number | null>(null);
    const opener = useRef<HTMLElement | null>(null);

    // Today is worked out in the browser, after the page has loaded, so the server and browser renders agree.
    useEffect(() => setDate(todayIn(timezone)), [timezone]);

    const range = useMemo(() => (date ? rangeFor(mode, date) : null), [mode, date]);

    useEffect(() => {
        if (!range) return;

        const controller = new AbortController();

        fetch(`/vendor/calendar?from=${range.from}&to=${range.to}`, {
            headers: { Accept: 'application/json' },
            signal: controller.signal,
        })
            .then((response) => (response.ok ? response.json() : Promise.reject(new Error(String(response.status)))))
            .then((loaded: CalendarData) => {
                setData(loaded);
                setFailed(false);
            })
            .catch((error: Error) => error.name !== 'AbortError' && setFailed(true));

        return () => controller.abort();
    }, [range, refreshKey]);

    const selected = data?.appointments.find((item) => item.id === selectedId) ?? null;

    if (!date || !range) return <p className="text-base text-muted">{t('Loading...')}</p>;

    const open = (item: AppointmentItem, trigger: HTMLElement) => {
        opener.current = trigger;
        setSelectedId(item.id);
    };

    const close = () => {
        setSelectedId(null);
        // Once the dialog has closed, so the focus lands on the booking and not on the page behind the dialog.
        setTimeout(() => opener.current?.focus());
    };

    const heading =
        mode === 'day'
            ? describeDate(date, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }, locale)
            : mode === 'month'
              ? describeDate(date, { month: 'long', year: 'numeric' }, locale)
              : `${describeDate(range.from, { day: 'numeric', month: 'short' }, locale)} – ${describeDate(range.to, { day: 'numeric', month: 'short', year: 'numeric' }, locale)}`;

    const names = {
        day: [t('Previous day'), t('Next day')],
        week: [t('Previous week'), t('Next week')],
        month: [t('Previous month'), t('Next month')],
    }[mode];

    const today = todayIn(timezone);
    const showDay = (next: string) => {
        setDate(next);
        setMode('day');
        setSelectedId(null);
    };

    return (
        <div>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex flex-wrap items-center gap-2">
                    <Button
                        variant="secondary"
                        size="sm"
                        aria-label={names[0]}
                        onClick={() => setDate(move(mode, date, -1))}
                    >
                        <span aria-hidden="true" className="rtl:rotate-180">
                            ‹
                        </span>
                    </Button>
                    <Button variant="secondary" size="sm" onClick={() => setDate(today)}>
                        {t('Today')}
                    </Button>
                    <Button
                        variant="secondary"
                        size="sm"
                        aria-label={names[1]}
                        onClick={() => setDate(move(mode, date, 1))}
                    >
                        <span aria-hidden="true" className="rtl:rotate-180">
                            ›
                        </span>
                    </Button>
                </div>

                <div
                    role="group"
                    aria-label={t('Calendar view')}
                    className="flex overflow-hidden rounded-lg border border-edge"
                >
                    {modes.map((value) => (
                        <button
                            key={value}
                            type="button"
                            aria-pressed={mode === value}
                            onClick={() => {
                                setMode(value);
                                setSelectedId(null);
                            }}
                            className={`min-h-10 px-4 text-sm font-semibold ${
                                mode === value ? 'bg-lapis text-white' : 'bg-white text-ink hover:bg-paper'
                            }`}
                        >
                            {{ day: t('Day'), week: t('Week'), month: t('Month') }[value]}
                        </button>
                    ))}
                </div>
            </div>

            <div className="mt-4 flex flex-wrap items-end justify-between gap-3">
                <h3 aria-live="polite" className="font-display text-2xl font-bold">
                    {heading}
                </h3>

                <div>
                    <label htmlFor="calendar-date" className="mb-1 block text-sm font-semibold">
                        {t('Go to date')}
                    </label>
                    <input
                        id="calendar-date"
                        type="date"
                        value={date}
                        onChange={(e) => e.target.value && showDayOrKeep(e.target.value)}
                        className={`${inputClass} !w-auto`}
                    />
                </div>
            </div>

            {failed && (
                <p role="alert" className="mt-4 text-base font-semibold text-danger">
                    {t('The calendar could not be loaded. Try again.')}
                </p>
            )}

            <div className="mt-4 overflow-x-auto" aria-busy={!data}>
                {data && mode === 'month' && (
                    <MonthGrid data={data} date={date} range={range} today={today} onPick={showDay} />
                )}
                {data && mode === 'week' && (
                    <TimeGrid
                        data={data}
                        days={daysIn(range.from, range.to)}
                        today={today}
                        onOpen={open}
                        onPick={showDay}
                    />
                )}
                {data && mode === 'day' && <TimeGrid data={data} days={[date]} today={today} onOpen={open} />}
                {!data && !failed && <p className="text-base text-muted">{t('Loading...')}</p>}
            </div>

            {selected && <AppointmentPopup key={selected.id} item={selected} onClose={close} />}
        </div>
    );

    // A date picked from the field keeps the view, and clears an open appointment.
    function showDayOrKeep(next: string) {
        setDate(next);
        setSelectedId(null);
    }
}

/** Booked ones are filled, ones that need an outcome are outlined, and closed ones are quiet. */
function bookingClass(item: AppointmentItem): string {
    if (item.status === 'completed' || item.status === 'no_show') return 'bg-paper text-muted hover:bg-line';
    if (item.status === 'pending') return 'border-2 border-dashed border-lapis bg-white text-lapis hover:bg-paper';
    if (needsOutcome(item)) return 'border-2 border-lapis bg-white text-lapis hover:bg-paper';

    return 'bg-lapis text-white hover:bg-lapis-dark';
}

function statusMark(item: AppointmentItem, t: (text: string) => string): string {
    if (item.status === 'completed') return ` · ${t('Done')}`;
    if (item.status === 'no_show') return ` · ${t('Not shown up')}`;
    if (item.status === 'pending') return ` · ${t('Request')}`;

    return needsOutcome(item) ? ` · ${t('Needs an outcome')}` : '';
}

/** Day and week: a table of time rows, with a column for each day. */
function TimeGrid({
    data,
    days,
    today,
    onOpen,
    onPick,
}: {
    data: CalendarData;
    days: string[];
    today: string;
    onOpen: (item: AppointmentItem, trigger: HTMLElement) => void;
    onPick?: (date: string) => void;
}) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const rows = rowsFor(days, data);
    const step = Math.max(data.slot_minutes, 5);
    const lanes = lanesFor(data.appointments);

    const booked = (date: string, start: number) =>
        data.appointments.filter((item) => {
            const at = localParts(item.starts_at, data.timezone);

            return at.date === date && at.minutes >= start && at.minutes < start + step;
        });

    if (rows.length === 0) {
        return (
            <p className="rounded-2xl border border-dashed border-edge px-5 py-6 text-base text-muted">
                {days.length === 1 && data.days_off.includes(days[0]) ? t('Day off') : t('Closed')}
            </p>
        );
    }

    return (
        <table className={`w-full table-fixed border-collapse text-start ${days.length > 1 ? 'min-w-[44rem]' : ''}`}>
            <caption className="sr-only">{t('Appointments by time')}</caption>
            <thead>
                <tr>
                    <th scope="col" className="w-20 border-b border-line p-2 text-start text-sm text-muted">
                        <span className="sr-only">{t('Time')}</span>
                    </th>
                    {days.map((date) => (
                        <th
                            key={date}
                            scope="col"
                            aria-current={date === today ? 'date' : undefined}
                            className={`border-b border-line p-2 text-start text-sm font-semibold ${
                                date === today ? 'text-lapis' : ''
                            }`}
                        >
                            {onPick ? (
                                <button
                                    type="button"
                                    onClick={() => onPick(date)}
                                    className="min-h-10 text-start hover:underline"
                                >
                                    {describeDate(date, { weekday: 'short', day: 'numeric' }, locale)}
                                </button>
                            ) : (
                                describeDate(date, { weekday: 'long' }, locale)
                            )}
                            {data.days_off.includes(date) && (
                                <span className="block text-xs text-muted">{t('Day off')}</span>
                            )}
                        </th>
                    ))}
                </tr>
            </thead>
            <tbody>
                {rows.map((start) => (
                    <tr key={start}>
                        <th scope="row" className="border-b border-line p-2 text-start text-sm font-normal text-muted">
                            {clock(start)}
                        </th>
                        {days.map((date) => {
                            const items = booked(date, start);
                            const open = isOpen(date, start, data);
                            const across = Math.max(1, ...items.map((item) => lanes.get(item.id)?.lanes ?? 1));

                            return (
                                <td
                                    key={date}
                                    className={`border-b border-s border-line p-1 align-top ${open ? '' : 'bg-paper'}`}
                                >
                                    {items.length > 0 && (
                                        <div
                                            className="grid gap-1"
                                            style={{ gridTemplateColumns: `repeat(${across}, minmax(0, 1fr))` }}
                                        >
                                            {items.map((item) => {
                                                const at = localParts(item.starts_at, data.timezone);
                                                const name = item.name || t('Former customer');
                                                const label = `${clock(at.minutes)}, ${name}${statusMark(item, t)}`;

                                                return (
                                                    <button
                                                        key={item.id}
                                                        type="button"
                                                        aria-label={label}
                                                        onClick={(e) => onOpen(item, e.currentTarget)}
                                                        style={{ gridColumnStart: (lanes.get(item.id)?.lane ?? 0) + 1 }}
                                                        className={`block min-h-10 w-full truncate rounded-lg px-2 py-1.5 text-start text-sm font-semibold ${bookingClass(item)}`}
                                                    >
                                                        {days.length === 1 ? `${clock(at.minutes)} · ${name}` : name}
                                                        {statusMark(item, t)}
                                                    </button>
                                                );
                                            })}
                                        </div>
                                    )}
                                    {items.length === 0 && open && (
                                        <span className="block min-h-10 px-2 py-1.5 text-sm text-muted">
                                            {days.length === 1 ? t('Free') : <span aria-hidden="true">·</span>}
                                            {days.length > 1 && <span className="sr-only">{t('Free')}</span>}
                                        </span>
                                    )}
                                </td>
                            );
                        })}
                    </tr>
                ))}
            </tbody>
        </table>
    );
}

/** Month: a grid of days, each with how many appointments it holds. Picking a day opens it. */
function MonthGrid({
    data,
    date,
    range,
    today,
    onPick,
}: {
    data: CalendarData;
    date: string;
    range: { from: string; to: string };
    today: string;
    onPick: (date: string) => void;
}) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const days = daysIn(range.from, range.to);
    const weeks = Array.from({ length: days.length / 7 }, (_, week) => days.slice(week * 7, week * 7 + 7));

    const counts = new Map<string, number>();
    for (const item of data.appointments) {
        const { date: local } = localParts(item.starts_at, data.timezone);
        counts.set(local, (counts.get(local) ?? 0) + 1);
    }

    return (
        <table className="w-full min-w-[34rem] table-fixed border-collapse">
            <caption className="sr-only">{t('Appointments by day')}</caption>
            <thead>
                <tr>
                    {weeks[0].map((day) => (
                        <th key={day} scope="col" className="border-b border-line p-2 text-start text-sm text-muted">
                            {describeDate(day, { weekday: 'short' }, locale)}
                        </th>
                    ))}
                </tr>
            </thead>
            <tbody>
                {weeks.map((week) => (
                    <tr key={week[0]}>
                        {week.map((day) => {
                            const count = counts.get(day) ?? 0;
                            const inMonth = day.slice(0, 7) === date.slice(0, 7);
                            const off = data.days_off.includes(day) || !data.hours[weekdayOf(day)];

                            return (
                                <td key={day} className="border-b border-s border-line p-1 align-top">
                                    <button
                                        type="button"
                                        onClick={() => onPick(day)}
                                        aria-current={day === today ? 'date' : undefined}
                                        aria-label={`${describeDate(day, { weekday: 'long', day: 'numeric', month: 'long' }, locale)}, ${t(':count booked', { count })}`}
                                        className={`block min-h-20 w-full rounded-lg p-2 text-start hover:bg-paper ${
                                            inMonth ? '' : 'text-muted'
                                        } ${off ? 'bg-paper' : ''} ${day === today ? 'ring-2 ring-lapis' : ''}`}
                                    >
                                        <span className="block text-base font-semibold">{Number(day.slice(8))}</span>
                                        {count > 0 && (
                                            <span
                                                aria-hidden="true"
                                                className="mt-1 inline-block rounded-full bg-lapis px-2 text-sm font-bold text-white"
                                            >
                                                {count}
                                            </span>
                                        )}
                                    </button>
                                </td>
                            );
                        })}
                    </tr>
                ))}
            </tbody>
        </table>
    );
}
