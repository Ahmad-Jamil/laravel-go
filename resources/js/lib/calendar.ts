import type { AppointmentItem } from './appointments';

export type Mode = 'day' | 'week' | 'month';

export type CalendarData = {
    timezone: string;
    slot_minutes: number;
    /** Opening hours by weekday, 0 is Sunday. A weekday without an entry is a weekly day off. */
    hours: Record<string, { opens_at: string; closes_at: string }>;
    days_off: string[];
    appointments: AppointmentItem[];
};

// Days are plain 'YYYY-MM-DD' strings, the vendor's local dates. The arithmetic below
// runs on UTC midnights, so the browser's own timezone never shifts a day.
const day = 86_400_000;
const parse = (date: string) => new Date(`${date}T00:00:00Z`);
const format = (moment: Date) => moment.toISOString().slice(0, 10);

export const addDays = (date: string, days: number) => format(new Date(parse(date).getTime() + days * day));

export function addMonths(date: string, months: number): string {
    const moment = parse(date);
    const dayOfMonth = moment.getUTCDate();

    moment.setUTCDate(1);
    moment.setUTCMonth(moment.getUTCMonth() + months);

    const lastDay = new Date(Date.UTC(moment.getUTCFullYear(), moment.getUTCMonth() + 1, 0)).getUTCDate();
    moment.setUTCDate(Math.min(dayOfMonth, lastDay));

    return format(moment);
}

/** 0 is Sunday, as in the server's working hours. */
export const weekdayOf = (date: string) => parse(date).getUTCDay();

/** Weeks run from Monday. */
export const startOfWeek = (date: string) => addDays(date, -((weekdayOf(date) + 6) % 7));

export const todayIn = (timezone: string) =>
    new Intl.DateTimeFormat('en-CA', { timeZone: timezone }).format(new Date());

/** The first and last day the data of a view has to cover. A month also covers the days of its first and last weeks. */
export function rangeFor(mode: Mode, date: string): { from: string; to: string } {
    if (mode === 'day') return { from: date, to: date };

    if (mode === 'week') {
        const from = startOfWeek(date);

        return { from, to: addDays(from, 6) };
    }

    const first = `${date.slice(0, 8)}01`;
    const last = addDays(addMonths(first, 1), -1);

    return { from: startOfWeek(first), to: addDays(startOfWeek(last), 6) };
}

export function daysIn(from: string, to: string): string[] {
    const days: string[] = [];

    for (let current = from; current <= to; current = addDays(current, 1)) days.push(current);

    return days;
}

export function move(mode: Mode, date: string, direction: 1 | -1): string {
    if (mode === 'day') return addDays(date, direction);
    if (mode === 'week') return addDays(date, 7 * direction);

    return addMonths(date, direction);
}

/** The vendor's local date and minutes since midnight of an instant. */
export function localParts(iso: string, timezone: string): { date: string; minutes: number } {
    const parts = Object.fromEntries(
        new Intl.DateTimeFormat('en-CA', {
            timeZone: timezone,
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            hourCycle: 'h23',
        })
            .formatToParts(new Date(iso))
            .map((part) => [part.type, part.value]),
    );

    return {
        date: `${parts.year}-${parts.month}-${parts.day}`,
        minutes: Number(parts.hour) * 60 + Number(parts.minute),
    };
}

export const minutesOf = (time: string) => Number(time.slice(0, 2)) * 60 + Number(time.slice(3, 5));

export const clock = (minutes: number) =>
    `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;

/** Part of a local date, such as its weekday or month, written in the reader's language. */
export function describeDate(date: string, options: Intl.DateTimeFormatOptions, locale: string): string {
    return new Intl.DateTimeFormat(locale, { ...options, timeZone: 'UTC' }).format(parse(date));
}

/** The time rows of a grid: from the earliest opening to the latest closing of the days shown, widened to include every appointment. */
export function rowsFor(days: string[], data: CalendarData): number[] {
    const step = Math.max(data.slot_minutes, 5);
    const starts: number[] = [];
    const ends: number[] = [];

    for (const date of days) {
        const hours = data.hours[weekdayOf(date)];

        if (hours && !data.days_off.includes(date)) {
            starts.push(minutesOf(hours.opens_at));
            ends.push(minutesOf(hours.closes_at));
        }
    }

    for (const item of data.appointments) {
        const { date, minutes } = localParts(item.starts_at, data.timezone);

        if (days.includes(date)) {
            starts.push(minutes);
            ends.push(minutes + step);
        }
    }

    if (starts.length === 0) return [];

    const first = Math.min(...starts);
    const rows: number[] = [];

    for (let minutes = first; minutes < Math.max(...ends); minutes += step) rows.push(minutes);

    return rows;
}

/** Whether the vendor takes bookings at this time of this date. */
export function isOpen(date: string, minutes: number, data: CalendarData): boolean {
    const hours = data.hours[weekdayOf(date)];

    return (
        !!hours &&
        !data.days_off.includes(date) &&
        minutes >= minutesOf(hours.opens_at) &&
        minutes < minutesOf(hours.closes_at)
    );
}

/** Where an appointment sits across: its lane, from 0, out of the lanes of the appointments it overlaps. */
export type Lane = { lane: number; lanes: number };

/**
 * Lays out appointments that overlap side by side, for a vendor who takes several at the same time. Each one
 * takes the lowest lane that is free from its start, and every appointment of a group that overlaps, directly
 * or through others, shares that group's number of lanes, so the lanes line up from row to row.
 */
export function lanesFor(items: AppointmentItem[]): Map<number, Lane> {
    const byStart = [...items].sort(
        (a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at) || Date.parse(a.ends_at) - Date.parse(b.ends_at),
    );
    const layout = new Map<number, Lane>();
    let group: AppointmentItem[] = [];
    let laneEnds: number[] = [];
    let groupEnd = -Infinity;

    const close = () => {
        for (const item of group) layout.get(item.id)!.lanes = laneEnds.length;
        group = [];
        laneEnds = [];
    };

    for (const item of byStart) {
        const start = Date.parse(item.starts_at);
        const end = Date.parse(item.ends_at);

        if (start >= groupEnd) close();

        let lane = laneEnds.findIndex((laneEnd) => laneEnd <= start);
        if (lane === -1) lane = laneEnds.push(end) - 1;
        else laneEnds[lane] = end;

        layout.set(item.id, { lane, lanes: 0 });
        group.push(item);
        groupEnd = group.length === 1 ? end : Math.max(groupEnd, end);
    }
    close();

    return layout;
}
