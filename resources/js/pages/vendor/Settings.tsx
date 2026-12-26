import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, buttonClass, FormSection, Notice, Sheet, Wide } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';

type SettingsProps = {
    settings: {
        show_contact: boolean;
        booking_enabled: boolean;
    };
};

export default function Settings({ settings }: SettingsProps) {
    const t = useTranslate();
    const { status } = usePage<{ status?: string | null }>().props;
    const form = useForm(settings);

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
