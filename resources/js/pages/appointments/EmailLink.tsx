import { Head, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Notice, Sheet, TextLink } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { formatMoment } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type EmailLinkProps = {
    action: 'confirm' | 'cancel';
    state: 'ready' | 'confirmed' | 'cancelled' | 'closed' | 'over';
    vendor: string;
    service: string | null;
    starts_at: string;
    timezone: string | null;
};

const outcomes = {
    confirmed: 'This appointment is confirmed.',
    cancelled: 'This appointment is cancelled.',
    closed: 'This appointment can no longer be changed online. Please contact the vendor.',
    over: 'This appointment has already taken place.',
} as const;

export default function EmailLink({ action, state, vendor, service, starts_at, timezone }: EmailLinkProps) {
    const t = useTranslate();
    const { status, locale, errors } = usePage<{
        status?: string | null;
        locale: string;
        errors: Record<string, string>;
    }>().props;
    const form = useForm({});
    const title = action === 'confirm' ? t('Confirm your appointment') : t('Cancel your appointment');

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post(window.location.pathname + window.location.search);
    };

    return (
        <AppLayout>
            <Head title={title} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{title}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8 max-w-xl space-y-4">
                <dl className="space-y-2 text-lg">
                    <div>
                        <dt className="text-sm font-semibold text-muted">{t('Vendor')}</dt>
                        <dd className="font-semibold">{vendor}</dd>
                    </div>
                    {service && (
                        <div>
                            <dt className="text-sm font-semibold text-muted">{t('Service')}</dt>
                            <dd>{service}</dd>
                        </div>
                    )}
                    <div>
                        <dt className="text-sm font-semibold text-muted">{t('When')}</dt>
                        <dd>{formatMoment(starts_at, timezone ?? 'UTC', locale)}</dd>
                    </div>
                </dl>

                {state === 'ready' ? (
                    <form onSubmit={submit} className="space-y-3">
                        <Button
                            type="submit"
                            variant={action === 'cancel' ? 'danger' : 'primary'}
                            disabled={form.processing}
                        >
                            {action === 'confirm' ? t('Confirm appointment') : t('Cancel appointment')}
                        </Button>
                        {errors.action && (
                            <p role="alert" className="text-sm font-semibold text-danger">
                                {errors.action}
                            </p>
                        )}
                    </form>
                ) : (
                    <p className="text-lg" role="status">
                        {t(outcomes[state])}
                    </p>
                )}

                <p>
                    <TextLink href="/appointments">{t('View my appointments')}</TextLink>
                </p>
            </Sheet>
        </AppLayout>
    );
}
