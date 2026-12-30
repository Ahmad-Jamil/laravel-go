import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';

import ReviewForm from '../../components/ReviewForm';
import SlotPicker from '../../components/SlotPicker';
import { Rating } from '../../components/Stars';
import { Avatar, Button, buttonClass, ConfirmDialog, inputClass, Notice } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { formatPrice, reminderChoices, reminderLabel, spanLabel } from '../../lib/appointments';
import type { BookableService } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';
import type { VendorCard } from '../../types/vendor';

type PublicVendor = VendorCard & {
    country: string;
    description: string | null;
    languages: string[];
    services: string[];
    bookable_services: BookableService[];
    booking_enabled: boolean;
    paused: boolean;
    timezone: string | null;
    is_own: boolean;
    is_favourite: boolean;
    contact: { email: string; phone_prefix: string; phone: string } | null;
    has_contact: boolean;
    reviews: ReviewItem[];
    breakdown: number[];
    community_reviews: ReviewItem[];
    mine: {
        id: number;
        rating: number;
        body: string | null;
        private_note: string | null;
        verified: boolean;
        pending: boolean;
        editable: boolean;
    }[];
    can_review: boolean;
    review_refusal: string;
};

function Booking({ vendor, timezone }: { vendor: PublicVendor; timezone: string }) {
    const t = useTranslate();
    const { auth, errors } = usePage<{ auth: unknown; errors: Record<string, string> }>().props;
    const needsService = vendor.bookable_services.length > 0;
    const { url } = usePage();
    // "Book again" links carry the service booked last time, while the vendor still offers it.
    const asked = Number(new URLSearchParams(url.split('?')[1] ?? '').get('service_id'));
    const preselected = vendor.bookable_services.some((service) => service.id === asked) ? asked : null;
    const form = useForm<{
        service_id: number | null;
        starts_at: string;
        note: string;
        reminder_minutes: number | null;
    }>({
        service_id: preselected,
        starts_at: '',
        note: '',
        reminder_minutes: null,
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post(`/vendors/${vendor.id}/appointments`);
    };

    return (
        <section className="rounded-2xl border border-line border-t-4 border-t-saffron bg-white p-5 sm:p-6 lg:sticky lg:top-24">
            <h2 className="font-display text-2xl font-bold">{t('Book an appointment')}</h2>

            {!auth ? (
                <p className="mt-2 text-base">
                    <Link href="/login" className="font-semibold text-lapis underline underline-offset-4">
                        {t('Log in')}
                    </Link>{' '}
                    {t('to book an appointment.')}
                </p>
            ) : vendor.is_own ? (
                <p className="mt-2 text-base text-muted">{t('You cannot book your own vendor.')}</p>
            ) : (
                <form onSubmit={submit} className="mt-4 space-y-4">
                    {needsService && (
                        <fieldset>
                            <legend className="mb-1.5 text-sm font-semibold">{t('Service')}</legend>
                            <div className="space-y-2">
                                {vendor.bookable_services.map((service) => (
                                    <label
                                        key={service.id}
                                        className="flex min-h-10 cursor-pointer items-start gap-3 rounded-lg border border-line p-3 has-[:checked]:border-lapis"
                                    >
                                        <input
                                            type="radio"
                                            name="service_id"
                                            value={service.id}
                                            checked={form.data.service_id === service.id}
                                            onChange={() =>
                                                form.setData((data) => ({
                                                    ...data,
                                                    service_id: service.id,
                                                    starts_at: '',
                                                }))
                                            }
                                            className="mt-1 size-5 accent-lapis"
                                        />
                                        <span className="min-w-0">
                                            <span className="block text-base font-semibold">{service.name}</span>
                                            <span className="block text-sm text-muted">
                                                {spanLabel(t, service.duration_minutes)}
                                                {service.price_cents !== null &&
                                                    ` · ${formatPrice(service.price_cents)}`}
                                            </span>
                                            {service.description && (
                                                <span className="block text-sm text-muted">{service.description}</span>
                                            )}
                                        </span>
                                    </label>
                                ))}
                            </div>
                            {form.errors.service_id && (
                                <p role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                                    {form.errors.service_id}
                                </p>
                            )}
                        </fieldset>
                    )}

                    {(!needsService || form.data.service_id !== null) && (
                        <SlotPicker
                            key={form.data.service_id ?? 'none'}
                            vendorId={vendor.id}
                            serviceId={form.data.service_id}
                            timezone={timezone}
                            value={form.data.starts_at}
                            onChange={(startsAt) => form.setData('starts_at', startsAt)}
                            whenEmpty={(day) => (
                                <Button
                                    variant="secondary"
                                    size="sm"
                                    className="mt-2"
                                    onClick={() =>
                                        router.post(
                                            `/vendors/${vendor.id}/waitlist`,
                                            { date: day, service_id: form.data.service_id },
                                            { preserveScroll: true, preserveState: true },
                                        )
                                    }
                                >
                                    {t('Tell me if a time frees up')}
                                </Button>
                            )}
                        />
                    )}
                    {errors.date && (
                        <p role="alert" className="text-sm font-semibold text-danger">
                            {errors.date}
                        </p>
                    )}

                    {form.errors.starts_at && (
                        <p role="alert" className="text-sm font-semibold text-danger">
                            {form.errors.starts_at}
                        </p>
                    )}

                    <div>
                        <label htmlFor="note" className="mb-1.5 block text-sm font-semibold">
                            {t('Note (optional)')}
                        </label>
                        <textarea
                            id="note"
                            rows={3}
                            maxLength={500}
                            value={form.data.note}
                            onChange={(e) => form.setData('note', e.target.value)}
                            className={inputClass}
                        />
                    </div>

                    <div>
                        <label htmlFor="reminder" className="mb-1.5 block text-sm font-semibold">
                            {t('Email reminder (optional)')}
                        </label>
                        <select
                            id="reminder"
                            aria-describedby="reminder-help"
                            value={form.data.reminder_minutes ?? ''}
                            onChange={(e) =>
                                form.setData('reminder_minutes', e.target.value ? Number(e.target.value) : null)
                            }
                            className={inputClass}
                        >
                            <option value="">{t('No reminder')}</option>
                            {reminderChoices.map((minutes) => (
                                <option key={minutes} value={minutes}>
                                    {reminderLabel(t, minutes)}
                                </option>
                            ))}
                        </select>
                        <p id="reminder-help" className="mt-1 text-sm text-muted">
                            {t(
                                'We email you before the appointment. No email is sent if that time has already passed.',
                            )}
                        </p>
                        {form.errors.reminder_minutes && (
                            <p role="alert" className="mt-1 text-sm font-semibold text-danger">
                                {form.errors.reminder_minutes}
                            </p>
                        )}
                    </div>

                    <Button type="submit" disabled={!form.data.starts_at || form.processing}>
                        {t('Book appointment')}
                    </Button>
                </form>
            )}
        </section>
    );
}

type ReviewItem = {
    id: number;
    author: string;
    rating: number;
    body: string | null;
    reply: string | null;
    replied_at: string | null;
    created_at: string;
};

function ReviewList({ items, verified }: { items: ReviewItem[]; verified: boolean }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;

    return (
        <ul>
            {items.map((review) => (
                <li key={review.id} className="border-b border-line py-4">
                    <p className="flex flex-wrap items-center gap-x-3 gap-y-1">
                        <span className="font-semibold">{review.author || t('Former customer')}</span>
                        <Rating rating={review.rating} count={1} single />
                    </p>
                    <p className="mt-1 text-sm text-muted">
                        {verified ? t('Verified appointment') : t('Not a verified customer')} ·{' '}
                        {new Date(review.created_at).toLocaleDateString(locale, { dateStyle: 'long' })}
                    </p>
                    {review.body && <p className="mt-2 max-w-[60ch] whitespace-pre-line text-base">{review.body}</p>}
                    {review.reply && (
                        <div className="mt-3 max-w-[60ch] border-s-4 border-line ps-4">
                            <p className="text-sm font-semibold">{t('Reply from the vendor')}</p>
                            <p className="whitespace-pre-line text-base">{review.reply}</p>
                        </div>
                    )}
                </li>
            ))}
        </ul>
    );
}

function MyReview({ review }: { review: PublicVendor['mine'][number] }) {
    const t = useTranslate();
    const [editing, setEditing] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const [processing, setProcessing] = useState(false);

    return (
        <li className="rounded-xl border border-line bg-white p-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <Rating rating={review.rating} count={1} single />
                <span className="text-sm text-muted">
                    {review.verified ? t('Verified appointment') : t('Not a verified customer')}
                </span>
            </div>
            {review.pending && (
                <p className="mt-2 text-sm font-semibold text-lapis">
                    {t('Waiting to be published. Only you can see it until then.')}
                </p>
            )}
            {review.body && <p className="mt-2 whitespace-pre-line text-base">{review.body}</p>}

            {editing ? (
                <ReviewForm
                    action={`/reviews/${review.id}`}
                    method="put"
                    idPrefix={`edit-${review.id}`}
                    initial={{
                        rating: review.rating,
                        body: review.body ?? '',
                        private_note: review.private_note ?? '',
                    }}
                    submitLabel={t('Save changes')}
                    onCancel={() => setEditing(false)}
                />
            ) : (
                <div className="mt-3 flex gap-2">
                    {review.editable && (
                        <Button variant="secondary" size="sm" onClick={() => setEditing(true)}>
                            {t('Edit')}
                        </Button>
                    )}
                    <Button variant="danger" size="sm" onClick={() => setDeleting(true)}>
                        {t('Delete')}
                    </Button>
                </div>
            )}

            <ConfirmDialog
                open={deleting}
                title={t('Delete your review?')}
                description={t('It disappears from the vendor’s page.')}
                confirmLabel={t('Delete')}
                processing={processing}
                onCancel={() => setDeleting(false)}
                onConfirm={() => {
                    setProcessing(true);
                    router.delete(`/reviews/${review.id}`, {
                        preserveScroll: true,
                        onFinish: () => {
                            setProcessing(false);
                            setDeleting(false);
                        },
                    });
                }}
            />
        </li>
    );
}

function Reviews({ vendor }: { vendor: PublicVendor }) {
    const t = useTranslate();
    const { auth } = usePage<{ auth: unknown }>().props;

    return (
        <section aria-labelledby="reviews-title">
            <h2 id="reviews-title" className="border-b border-line pb-2 font-display text-2xl font-bold">
                {t('Reviews')}
            </h2>

            {vendor.reviews.length === 0 ? (
                <p className="mt-3 text-base text-muted">{t('No reviews yet.')}</p>
            ) : (
                <>
                    <ul className="mt-4 space-y-1 text-sm" aria-label={t('Ratings')}>
                        {[5, 4, 3, 2, 1].map((stars) => (
                            <li key={stars}>
                                {t(':count of 5 stars', { count: stars })}: {vendor.breakdown[stars - 1]}
                            </li>
                        ))}
                    </ul>
                    <ReviewList items={vendor.reviews} verified />
                </>
            )}

            {vendor.mine.length > 0 && (
                <div className="mt-6">
                    <h3 className="font-display text-xl font-bold">{t('Your reviews')}</h3>
                    <ul className="mt-3 space-y-3">
                        {vendor.mine.map((review) => (
                            <MyReview key={review.id} review={review} />
                        ))}
                    </ul>
                </div>
            )}

            <div className="mt-8">
                <h3 className="font-display text-xl font-bold">{t('Reviews from other visitors')}</h3>
                <p className="mt-1 text-sm text-muted">
                    {t(
                        'These people have no appointment with this vendor on this site, so the reviews are not counted in the rating.',
                    )}
                </p>

                {vendor.community_reviews.length > 0 && (
                    <ReviewList items={vendor.community_reviews} verified={false} />
                )}

                {!auth ? (
                    <p className="mt-3 text-base">
                        <Link href="/login" className="font-semibold text-lapis underline underline-offset-4">
                            {t('Log in')}
                        </Link>{' '}
                        {t('to write a review.')}
                    </p>
                ) : vendor.is_own ? null : vendor.can_review ? (
                    <details className="mt-4">
                        <summary className="cursor-pointer text-base font-semibold text-lapis underline underline-offset-4">
                            {t('Write a review')}
                        </summary>
                        <ReviewForm
                            action={`/vendors/${vendor.id}/reviews`}
                            method="post"
                            idPrefix="community"
                            submitLabel={t('Submit review')}
                        />
                    </details>
                ) : vendor.review_refusal ? (
                    <p className="mt-3 text-base text-muted">{vendor.review_refusal}</p>
                ) : null}
            </div>
        </section>
    );
}

export default function Show({ vendor }: { vendor: PublicVendor }) {
    const t = useTranslate();
    const { auth, status } = usePage<{ auth: unknown; status?: string | null }>().props;
    const { url } = usePage();
    const fromOwnPage = vendor.is_own && new URLSearchParams(url.split('?')[1]).get('from') === 'vendor';
    const place = [vendor.area, vendor.city, vendor.country].filter(Boolean).join(', ');

    const bookable = vendor.booking_enabled && vendor.timezone;

    return (
        <AppLayout>
            <Head title={vendor.name} />

            <Link
                href={fromOwnPage ? '/vendor' : '/vendors'}
                className="text-base font-semibold text-lapis underline underline-offset-4"
            >
                {fromOwnPage ? t('Back to vendor') : t('Back to search')}
            </Link>

            {status && <Notice className="mt-6">{status}</Notice>}

            {vendor.paused && (
                <Notice tone="warning" className="mt-6">
                    {t('This business is paused and is not taking bookings.')}
                </Notice>
            )}

            <header className="mt-6 flex flex-wrap items-center gap-5 border-b-2 border-ink pb-6">
                <Avatar src={vendor.logo_url} name={vendor.name} size="lg" shape="square" />

                <div className="min-w-0 flex-1">
                    <h1 className="font-display wrap-break-word text-4xl font-bold leading-tight sm:text-5xl">
                        {vendor.name}
                    </h1>
                    <ul className="mt-3 flex flex-wrap gap-2 text-sm font-semibold">
                        <li className="rounded-full bg-lapis/10 px-3 py-1 text-lapis">{t(vendor.category)}</li>
                        <li className="rounded-full border border-line bg-white px-3 py-1">
                            {t(vendor.type === 'company' ? 'Company' : 'Individual')}
                        </li>
                        {place && <li className="rounded-full border border-line bg-white px-3 py-1">{place}</li>}
                    </ul>
                    <p className="mt-3">
                        <Rating rating={vendor.rating} count={vendor.review_count} />
                    </p>
                </div>

                {auth !== null && !vendor.is_own && (
                    <Button
                        variant="secondary"
                        size="sm"
                        aria-pressed={vendor.is_favourite}
                        onClick={() =>
                            vendor.is_favourite
                                ? router.delete(`/vendors/${vendor.id}/favourite`, { preserveScroll: true })
                                : router.post(`/vendors/${vendor.id}/favourite`, {}, { preserveScroll: true })
                        }
                    >
                        <span aria-hidden="true">{vendor.is_favourite ? '♥' : '♡'}</span> {t('Favourite')}
                    </Button>
                )}
            </header>

            <div className="mt-8 grid gap-10 lg:grid-cols-[1fr_22rem]">
                <div className="min-w-0 space-y-10 lg:order-1">
                    {vendor.description && (
                        <p className="max-w-[60ch] whitespace-pre-line text-lg">{vendor.description}</p>
                    )}

                    {vendor.services.length > 0 && (
                        <section>
                            <h2 className="border-b border-line pb-2 font-display text-2xl font-bold">
                                {t('Services offered')}
                            </h2>
                            <ul>
                                {vendor.services.map((service) => (
                                    <li key={service} className="border-b border-line py-3 text-lg">
                                        {service}
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}

                    {vendor.languages.length > 0 && (
                        <section>
                            <h2 className="border-b border-line pb-2 font-display text-2xl font-bold">
                                {t('Spoken languages')}
                            </h2>
                            <p className="mt-3 text-lg">{vendor.languages.join(', ')}</p>
                        </section>
                    )}

                    <Reviews vendor={vendor} />

                    <section>
                        <h2 className="border-b border-line pb-2 font-display text-2xl font-bold">{t('Contact')}</h2>

                        {vendor.contact ? (
                            <div className="mt-4 flex flex-wrap gap-3">
                                <a
                                    href={`mailto:${vendor.contact.email}`}
                                    className={buttonClass('secondary')}
                                    dir="ltr"
                                >
                                    {vendor.contact.email}
                                </a>
                                <a
                                    href={`tel:${vendor.contact.phone_prefix}${vendor.contact.phone}`}
                                    className={buttonClass('secondary')}
                                    dir="ltr"
                                >
                                    {vendor.contact.phone_prefix} {vendor.contact.phone}
                                </a>
                            </div>
                        ) : vendor.has_contact && !auth ? (
                            <p className="mt-3 text-base">
                                <Link href="/login" className="font-semibold text-lapis underline underline-offset-4">
                                    {t('Log in')}
                                </Link>{' '}
                                {t('to see the contact details.')}
                            </p>
                        ) : (
                            <p className="mt-3 text-base text-muted">
                                {t('This vendor has not shared public contact details.')}
                            </p>
                        )}
                    </section>
                </div>

                {bookable && (
                    <div className="lg:order-2">
                        <Booking vendor={vendor} timezone={vendor.timezone!} />
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
