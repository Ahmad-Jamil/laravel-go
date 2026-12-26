import { Head, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppointmentList from '../../components/AppointmentList';
import { TabList, TabPanel } from '../../components/Tabs';
import { Notice } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { AppointmentItem } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type Section = { upcoming: AppointmentItem[]; past: AppointmentItem[] };

type IndexProps = {
    booked_by_me: Section;
    /** Only users with an active vendor have appointments booked with them. */
    booked_with_me: Section | null;
    /** The tab to show: 'with-me' or 'by-me'. Only vendors have both. */
    tab: 'with-me' | 'by-me';
};

export default function Index({ booked_by_me, booked_with_me, tab }: IndexProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;
    const [active, setActive] = useState<string>(tab);

    useEffect(() => setActive(tab), [tab]);

    // The tab is kept in the address, so a reload, the back button and a link all land on it.
    const choose = (id: string) => {
        setActive(id);
        router.get(
            '/appointments',
            { tab: id },
            { only: ['tab'], preserveScroll: true, preserveState: true, replace: true },
        );
    };

    return (
        <AppLayout width="form">
            <Head title={t('My appointments')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('My appointments')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            {booked_with_me ? (
                <div className="mt-8">
                    <TabList
                        label={t('My appointments')}
                        active={active}
                        onChange={choose}
                        tabs={[
                            { id: 'with-me', label: `${t('Booked with me')} (${booked_with_me.upcoming.length})` },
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
                                <div className="mt-6">
                                    <AppointmentList {...booked_with_me} canReschedule nested />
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
                                    <AppointmentList {...booked_by_me} canReschedule nested />
                                </div>
                            </section>
                        </TabPanel>
                    </div>
                </div>
            ) : (
                <div className="mt-8">
                    <AppointmentList {...booked_by_me} canReschedule />
                </div>
            )}
        </AppLayout>
    );
}
