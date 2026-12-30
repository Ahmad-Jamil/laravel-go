import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, Field, FormSection, inputClass, Notice, Sheet, Wide } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { reminderChoices, reminderLabel, spanLabel } from '../../lib/appointments';
import { useTranslate } from '../../lib/i18n';

type NotifyBy = 'email' | 'email_sms' | 'sms';
type PhoneSource = 'business' | 'profile';

/** Where SMS would go for one phone: the full number, or what is missing ('phone', 'country' or 'invalid'). */
type SmsTarget = { Number: string; Problem: '' | 'phone' | 'country' | 'invalid' };

type SettingsProps = {
    settings: {
        show_contact: boolean;
        listed: boolean;
        booking_enabled: boolean;
        notify_by: NotifyBy;
        sms_phone_source: PhoneSource;
        min_notice_minutes: number;
        cancel_cutoff_minutes: number;
        buffer_minutes: number;
        booking_horizon_days: number;
        /** How many appointments at the same time, one per seat. */
        capacity: number;
        requires_approval: boolean;
        /** 0 is no limit. */
        max_per_day: number;
        /** 0 is no limit. */
        max_active_per_customer: number;
        /** 0 is none. */
        default_reminder_minutes: number;
    };
    sms_phones: Record<PhoneSource, SmsTarget>;
    /** False until an SMS provider is set up. */
    sms_ready: boolean;
    /** Where the calendar feed is, or empty when it is off. */
    ical_url: string;
    /** When the business was paused, or null. */
    paused_at: string | null;
};

const noticeChoices = [0, 30, 60, 120, 240, 720, 1440, 2880];
const cutoffChoices = [0, 60, 120, 240, 720, 1440, 2880, 10080];
const bufferChoices = [0, 5, 10, 15, 20, 30, 45, 60];
const horizonChoices = [7, 14, 30, 60, 90, 180, 365];

/** The choices, plus the saved value when it is not one of them. */
function withCurrent(choices: number[], current: number): number[] {
    return choices.includes(current) ? choices : [...choices, current].sort((a, b) => a - b);
}

const radioClass = 'flex min-h-10 items-start gap-3 text-base has-[:disabled]:text-muted';

