import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppointmentCalendar from '../../components/AppointmentCalendar';
import AppointmentList from '../../components/AppointmentList';
import { TabList, TabPanel } from '../../components/Tabs';
import { buttonClass, Notice } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { needsOutcome, type AppointmentItem } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type Section = { upcoming: AppointmentItem[]; past: AppointmentItem[]; more_upcoming: boolean };

type IndexProps = {
    booked_by_me: Section;
    /** Only users with an active vendor have appointments booked with them. */
    booked_with_me: Section | null;
    /** The tab to show: 'with-me' or 'by-me'. Only vendors have both. */
    tab: 'with-me' | 'by-me';
    /** How "Booked with me" is shown: as a calendar (the default), or as a list. */
    view: 'list' | 'calendar';
    /** The vendor's timezone, the zone of the calendar's days. Only vendors have a calendar. */
    calendar?: { timezone: string };
    /** How vendors rate the user, as averages. Shown only once enough vendors have rated them. */
    my_rating: { overall: number; on_time: number; polite: number; followed_agreement: number } | null;
};

const viewKey = 'appointments-view';

export default function Index({ booked_by_me, booked_with_me, tab, view, calendar, my_rating }: IndexProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;
    const [active, setActive] = useState<string>(tab);

    const [shown, setShown] = useState<'list' | 'calendar'>(view);

    useEffect(() => setActive(tab), [tab]);
    useEffect(() => setShown(view), [view]);

    // A vendor who chose the list before gets it again, unless a link asks for a view.
    useEffect(() => {
        const asked = new URLSearchParams(window.location.search).has('view');

        if (calendar && !asked && localStorage.getItem(viewKey) === 'list') {
            chooseView('list');
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    // The tab is kept in the address, so a reload, the back button and a link all land on it.
    const choose = (id: string) => {
        setActive(id);
        router.get('/appointments', id === 'with-me' && shown === 'list' ? { tab: id, view: shown } : { tab: id }, {
            only: ['tab', 'view'],
            preserveScroll: true,
            preserveState: true,
            replace: true,
        });
    };

    const chooseView = (next: 'list' | 'calendar') => {
        setShown(next);
        localStorage.setItem(viewKey, next);
        router.get('/appointments', next === 'list' ? { tab: 'with-me', view: next } : { tab: 'with-me' }, {
            only: ['tab', 'view'],
            preserveScroll: true,
            preserveState: true,
            replace: true,
        });
    };

    // The calendar loads again when any appointment is added, moved or cancelled.
    const refreshKey = booked_with_me
        ? [...booked_with_me.upcoming, ...booked_with_me.past]
              .map((item) => `${item.id}:${item.starts_at}:${item.status}`)
              .join()
        : '';

    const toClose = booked_with_me ? booked_with_me.past.filter(needsOutcome).length : 0;

    return (
        <AppLayout width="form">
            <Head title={t('My appointments')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('My appointments')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            {my_rating && (
                <section aria-labelledby="my-rating" className="mt-6 rounded-2xl border border-line bg-white p-4">
                    <h2 id="my-rating" className="font-display text-xl font-bold">
                        {t('How vendors rate you')}
                    </h2>
                    <p className="mt-1 text-sm text-muted">
                        {t('An average from several vendors. You never see who rated you or what each one said.')}
                    </p>
                    <ul className="mt-3 grid gap-1 text-base sm:grid-cols-2">
                        <li>
                            {t('Overall')}: {my_rating.overall.toFixed(1)} / 5
                        </li>
                        <li>
                            {t('Came on time')}: {my_rating.on_time.toFixed(1)} / 5
                        </li>
                        <li>
                            {t('Was polite')}: {my_rating.polite.toFixed(1)} / 5
                        </li>
                        <li>
                            {t('Followed the agreement')}: {my_rating.followed_agreement.toFixed(1)} / 5
                        </li>
                    </ul>
                </section>
            )}

            {booked_with_me ? (
                <div className="mt-8">
                    <TabList
                        label={t('My appointments')}
                        active={active}
                        onChange={choose}
                        tabs={[
                            {
                                id: 'with-me',
                                label: `${t('Booked with me')} (${booked_with_me.upcoming.length})${toClose > 0 ? ` · ${t(':count to close', { count: toClose })}` : ''}`,
                            },
                            { id: 'by-me', label: `${t('I booked')} (${booked_by_me.upcoming.length})` },
                        ]}
                    />

                    <div className="mt-8">
                        <TabPanel id="with-me" active={active}>
                            <section aria-labelledby="booked-with-me">
                                <h2 id="booked-with-me" className="font-display text-3xl font-bold">
                                    {t('Appointments booked with me')}
                                </h2>
                                <p className="mt-1 text-base text-muted">
                                    {t('Appointments customers booked with your vendor.')}
                                </p>
                                <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                                    <div role="group" aria-label={t('Show as')}>
                                        <div className="inline-flex overflow-hidden rounded-lg border border-edge">
                                            {(
                                                [
                                                    ['calendar', t('Calendar')],
                                                    ['list', t('List')],
                                                ] as ['list' | 'calendar', string][]
                                            ).map(([value, label]) => (
                                                <button
                                                    key={value}
                                                    type="button"
                                                    aria-pressed={shown === value}
                                                    onClick={() => chooseView(value)}
                                                    className={`min-h-10 px-4 text-sm font-semibold ${
                                                        shown === value
                                                            ? 'bg-lapis text-white'
                                                            : 'bg-white text-ink hover:bg-paper'
                                                    }`}
                                                >
                                                    {label}
                                                </button>
                                            ))}
                                        </div>
                                    </div>

                                    <Link href="/vendor/appointments/create" className={buttonClass('primary', 'sm')}>
                                        {t('New appointment')}
                                    </Link>
                                </div>
                                <div className="mt-6">
                                    {shown === 'calendar' && calendar ? (
                                        <AppointmentCalendar timezone={calendar.timezone} refreshKey={refreshKey} />
                                    ) : (
                                        <AppointmentList {...booked_with_me} canReschedule canClose nested />
                                    )}
                                </div>
                            </section>
                        </TabPanel>

                        <TabPanel id="by-me" active={active}>
                            <section aria-labelledby="booked-by-me">
                                <h2 id="booked-by-me" className="font-display text-3xl font-bold">
                                    {t('Appointments I booked')}
                                </h2>
                                <p className="mt-1 text-base text-muted">
                                    {t('Appointments you booked with other vendors.')}
                                </p>
                                <div className="mt-6">
                                    <AppointmentList {...booked_by_me} canReschedule customer nested />
                                </div>
                            </section>
                        </TabPanel>
                    </div>
                </div>
            ) : (
                <div className="mt-8">
                    <AppointmentList {...booked_by_me} canReschedule customer />
                </div>
            )}
        </AppLayout>
    );
}
