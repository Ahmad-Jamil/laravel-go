import { useTranslate } from '../lib/i18n';

export type Stats = {
    booked: number;
    completed: number;
    cancelled: number;
    no_show: number;
    no_show_rate: number;
    cancelled_by_customer: number;
    cancelled_by_vendor: number;
    by_weekday: number[];
    by_hour: number[];
};

// Monday first, to match the stats.
const weekdayNames = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

function Tile({ label, value, hint }: { label: string; value: string | number; hint?: string }) {
    return (
        <div className="rounded-2xl border border-edge bg-white p-5">
            <dt className="text-sm font-semibold text-muted">{label}</dt>
            <dd className="mt-1">
                <span className="font-display text-4xl font-bold text-ink">{value}</span>
                {hint && <span className="mt-1 block text-sm text-muted">{hint}</span>}
            </dd>
        </div>
    );
}

/** One row of a bar chart: the bar is for the eye, and the number beside it says the same in text. */
function Bars({ title, rows }: { title: string; rows: { label: string; value: number }[] }) {
    const most = Math.max(1, ...rows.map((row) => row.value));

    return (
        <section aria-labelledby={`${title}-heading`} className="mt-10">
            <h2 id={`${title}-heading`} className="font-display text-2xl font-bold">
                {title}
            </h2>
            <ul className="mt-4 space-y-1.5">
                {rows.map((row) => (
                    <li key={row.label} className="flex items-center gap-3 text-base">
                        <span className="w-24 shrink-0 text-muted">{row.label}</span>
                        <span aria-hidden="true" className="h-3 flex-1 overflow-hidden rounded-full bg-edge/50">
                            <span
                                className="block h-full rounded-full bg-lapis"
                                style={{ width: `${(row.value / most) * 100}%` }}
                            />
                        </span>
                        <span className="w-8 text-end font-semibold tabular-nums">{row.value}</span>
                    </li>
                ))}
            </ul>
        </section>
    );
}

/** The counts and busy times of a range of appointments, for one vendor or for the whole platform. */
export default function StatsPanels({ stats, cancelledBy }: { stats: Stats; cancelledBy: 'vendor' | 'platform' }) {
    const t = useTranslate();
    const percent = new Intl.NumberFormat(undefined, { style: 'percent', maximumFractionDigits: 0 });
    const hours = stats.by_hour.map((value, hour) => ({ label: `${String(hour).padStart(2, '0')}:00`, value }));
    // Show the working day at least, and any busier hour outside it.
    const busy = hours.filter((hour) => hour.value > 0).map((hour) => hours.indexOf(hour));
    const busyHours = hours.slice(Math.min(8, ...busy), Math.max(20, ...busy) + 1);

    return (
        <>
            <dl className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <Tile label={t('Booked')} value={stats.booked} />
                <Tile label={t('Done')} value={stats.completed} />
                <Tile
                    label={t('Cancelled')}
                    value={stats.cancelled}
                    hint={t(
                        cancelledBy === 'vendor'
                            ? ':customers by customers, :vendor by you'
                            : ':customers by customers, :vendor by vendors',
                        { customers: stats.cancelled_by_customer, vendor: stats.cancelled_by_vendor },
                    )}
                />
                <Tile
                    label={t('Not shown up')}
                    value={stats.no_show}
                    hint={t(
                        cancelledBy === 'vendor'
                            ? ':rate of the appointments you closed'
                            : ':rate of the appointments vendors closed',
                        { rate: percent.format(stats.no_show_rate) },
                    )}
                />
            </dl>

            <Bars
                title={t('Busiest days')}
                rows={weekdayNames.map((name, day) => ({ label: t(name), value: stats.by_weekday[day] }))}
            />
            <Bars title={t('Busiest hours')} rows={busyHours} />
        </>
    );
}
