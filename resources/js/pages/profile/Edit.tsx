import CountrySelect from '../../components/CountrySelect';
import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { ChangeEvent, SyntheticEvent } from 'react';

import {
    Avatar,
    Button,
    ConfirmDialog,
    Field,
    FormSection,
    inputClass,
    Notice,
    Sheet,
    Wide,
} from '../../components/ui';
import { TabList, TabPanel } from '../../components/Tabs';
import AppLayout from '../../layouts/AppLayout';
import { useTranslate } from '../../lib/i18n';

type Country = {
    id: number;
    country_name: string;
    country_code: string;
    phone_extension: string;
};

type Language = {
    id: number;
    name: string;
    code: string;
};

type Profile = {
    phone: string | null;
    street: string | null;
    area: string | null;
    city: string | null;
    postal_code: string | null;
    language_id: number | null;
};

type EditProps = {
    user: {
        name: string;
        email: string;
        country_id: number | null;
    };
    profile: Profile | null;
    picture_url: string | null;
    countries: Country[];
    languages: Language[];
    /** The newest copy of the user's data that is on its way or can still be downloaded. */
    data_export: { id: number; status: 'pending' | 'ready' | 'failed' } | null;
};

export default function Edit({ user, profile, picture_url, countries, languages, data_export }: EditProps) {
    const { status } = usePage<{ status?: string | null }>().props;

    const form = useForm<{
        name: string;
        email: string;
        country_id: string;
        phone: string;
        street: string;
        area: string;
        city: string;
        postal_code: string;
        language_id: string;
        picture: File | null;
        current_password: string;
    }>({
        name: user.name,
        email: user.email,
        country_id: user.country_id ? String(user.country_id) : '',
        phone: profile?.phone ?? '',
        street: profile?.street ?? '',
        area: profile?.area ?? '',
        city: profile?.city ?? '',
        postal_code: profile?.postal_code ?? '',
        language_id: profile?.language_id ? String(profile.language_id) : '',
        picture: null,
        current_password: '',
    });

    const password = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });

    const deletion = useForm({ password: '' });
    const [confirmingDeletion, setConfirmingDeletion] = useState(false);
    const t = useTranslate();
    const pictureInput = useRef<HTMLInputElement>(null);
    const [previewUrl, setPreviewUrl] = useState<string | null>(null);

    useEffect(() => {
        if (!form.data.picture) {
            setPreviewUrl(null);
            return;
        }

        const url = URL.createObjectURL(form.data.picture);
        setPreviewUrl(url);

        return () => URL.revokeObjectURL(url);
    }, [form.data.picture]);

    const prefix = countries.find((c) => String(c.id) === form.data.country_id)?.phone_extension;

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post('/profile', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                form.setData('picture', null);
                if (pictureInput.current) {
                    pictureInput.current.value = '';
                }
            },
        });
    };

    const submitPassword = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        password.put('/profile/password', {
            preserveScroll: true,
            onSuccess: () => password.reset(),
        });
    };

    const submitDeletion = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        setConfirmingDeletion(true);
    };

    const deleteAccount = () => {
        deletion.delete('/account', {
            preserveScroll: true,
            onFinish: () => setConfirmingDeletion(false),
        });
    };

    const pickPicture = (e: ChangeEvent<HTMLInputElement>) => {
        form.setData('picture', e.target.files?.[0] ?? null);
    };

    const { errors } = form;

    const tabs = [
        { id: 'personal', label: t('Personal information') },
        { id: 'contact', label: t('Contact') },
        { id: 'password', label: t('Password') },
        { id: 'data', label: t('My data') },
        { id: 'delete', label: t('Delete account') },
    ];
    const [tab, setTab] = useState('personal');

    const emailChanged = form.data.email.trim().toLowerCase() !== user.email;

    const failureKey = [errors, password.errors, deletion.errors].map((e) => Object.keys(e).join(',')).join('|');

    // An error in a tab nobody is looking at would be invisible, so open the first tab that has one.
    useEffect(() => {
        const failing = [
            ['personal', ['picture', 'name', 'email', 'current_password', 'language_id']],
            ['contact', ['country_id', 'phone', 'street', 'area', 'city', 'postal_code']],
            ['password', Object.keys(password.errors)],
            ['delete', Object.keys(deletion.errors)],
        ] as const;
        const source = (id: string) =>
            id === 'password' ? password.errors : id === 'delete' ? deletion.errors : errors;
        const first = failing.find(([id, keys]) => keys.some((key) => key in source(id)));
        if (first) {
            setTab(first[0]);
        }
    }, [failureKey]); // eslint-disable-line react-hooks/exhaustive-deps

    const saves = tab === 'personal' || tab === 'contact';

    return (
        <AppLayout width="form">
            <Head title={t('Profile')} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{t('Profile')}</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <div className="mt-8">
                <TabList tabs={tabs} active={tab} onChange={setTab} label={t('Profile')} />
            </div>

            <Sheet className="rounded-t-none border-t-0">
                <form onSubmit={submit} hidden={!saves} noValidate>
                    <TabPanel id="personal" active={tab}>
                        <div className="grid gap-5 sm:grid-cols-2">
                            <Wide>
                                <div className="flex items-center gap-4">
                                    <Avatar src={previewUrl ?? picture_url} name={user.name} size="lg" />

                                    <div className="min-w-0 flex-1">
                                        <Field label={t('Profile picture')} htmlFor="picture" error={errors.picture}>
                                            <input
                                                id="picture"
                                                ref={pictureInput}
                                                type="file"
                                                accept="image/*"
                                                onChange={pickPicture}
                                                className="block w-full text-sm file:me-3 file:min-h-10 file:cursor-pointer file:rounded-lg file:border file:border-edge file:bg-white file:px-3 file:font-semibold"
                                            />
                                        </Field>

                                        {picture_url && !form.data.picture && (
                                            <Button
                                                size="sm"
                                                variant="secondary"
                                                className="mt-3"
                                                onClick={() =>
                                                    router.delete('/profile/picture', { preserveScroll: true })
                                                }
                                            >
                                                {t('Remove picture')}
                                            </Button>
                                        )}
                                    </div>
                                </div>
                            </Wide>

                            <Field label={t('Full name')} htmlFor="name" error={errors.name}>
                                <input
                                    id="name"
                                    type="text"
                                    autoComplete="name"
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    className={inputClass}
                                    required
                                />
                            </Field>

                            <Field
                                label={t('Email')}
                                htmlFor="email"
                                error={errors.email}
                                hint={
                                    emailChanged
                                        ? t("Changing your email means you'll need to verify the new address.")
                                        : undefined
                                }
                            >
                                <input
                                    id="email"
                                    type="email"
                                    dir="ltr"
                                    autoComplete="email"
                                    value={form.data.email}
                                    onChange={(e) => form.setData('email', e.target.value)}
                                    className={inputClass}
                                    required
                                />
                            </Field>

                            {emailChanged && (
                                <Field
                                    label={t('Current password')}
                                    htmlFor="email_current_password"
                                    error={errors.current_password}
                                    hint={t('Enter your password to confirm the new email.')}
                                >
                                    <input
                                        id="email_current_password"
                                        type="password"
                                        autoComplete="current-password"
                                        value={form.data.current_password}
                                        onChange={(e) => form.setData('current_password', e.target.value)}
                                        className={inputClass}
                                        required
                                    />
                                </Field>
                            )}

                            <Field label={t('Preferred language')} htmlFor="language_id" error={errors.language_id}>
                                <select
                                    id="language_id"
                                    value={form.data.language_id}
                                    onChange={(e) => form.setData('language_id', e.target.value)}
                                    className={inputClass}
                                >
                                    <option value="">{t('No preference')}</option>
                                    {languages.map((language) => (
                                        <option key={language.id} value={language.id}>
                                            {language.name}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                        </div>
                    </TabPanel>

                    <TabPanel id="contact" active={tab}>
                        <FormSection title={t('Contact')}>
                            <Field label={t('Country')} htmlFor="country_id" error={errors.country_id}>
                                <CountrySelect
                                    id="country_id"
                                    countries={countries}
                                    value={form.data.country_id}
                                    onChange={(value) => form.setData('country_id', value)}
                                    required
                                />
                            </Field>

                            <Field label={t('Phone number')} htmlFor="phone" error={errors.phone}>
                                <div dir="ltr" className="flex">
                                    <span className="inline-flex min-w-14 items-center justify-center rounded-s-lg border border-e-0 border-edge bg-paper px-3 font-semibold">
                                        {prefix ?? '+'}
                                    </span>
                                    <input
                                        id="phone"
                                        type="tel"
                                        dir="ltr"
                                        inputMode="numeric"
                                        autoComplete="tel-national"
                                        value={form.data.phone}
                                        onChange={(e) => form.setData('phone', e.target.value)}
                                        className={`${inputClass} rounded-s-none`}
                                        placeholder={t('Without the country prefix')}
                                    />
                                </div>
                            </Field>
                        </FormSection>

                        <FormSection title={t('Address')} description={t('Optional.')}>
                            <Field label={t('Street & number')} htmlFor="street" error={errors.street} wide>
                                <input
                                    id="street"
                                    type="text"
                                    autoComplete="street-address"
                                    value={form.data.street}
                                    onChange={(e) => form.setData('street', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>

                            <Field label={t('Area')} htmlFor="area" error={errors.area}>
                                <input
                                    id="area"
                                    type="text"
                                    value={form.data.area}
                                    onChange={(e) => form.setData('area', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>

                            <Field label={t('City')} htmlFor="city" error={errors.city}>
                                <input
                                    id="city"
                                    type="text"
                                    autoComplete="address-level2"
                                    value={form.data.city}
                                    onChange={(e) => form.setData('city', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>

                            <Field label={t('Postal code')} htmlFor="postal_code" error={errors.postal_code}>
                                <input
                                    id="postal_code"
                                    type="text"
                                    autoComplete="postal-code"
                                    value={form.data.postal_code}
                                    onChange={(e) => form.setData('postal_code', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>
                        </FormSection>
                    </TabPanel>

                    <div className="mt-8 border-t border-line pt-8">
                        <Button type="submit" block disabled={form.processing}>
                            {form.processing ? t('Saving...') : t('Save profile')}
                        </Button>
                    </div>
                </form>

                <TabPanel id="password" active={tab}>
                    <form onSubmit={submitPassword}>
                        <p className="mb-5 text-sm text-muted">
                            {t('You need your current password to set a new one.')}
                        </p>
                        <div className="grid gap-5 sm:grid-cols-2">
                            <Field
                                label={t('Current password')}
                                htmlFor="current_password"
                                error={password.errors.current_password}
                            >
                                <input
                                    id="current_password"
                                    type="password"
                                    autoComplete="current-password"
                                    value={password.data.current_password}
                                    onChange={(e) => password.setData('current_password', e.target.value)}
                                    className={inputClass}
                                    required
                                />
                            </Field>

                            <Field label={t('New password')} htmlFor="password" error={password.errors.password}>
                                <input
                                    id="password"
                                    type="password"
                                    autoComplete="new-password"
                                    value={password.data.password}
                                    onChange={(e) => password.setData('password', e.target.value)}
                                    className={inputClass}
                                    required
                                />
                            </Field>

                            <Field label={t('Confirm new password')} htmlFor="password_confirmation">
                                <input
                                    id="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    value={password.data.password_confirmation}
                                    onChange={(e) => password.setData('password_confirmation', e.target.value)}
                                    className={inputClass}
                                    required
                                />
                            </Field>

                            <Wide>
                                <Button type="submit" block disabled={password.processing}>
                                    {password.processing ? t('Updating...') : t('Update password')}
                                </Button>
                            </Wide>
                        </div>
                    </form>
                </TabPanel>

                <TabPanel id="data" active={tab}>
                    <p className="mb-5 text-sm text-muted">
                        {t(
                            'You can get a copy of your profile, appointments, reviews, ratings and notifications as a file. We email you when it is ready, and the file is deleted after 24 hours.',
                        )}
                    </p>
                    {data_export?.status === 'ready' && (
                        <p className="mb-5">
                            <a
                                href={`/profile/export/${data_export.id}`}
                                className="font-semibold text-lapis underline"
                            >
                                {t('Download my data')}
                            </a>
                        </p>
                    )}
                    {data_export?.status === 'pending' && (
                        <p className="mb-5 text-base text-muted">{t('Your data is being collected.')}</p>
                    )}
                    {data_export?.status === 'failed' && (
                        <p className="mb-5 text-base text-danger">
                            {t('We could not collect your data. Please try again.')}
                        </p>
                    )}
                    <Button onClick={() => router.post('/profile/export')}>
                        {data_export?.status === 'failed' ? t('Try again') : t('Request a copy of my data')}
                    </Button>
                </TabPanel>

                <TabPanel id="delete" active={tab}>
                    <form onSubmit={submitDeletion}>
                        <p className="mb-5 text-sm text-muted">
                            {t("Permanently removes your account, profile and vendor. This can't be undone.")}
                        </p>
                        <div className="grid gap-5 sm:grid-cols-2">
                            <Field label={t('Password')} htmlFor="delete_password" error={deletion.errors.password}>
                                <input
                                    id="delete_password"
                                    type="password"
                                    autoComplete="current-password"
                                    value={deletion.data.password}
                                    onChange={(e) => deletion.setData('password', e.target.value)}
                                    className={inputClass}
                                    required
                                />
                            </Field>

                            <Wide>
                                <Button type="submit" variant="danger" block disabled={deletion.processing}>
                                    {deletion.processing ? t('Deleting...') : t('Delete my account')}
                                </Button>
                            </Wide>
                        </div>
                    </form>
                </TabPanel>
            </Sheet>

            <ConfirmDialog
                open={confirmingDeletion}
                title={t('Delete your account?')}
                description={t("This permanently removes your account, profile and vendor. This can't be undone.")}
                confirmLabel={t('Yes, delete my account')}
                processing={deletion.processing}
                onConfirm={deleteAccount}
                onCancel={() => setConfirmingDeletion(false)}
            />
        </AppLayout>
    );
}
