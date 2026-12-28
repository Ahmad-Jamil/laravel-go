import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, Field, inputClass, Notice, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { formatPrice } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type Service = {
    id: number | null;
    name: string;
    duration_minutes: number;
    /** What the vendor types: an amount such as 25.00, or empty for no price. */
    price: string;
    description: string;
    active: boolean;
};

type StoredService = {
    id: number;
    name: string;
    duration_minutes: number;
    price_cents: number | null;
    description: string | null;
    active: boolean;
};

const maxServices = 20;
const durations = Array.from({ length: 96 }, (_, i) => 5 + i * 5);

/** The price a vendor typed, in the smallest unit, or null for none. */
function toCents(price: string): number | null {
    const amount = Number(price.replace(',', '.'));

    return price.trim() === '' || Number.isNaN(amount) ? null : Math.round(amount * 100);
}

export default function Services({ services, slot_minutes }: { services: StoredService[]; slot_minutes: number }) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;

    const form = useForm<{ services: Service[] }>({
        services: services.map((service) => ({
            id: service.id,
            name: service.name,
            duration_minutes: service.duration_minutes,
            price: service.price_cents === null ? '' : formatPrice(service.price_cents),
            description: service.description ?? '',
            active: service.active,
        })),
    });

    const change = (index: number, patch: Partial<Service>) =>
        form.setData(
            'services',
            form.data.services.map((service, i) => (i === index ? { ...service, ...patch } : service)),
        );

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.transform((data) => ({
            services: data.services.map(({ price, description, ...service }) => ({
                ...service,
                price_cents: toCents(price),
                description: description.trim() === '' ? null : description.trim(),
            })),
        }));
        form.put('/vendor/services', { preserveScroll: true });
    };

    const error = (index: number, field: string) =>
        form.errors[`services.${index}.${field}` as keyof typeof form.errors];

    return (
        <AppLayout width="form">
            <Head title={t('Services')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Services')}</h1>
            <p className="mt-3 text-base text-muted">
                {t(
                    'Customers choose a service when they book, and it sets how long the appointment lasts. Without any service, every appointment lasts :minutes minutes.',
                    { minutes: slot_minutes },
                )}
            </p>

            {status && <Notice className="mt-6">{status}</Notice>}

            <form onSubmit={submit} className="mt-8 space-y-6">
                {form.data.services.map((service, index) => (
                    <Sheet key={service.id ?? `new-${index}`}>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label={t('Name')} htmlFor={`name-${index}`} error={error(index, 'name')}>
                                <input
                                    id={`name-${index}`}
                                    value={service.name}
                                    maxLength={100}
                                    onChange={(e) => change(index, { name: e.target.value })}
                                    className={inputClass}
                                />
                            </Field>

                            <Field
                                label={t('Length')}
                                htmlFor={`duration-${index}`}
                                error={error(index, 'duration_minutes')}
                            >
                                <select
                                    id={`duration-${index}`}
                                    value={service.duration_minutes}
                                    onChange={(e) => change(index, { duration_minutes: Number(e.target.value) })}
                                    className={inputClass}
                                >
                                    {durations.map((minutes) => (
                                        <option key={minutes} value={minutes}>
                                            {t(':minutes minutes', { minutes })}
                                        </option>
                                    ))}
                                </select>
                            </Field>

                            <Field
                                label={t('Price (optional)')}
                                htmlFor={`price-${index}`}
                                error={error(index, 'price_cents')}
                            >
                                <input
                                    id={`price-${index}`}
                                    inputMode="decimal"
                                    value={service.price}
                                    onChange={(e) => change(index, { price: e.target.value })}
                                    className={inputClass}
                                    dir="ltr"
                                />
                            </Field>

                            <Field
                                label={t('Description (optional)')}
                                htmlFor={`description-${index}`}
                                error={error(index, 'description')}
                            >
                                <input
                                    id={`description-${index}`}
                                    value={service.description}
                                    maxLength={500}
                                    onChange={(e) => change(index, { description: e.target.value })}
                                    className={inputClass}
                                />
                            </Field>
                        </div>
                        {error(index, 'id') && (
                            <p role="alert" className="mt-2 text-sm font-semibold text-danger">
                                {error(index, 'id')}
                            </p>
                        )}

                        <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                            <label className="flex min-h-10 items-center gap-3 text-base">
                                <input
                                    type="checkbox"
                                    checked={service.active}
                                    onChange={(e) => change(index, { active: e.target.checked })}
                                    className="size-5 accent-lapis"
                                />
                                {t('Customers can book it')}
                            </label>

                            <Button
                                variant="secondary"
                                size="sm"
                                onClick={() =>
                                    form.setData(
                                        'services',
                                        form.data.services.filter((_, i) => i !== index),
                                    )
                                }
                            >
                                {t('Remove')}
                                <span className="sr-only"> {service.name}</span>
                            </Button>
                        </div>
                    </Sheet>
                ))}

                {form.errors.services && (
                    <p role="alert" className="text-sm font-semibold text-danger">
                        {form.errors.services}
                    </p>
                )}

                {form.data.services.length < maxServices && (
                    <Button
                        variant="secondary"
                        onClick={() =>
                            form.setData('services', [
                                ...form.data.services,
                                {
                                    id: null,
                                    name: '',
                                    duration_minutes: slot_minutes,
                                    price: '',
                                    description: '',
                                    active: true,
                                },
                            ])
                        }
                    >
                        {t('Add a service')}
                    </Button>
                )}

                <div className="flex flex-wrap gap-3 border-t border-line pt-8">
                    <Button type="submit" disabled={form.processing} className="flex-1">
                        {form.processing ? t('Saving...') : t('Save services')}
                    </Button>
                    <Link href="/vendor" className={buttonClass('secondary')}>
                        {t('Back to vendor')}
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
