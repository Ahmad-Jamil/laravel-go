import { Head, usePage } from '@inertiajs/react';

import AppointmentList from '../../components/AppointmentList';
import { Notice } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { AppointmentItem } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

export default function Index({ upcoming, past }: { upcoming: AppointmentItem[]; past: AppointmentItem[] }) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AppLayout width="form">
            <Head title={t('My appointments')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('My appointments')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <div className="mt-8">
                <AppointmentList upcoming={upcoming} past={past} canReschedule />
            </div>
        </AppLayout>
    );
}
