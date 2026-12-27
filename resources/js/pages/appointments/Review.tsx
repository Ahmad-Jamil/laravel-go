import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { StarsInput } from '../../components/Stars';
import { Button, Field, inputClass, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { momentPart } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type Props = {
    appointment: { id: number; starts_at: string; timezone: string };
    vendor: { id: number; name: string };
};

export default function Review({ appointment, vendor }: Props) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const form = useForm<{ rating: number; body: string; private_note: string }>({
        rating: 0,
        body: '',
        private_note: '',
    });

    const day = momentPart(appointment.starts_at, appointment.timezone, { dateStyle: 'long' }, locale);

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post(`/appointments/${appointment.id}/review`);
    };

    return (
        <AppLayout>
            <Head title={t('Review :name', { name: vendor.name })} />

            <Link href="/appointments" className="text-base font-semibold text-lapis underline underline-offset-4">
                {t('Back to my appointments')}
            </Link>

            <h1 className="mt-6 font-display text-4xl font-bold sm:text-5xl">
                {t('How was your appointment with :name?', { name: vendor.name })}
            </h1>
            <p className="mt-2 text-base text-muted">{day}</p>

            <Sheet className="mt-8 max-w-2xl">
                <form onSubmit={submit} className="space-y-6">
                    <div>
                        <StarsInput
                            value={form.data.rating}
                            onChange={(rating) => form.setData('rating', rating)}
                            legend={t('Your rating')}
                        />
                        {form.errors.rating && (
                            <p role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                                {form.errors.rating}
                            </p>
                        )}
                    </div>

                    <Field
                        label={t('Your review (optional)')}
                        htmlFor="body"
                        error={form.errors.body}
                        hint={t(
                            'Everyone can read this on the vendor’s page, with your first name and the initial of your last name. It is marked as a verified appointment.',
                        )}
                    >
                        <textarea
                            id="body"
                            rows={5}
                            maxLength={1000}
                            value={form.data.body}
                            onChange={(e) => form.setData('body', e.target.value)}
                            className={inputClass}
                        />
                    </Field>

                    <Field
                        label={t('A private note to the vendor (optional)')}
                        htmlFor="private_note"
                        error={form.errors.private_note}
                        hint={t('Only the vendor sees this. Use it to say what could be better.')}
                    >
                        <textarea
                            id="private_note"
                            rows={3}
                            maxLength={1000}
                            value={form.data.private_note}
                            onChange={(e) => form.setData('private_note', e.target.value)}
                            className={inputClass}
                        />
                    </Field>

                    <Button type="submit" disabled={form.data.rating === 0 || form.processing}>
                        {t('Submit review')}
                    </Button>
                </form>
            </Sheet>
        </AppLayout>
    );
}