export default function Settings({ settings, sms_phones, sms_ready, ical_url, paused_at }: SettingsProps) {
    const t = useTranslate();
    const { status, locale } = usePage<{ status?: string | null; locale: string }>().props;
    const form = useForm(settings);
    const pauseForm = useForm<{ pause?: string }>({});
    const paused = paused_at !== null;
    const usesSms = form.data.notify_by !== 'email';

    const reasons: Record<string, string> = {
        phone: t('Add a phone number to your profile to use it for SMS.'),
        country: t('Choose your country in your profile to use its phone number for SMS.'),
        invalid: t('This phone number is not valid for SMS.'),
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.put('/vendor/settings', { preserveScroll: true });
    };

    return (
        <AppLayout width="form">
            <Head title={t('Vendor settings')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Vendor settings')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8">
                <form onSubmit={submit}>
                    <FormSection title={t('Visibility')} description={t('What customers can see on your page.')}>
                        <Wide>
                            <label className="flex min-h-10 items-center gap-3 text-base">
                                <input
                                    type="checkbox"
                                    checked={form.data.show_contact}
                                    onChange={(e) => form.setData('show_contact', e.target.checked)}
                                    className="size-5 accent-lapis"
                                />
                                {t('Show my business email and phone publicly')}
                            </label>
                            <label className="mt-2 flex min-h-10 items-start gap-3 text-base has-[:disabled]:text-muted">
                                <input
                                    type="checkbox"
                                    checked={!paused && form.data.listed}
                                    disabled={paused}
                                    onChange={(e) => form.setData('listed', e.target.checked)}
                                    aria-describedby="listed_hint"
                                    className="mt-0.5 size-5 accent-lapis"
                                />
                                <span>
                                    {t('Show my business in search')}
                                    <span id="listed_hint" className="block text-sm text-muted">
                                        {t('Customers can still reach it by its link.')}
                                    </span>
                                </span>
                            </label>
                        </Wide>
                    </FormSection>

                    <FormSection title={t('Booking')} description={t('Let customers request appointments with you.')}>
                        <Wide>
                            <label className="flex min-h-10 items-center gap-3 text-base">
                                <input
                                    type="checkbox"
                                    checked={!paused && form.data.booking_enabled}
                                    disabled={paused}
                                    onChange={(e) => form.setData('booking_enabled', e.target.checked)}
                                    className="size-5 accent-lapis"
                                />
                                {t('Enable booking')}
                            </label>
                            <label className="mt-2 flex min-h-10 items-start gap-3 text-base">
                                <input
                                    type="checkbox"
                                    checked={form.data.requires_approval}
                                    onChange={(e) => form.setData('requires_approval', e.target.checked)}
                                    aria-describedby="requires_approval_hint"
                                    className="mt-0.5 size-5 accent-lapis"
                                />
                                <span>
                                    {t('Accept each booking myself')}
                                    <span id="requires_approval_hint" className="block text-sm text-muted">
                                        {t(
                                            'Bookings wait for you to accept them. A request you do not answer within 24 hours is cancelled.',
                                        )}
                                    </span>
                                </span>
                            </label>
                        </Wide>
                    </FormSection>

                    <FormSection
                        title={t('Booking rules')}
                        description={t('Limits that apply when customers book, move or cancel online.')}
                    >
                        <Field
                            label={t('Minimum notice')}
                            htmlFor="min_notice_minutes"
                            error={form.errors.min_notice_minutes}
                            hint={t('Customers cannot book a time that starts sooner than this.')}
                        >
                            <select
                                id="min_notice_minutes"
                                value={form.data.min_notice_minutes}
                                onChange={(e) => form.setData('min_notice_minutes', Number(e.target.value))}
                                className={inputClass}
                            >
                                {withCurrent(noticeChoices, settings.min_notice_minutes).map((minutes) => (
                                    <option key={minutes} value={minutes}>
                                        {spanLabel(t, minutes)}
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field
                            label={t('Changes close before the appointment')}
                            htmlFor="cancel_cutoff_minutes"
                            error={form.errors.cancel_cutoff_minutes}
                            hint={t('Inside this time customers cannot move or cancel online. You always can.')}
                        >
                            <select
                                id="cancel_cutoff_minutes"
                                value={form.data.cancel_cutoff_minutes}
                                onChange={(e) => form.setData('cancel_cutoff_minutes', Number(e.target.value))}
                                className={inputClass}
                            >
                                {withCurrent(cutoffChoices, settings.cancel_cutoff_minutes).map((minutes) => (
                                    <option key={minutes} value={minutes}>
                                        {spanLabel(t, minutes)}
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field
                            label={t('Free time after each appointment')}
                            htmlFor="buffer_minutes"
                            error={form.errors.buffer_minutes}
                        >
                            <select
                                id="buffer_minutes"
                                value={form.data.buffer_minutes}
                                onChange={(e) => form.setData('buffer_minutes', Number(e.target.value))}
                                className={inputClass}
                            >
                                {withCurrent(bufferChoices, settings.buffer_minutes).map((minutes) => (
                                    <option key={minutes} value={minutes}>
                                        {spanLabel(t, minutes)}
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field
                            label={t('How many appointments at the same time')}
                            htmlFor="capacity"
                            error={form.errors.capacity}
                            hint={t(
                                'For example, one for each chair and person working. Each appointment takes one for its whole length.',
                            )}
                        >
                            <input
                                id="capacity"
                                type="number"
                                inputMode="numeric"
                                min={1}
                                max={20}
                                required
                                value={form.data.capacity}
                                onChange={(e) => form.setData('capacity', Number(e.target.value))}
                                className={inputClass}
                            />
                        </Field>

                        <Field
                            label={t('Most bookings a day')}
                            htmlFor="max_per_day"
                            error={form.errors.max_per_day}
                            hint={t('0 is no limit. Requests waiting for an answer count.')}
                        >
                            <input
                                id="max_per_day"
                                type="number"
                                inputMode="numeric"
                                min={0}
                                max={100}
                                value={form.data.max_per_day}
                                onChange={(e) => form.setData('max_per_day', Number(e.target.value))}
                                className={inputClass}
                            />
                        </Field>

                        <Field
                            label={t('Most upcoming bookings per customer')}
                            htmlFor="max_active_per_customer"
                            error={form.errors.max_active_per_customer}
                            hint={t('0 is no limit.')}
                        >
                            <input
                                id="max_active_per_customer"
                                type="number"
                                inputMode="numeric"
                                min={0}
                                max={20}
                                value={form.data.max_active_per_customer}
                                onChange={(e) => form.setData('max_active_per_customer', Number(e.target.value))}
                                className={inputClass}
                            />
                        </Field>

                        <Field
                            label={t('Customers can book up to')}
                            htmlFor="booking_horizon_days"
                            error={form.errors.booking_horizon_days}
                        >
                            <select
                                id="booking_horizon_days"
                                value={form.data.booking_horizon_days}
                                onChange={(e) => form.setData('booking_horizon_days', Number(e.target.value))}
                                className={inputClass}
                            >
                                {withCurrent(horizonChoices, settings.booking_horizon_days).map((days) => (
                                    <option key={days} value={days}>
                                        {t(':days days ahead', { days })}
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field
                            label={t('Reminder for customers you book for')}
                            htmlFor="default_reminder_minutes"
                            error={form.errors.default_reminder_minutes}
                            hint={t(
                                'An email reminder for customers with a verified account whose appointment you book yourself.',
                            )}
                            wide
                        >
                            <select
                                id="default_reminder_minutes"
                                value={form.data.default_reminder_minutes}
                                onChange={(e) => form.setData('default_reminder_minutes', Number(e.target.value))}
                                className={inputClass}
                            >
                                <option value={0}>{t('No reminder')}</option>
                                {withCurrent(reminderChoices, settings.default_reminder_minutes)
                                    .filter((minutes) => minutes !== 0)
                                    .map((minutes) => (
                                        <option key={minutes} value={minutes}>
                                            {reminderLabel(t, minutes)}
                                        </option>
                                    ))}
                            </select>
                        </Field>
                    </FormSection>

                    <FormSection
                        title={t('Notifications')}
                        description={t(
                            'How you are told about appointments. Notifications on the website are always on.',
                        )}
                    >
                        <Wide>
                            <fieldset aria-describedby={form.errors.notify_by ? 'notify-by-error' : undefined}>
                                <legend className="sr-only">{t('How you are told about appointments')}</legend>
                                {(
                                    [
                                        ['email', t('Email only')],
                                        ['email_sms', t('Email and SMS')],
                                        ['sms', t('SMS only')],
                                    ] as [NotifyBy, string][]
                                ).map(([value, label]) => (
                                    <label key={value} className={radioClass}>
                                        <input
                                            type="radio"
                                            name="notify_by"
                                            value={value}
                                            checked={form.data.notify_by === value}
                                            onChange={() => form.setData('notify_by', value)}
                                            className="mt-1 size-5 accent-lapis"
                                        />
                                        {label}
                                    </label>
                                ))}
                            </fieldset>

                            {form.errors.notify_by && (
                                <p id="notify-by-error" role="alert" className="mt-2 text-sm font-semibold text-danger">
                                    {form.errors.notify_by}
                                </p>
                            )}
                        </Wide>

                        {usesSms && !sms_ready && (
                            <Wide>
                                <Notice tone="warning">
                                    {t(
                                        'Text messages are not switched on yet. Until they are, you will get email instead.',
                                    )}
                                </Notice>
                            </Wide>
                        )}

                        {usesSms && (
                            <Wide>
                                <fieldset>
                                    <legend className="mb-1 text-base font-semibold">{t('Send SMS to')}</legend>
                                    {(
                                        [
                                            ['business', t('My business phone')],
                                            ['profile', t('My profile phone')],
                                        ] as [PhoneSource, string][]
                                    ).map(([value, label]) => {
                                        const target = sms_phones[value];
                                        const usable = target.Number !== '';

                                        return (
                                            <label key={value} className={radioClass}>
                                                <input
                                                    type="radio"
                                                    name="sms_phone_source"
                                                    value={value}
                                                    checked={form.data.sms_phone_source === value}
                                                    disabled={!usable}
                                                    aria-describedby={`${value}-phone-note`}
                                                    onChange={() => form.setData('sms_phone_source', value)}
                                                    className="mt-1 size-5 accent-lapis"
                                                />
                                                <span>
                                                    {label}
                                                    <span
                                                        id={`${value}-phone-note`}
                                                        className="block text-sm text-muted"
                                                    >
                                                        {usable ? (
                                                            <bdi dir="ltr">{target.Number}</bdi>
                                                        ) : (
                                                            <>
                                                                {reasons[target.Problem]}{' '}
                                                                <Link
                                                                    href="/profile"
                                                                    className="font-semibold text-lapis underline"
                                                                >
                                                                    {t('Open profile')}
                                                                </Link>
                                                            </>
                                                        )}
                                                    </span>
                                                </span>
                                            </label>
                                        );
                                    })}
                                </fieldset>
                            </Wide>
                        )}
                    </FormSection>

                    <div className="flex flex-wrap gap-3 border-t border-line pt-8">
                        <Button type="submit" disabled={form.processing} className="flex-1">
                            {form.processing ? t('Saving...') : t('Save settings')}
                        </Button>

                        <Link href="/vendor" className={buttonClass('secondary')}>
                            {t('Back to vendor')}
                        </Link>
                    </div>
                </form>

                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        if (paused) {
                            pauseForm.delete('/vendor/pause', { preserveScroll: true });
                        } else {
                            pauseForm.post('/vendor/pause', { preserveScroll: true });
                        }
                    }}
                >
                    <FormSection title={t('Pause my business')}>
                        <Wide>
                            {paused ? (
                                <>
                                    <Notice tone="warning">
                                        {t('Your business is paused since :date', {
                                            date: new Date(paused_at).toLocaleDateString(locale, {
                                                dateStyle: 'long',
                                            }),
                                        })}
                                    </Notice>
                                    <Button type="submit" disabled={pauseForm.processing} className="mt-4">
                                        {t('Resume my business')}
                                    </Button>
                                </>
                            ) : (
                                <>
                                    <p className="text-base text-muted">
                                        {t(
                                            'Hide your business and close it to booking. You can only pause when nobody is booked.',
                                        )}
                                    </p>
                                    <Button
                                        type="submit"
                                        variant="secondary"
                                        disabled={pauseForm.processing}
                                        className="mt-4"
                                    >
                                        {t('Pause my business')}
                                    </Button>
                                    {pauseForm.errors.pause && (
                                        <Notice tone="error" className="mt-4">
                                            {pauseForm.errors.pause}
                                        </Notice>
                                    )}
                                </>
                            )}
                        </Wide>
                    </FormSection>
                </form>

                <section aria-labelledby="ical-heading" className="mt-10 border-t border-line pt-8">
                    <h2 id="ical-heading" className="font-display text-2xl font-bold">
                        {t('Calendar address')}
                    </h2>
                    <p className="mt-2 text-base text-muted">
                        {t(
                            "Add this address to Google Calendar, Apple Calendar or Outlook to see your appointments there. It shows your customers' first names only, never phones, emails or notes. Anyone who has the address can read it, so keep it private.",
                        )}
                    </p>

                    {ical_url ? (
                        <>
                            <Field label={t('Your calendar address')} htmlFor="ical-url">
                                <input
                                    id="ical-url"
                                    readOnly
                                    value={ical_url}
                                    onFocus={(e) => e.currentTarget.select()}
                                    className={inputClass}
                                />
                            </Field>
                            <div className="mt-3 flex flex-wrap gap-3">
                                <Button
                                    variant="secondary"
                                    onClick={() => {
                                        if (window.confirm(t('The old address stops working. Continue?'))) {
                                            router.post('/vendor/ical');
                                        }
                                    }}
                                >
                                    {t('Make a new address')}
                                </Button>
                                <Button variant="secondary" onClick={() => router.delete('/vendor/ical')}>
                                    {t('Turn off')}
                                </Button>
                            </div>
                        </>
                    ) : (
                        <Button className="mt-4" onClick={() => router.post('/vendor/ical')}>
                            {t('Create a calendar address')}
                        </Button>
                    )}
                </section>
            </Sheet>
        </AppLayout>
    );
}
