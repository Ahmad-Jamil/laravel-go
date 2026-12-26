import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, FormSection, Notice, Sheet, Wide } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';

type NotifyBy = 'email' | 'email_sms' | 'sms';
type PhoneSource = 'business' | 'profile';

/** Where SMS would go for one phone: the full number, or what is missing ('phone', 'country' or 'invalid'). */
type SmsTarget = { Number: string; Problem: '' | 'phone' | 'country' | 'invalid' };

type SettingsProps = {
    settings: {
        show_contact: boolean;
        booking_enabled: boolean;
        notify_by: NotifyBy;
        sms_phone_source: PhoneSource;
    };
    sms_phones: Record<PhoneSource, SmsTarget>;
    /** False until an SMS provider is set up. */
    sms_ready: boolean;
};

const radioClass = 'flex min-h-10 items-start gap-3 text-base has-[:disabled]:text-muted';

export default function Settings({ settings, sms_phones, sms_ready }: SettingsProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;
    const form = useForm(settings);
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
                        </Wide>
                    </FormSection>

                    <FormSection title={t('Booking')} description={t('Let customers request appointments with you.')}>
                        <Wide>
                            <label className="flex min-h-10 items-center gap-3 text-base">
                                <input
                                    type="checkbox"
                                    checked={form.data.booking_enabled}
                                    onChange={(e) => form.setData('booking_enabled', e.target.checked)}
                                    className="size-5 accent-lapis"
                                />
                                {t('Enable booking')}
                            </label>
                        </Wide>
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
            </Sheet>
        </AppLayout>
    );
}
