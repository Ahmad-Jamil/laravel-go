import { Head, Link, usePage } from '@inertiajs/react';

import AppointmentList from '../../components/AppointmentList';
import { buttonClass, Notice } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { AppointmentItem } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

export default function Appointments({ upcoming, past }: { upcoming: AppointmentItem[]; past: AppointmentItem[] }) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AppLayout width="form">
            <Head title={t('Vendor appointments')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Vendor appointments')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <div className="mt-8">
                <AppointmentList upcoming={upcoming} past={past} canReschedule={false} />
            </div>

            <Link href="/vendor" className={`${buttonClass('secondary')} mt-10`}>
                {t('Back to vendor')}
            </Link>
        </AppLayout>
    );
}
