import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { StarsInput } from '../../components/Stars';
import { Button, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { momentPart } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type Props = {
    appointment: { id: number; starts_at: string; timezone: string };
    customer: string;
};

export default function Rating({ appointment, customer }: Props) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const form = useForm<{
        on_time: number;
        polite: number;
        followed_agreement: number;
        would_take_again: boolean | null;
    }>({ on_time: 0, polite: 0, followed_agreement: 0, would_take_again: null });

    const day = momentPart(appointment.starts_at, appointment.timezone, { dateStyle: 'long' }, locale);
    const complete = form.data.on_time > 0 && form.data.polite > 0 && form.data.followed_agreement > 0;

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post(`/appointments/${appointment.id}/rating`);
    };

    return (
        <AppLayout>
            <Head title={t('Rate :name', { name: customer })} />

            <Link href="/appointments" className="text-base font-semibold text-lapis underline underline-offset-4">
                {t('Back to my appointments')}
            </Link>

            <h1 className="mt-6 font-display text-4xl font-bold sm:text-5xl">
                {t('How was :name?', { name: customer })}
            </h1>
            <p className="mt-2 text-base text-muted">{day}</p>

            <Sheet className="mt-8 max-w-2xl">
                <p className="text-base">
                    {t(
                        'Your rating is anonymous. The customer only ever sees an average from several vendors, never who rated them or what each one said. It never blocks or hides a customer.',
                    )}
                </p>

                <form onSubmit={submit} className="mt-6 space-y-6">
                    <StarsInput
                        name="on_time"
                        value={form.data.on_time}
                        onChange={(value) => form.setData('on_time', value)}
                        legend={t('Came on time')}
                    />
                    <StarsInput
                        name="polite"
                        value={form.data.polite}
                        onChange={(value) => form.setData('polite', value)}
                        legend={t('Was polite')}
                    />
                    <StarsInput
                        name="followed_agreement"
                        value={form.data.followed_agreement}
                        onChange={(value) => form.setData('followed_agreement', value)}
                        legend={t('Followed the agreement')}
                    />

                    <label className="flex items-center gap-3 text-base">
                        <input
                            type="checkbox"
                            checked={form.data.would_take_again === true}
                            onChange={(e) => form.setData('would_take_again', e.target.checked ? true : null)}
                            className="size-5"
                        />
                        {t('I would take this customer again')}
                    </label>

                    {(form.errors.on_time || form.errors.polite || form.errors.followed_agreement) && (
                        <p role="alert" className="text-sm font-semibold text-danger">
                            {form.errors.on_time || form.errors.polite || form.errors.followed_agreement}
                        </p>
                    )}

                    <Button type="submit" disabled={!complete || form.processing}>
                        {t('Submit rating')}
                    </Button>
                </form>
            </Sheet>
        </AppLayout>
    );
}
