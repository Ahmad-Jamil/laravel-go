import { Head, useForm, usePage } from '@inertiajs/react';
import type { ChangeEvent, SyntheticEvent } from 'react';

import { Avatar, Button, Field, FormSection, inputClass, Notice, Sheet, Wide } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';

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
};

export default function Edit({ user, profile, picture_url, countries, languages }: EditProps) {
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
    });

    const password = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });

    const prefix = countries.find((c) => String(c.id) === form.data.country_id)?.phone_extension;

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post('/profile', { forceFormData: true, preserveScroll: true });
    };

    const submitPassword = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        password.put('/profile/password', {
            preserveScroll: true,
            onSuccess: () => password.reset(),
        });
    };

    const pickPicture = (e: ChangeEvent<HTMLInputElement>) => {
        form.setData('picture', e.target.files?.[0] ?? null);
    };

    const { errors } = form;

    return (
        <AppLayout width="form">
            <Head title="Profile" />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">Profile</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            <Sheet className="mt-8">
                <form onSubmit={submit}>
                    <FormSection title="Personal information">
                        <Wide>
                            <div className="flex items-center gap-4">
                                <Avatar src={picture_url} name={user.name} size="lg" />

                                <div className="min-w-0 flex-1">
                                    <Field label="Profile picture" htmlFor="picture" error={errors.picture}>
                                        <input
                                            id="picture"
                                            type="file"
                                            accept="image/*"
                                            onChange={pickPicture}
                                            className="block w-full text-sm file:me-3 file:min-h-10 file:cursor-pointer file:rounded-lg file:border file:border-edge file:bg-white file:px-3 file:font-semibold"
                                        />
                                    </Field>
                                </div>
                            </div>
                        </Wide>

                        <Field label="Full name" htmlFor="name" error={errors.name}>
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
                            label="Email"
                            htmlFor="email"
                            error={errors.email}
                            hint={
                                form.data.email.trim().toLowerCase() !== user.email
                                    ? "Changing your email means you'll need to verify the new address."
                                    : undefined
                            }
                        >
                            <input
                                id="email"
                                type="email"
                                autoComplete="email"
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                className={inputClass}
                                required
                            />
                        </Field>

                        <Field label="Preferred language" htmlFor="language_id" error={errors.language_id}>
                            <select
                                id="language_id"
                                value={form.data.language_id}
                                onChange={(e) => form.setData('language_id', e.target.value)}
                                className={inputClass}
                            >
                                <option value="">No preference</option>
                                {languages.map((language) => (
                                    <option key={language.id} value={language.id}>
                                        {language.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                    </FormSection>

                    <FormSection title="Contact">
                        <Field label="Country" htmlFor="country_id" error={errors.country_id}>
                            <select
                                id="country_id"
                                value={form.data.country_id}
                                onChange={(e) => form.setData('country_id', e.target.value)}
                                className={inputClass}
                                required
                            >
                                <option value="">Select your country</option>
                                {countries.map((country) => (
                                    <option key={country.id} value={country.id}>
                                        {country.country_name} ({country.country_code})
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field label="Phone number" htmlFor="phone" error={errors.phone}>
                            <div className="flex">
                                <span className="inline-flex min-w-14 items-center justify-center rounded-s-lg border border-e-0 border-edge bg-paper px-3 font-semibold">
                                    {prefix ?? '+'}
                                </span>
                                <input
                                    id="phone"
                                    type="tel"
                                    inputMode="numeric"
                                    autoComplete="tel-national"
                                    value={form.data.phone}
                                    onChange={(e) => form.setData('phone', e.target.value)}
                                    className={`${inputClass} rounded-s-none`}
                                    placeholder="Without the country prefix"
                                />
                            </div>
                        </Field>
                    </FormSection>

                    <FormSection title="Address" description="Optional.">
                        <Field label="Street & number" htmlFor="street" error={errors.street} wide>
                            <input
                                id="street"
                                type="text"
                                autoComplete="street-address"
                                value={form.data.street}
                                onChange={(e) => form.setData('street', e.target.value)}
                                className={inputClass}
                            />
                        </Field>

                        <Field label="Area" htmlFor="area" error={errors.area}>
                                <input
                                    id="area"
                                    type="text"
                                    value={form.data.area}
                                    onChange={(e) => form.setData('area', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>

                            <Field label="City" htmlFor="city" error={errors.city}>
                                <input
                                    id="city"
                                    type="text"
                                    autoComplete="address-level2"
                                    value={form.data.city}
                                    onChange={(e) => form.setData('city', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>

                            <Field label="Postal code" htmlFor="postal_code" error={errors.postal_code}>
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

                    <div className="border-t border-line pt-8">
                        <Button type="submit" block disabled={form.processing}>
                            {form.processing ? 'Saving...' : 'Save profile'}
                        </Button>
                    </div>
                </form>
            </Sheet>

            <Sheet className="mt-8">
                <form onSubmit={submitPassword}>
                    <FormSection title="Change password" description="You need your current password to set a new one.">
                        <Field
                            label="Current password"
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

                        <Field label="New password" htmlFor="password" error={password.errors.password}>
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

                        <Field label="Confirm new password" htmlFor="password_confirmation">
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
                                {password.processing ? 'Updating...' : 'Update password'}
                            </Button>
                        </Wide>
                    </FormSection>
                </form>
            </Sheet>
        </AppLayout>
    );
}
