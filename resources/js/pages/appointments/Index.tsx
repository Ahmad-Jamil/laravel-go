import { Head, usePage } from '@inertiajs/react';

import AppointmentList from '../../components/AppointmentList';
import { Notice } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { AppointmentItem } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type Section = { upcoming: AppointmentItem[]; past: AppointmentItem[] };

type IndexProps = {
    booked_by_me: Section;
    /** Only users with an active vendor have appointments booked with them. */
    booked_with_me: Section | null;
};

export default function Index({ booked_by_me, booked_with_me }: IndexProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AppLayout width="form">
            <Head title={t('My appointments')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('My appointments')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            {booked_with_me ? (
                <div className="mt-8 space-y-14">
                    <section aria-labelledby="booked-by-me">
                        <h2 id="booked-by-me" className="font-display text-3xl font-bold">
                            {t('Appointments I booked')}
                        </h2>
                        <p className="mt-1 text-base text-muted">{t('Appointments you booked with other vendors.')}</p>
                        <div className="mt-6">
                            <AppointmentList {...booked_by_me} canReschedule nested />
                        </div>
                    </section>

                    <section aria-labelledby="booked-with-me">
                        <h2 id="booked-with-me" className="font-display text-3xl font-bold">
                            {t('Appointments booked with me')}
                        </h2>
                        <p className="mt-1 text-base text-muted">
                            {t('Appointments customers booked with your vendor.')}
                        </p>
                        <div className="mt-6">
                            <AppointmentList {...booked_with_me} canReschedule={false} nested />
                        </div>
                    </section>
                </div>
            ) : (
                <div className="mt-8">
                    <AppointmentList {...booked_by_me} canReschedule />
                </div>
            )}
        </AppLayout>
    );
}
