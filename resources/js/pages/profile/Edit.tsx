import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { ChangeEvent, SyntheticEvent } from 'react';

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

const inputClass =
    'w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm focus:border-indigo-500 focus:ring-2 focus:ring-indigo-200 outline-none';

function Field({
    label,
    htmlFor,
    error,
    children,
}: {
    label: string;
    htmlFor: string;
    error?: string;
    children: React.ReactNode;
}) {
    return (
        <div>
            <label htmlFor={htmlFor} className="block text-sm font-medium text-gray-700 mb-1">
                {label}
            </label>
            {children}
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </div>
    );
}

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
        <>
            <Head title="Profile" />

            <div className="min-h-screen bg-gray-50 px-4 py-12">
                <div className="mx-auto w-full max-w-2xl space-y-8">
                    <div className="flex items-center justify-between">
                        <h1 className="text-3xl font-bold text-gray-900">Your profile</h1>
                        <Link href="/" className="text-sm font-medium text-indigo-600 hover:text-indigo-500">
                            Back to home
                        </Link>
                    </div>

                    {status && (
                        <p className="rounded-lg border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                            {status}
                        </p>
                    )}

                    <form
                        onSubmit={submit}
                        className="space-y-5 rounded-2xl border border-gray-200 bg-white p-8 shadow-sm"
                    >
                        <h2 className="text-lg font-semibold text-gray-900">Personal information</h2>

                        <div className="flex items-center gap-4">
                            {picture_url ? (
                                <img
                                    src={picture_url}
                                    alt="Profile picture"
                                    className="h-16 w-16 rounded-full object-cover"
                                />
                            ) : (
                                <div className="flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 text-xl font-semibold text-gray-400">
                                    {user.name.charAt(0).toUpperCase()}
                                </div>
                            )}

                            <div className="flex-1">
                                <Field label="Profile picture" htmlFor="picture" error={errors.picture}>
                                    <input
                                        id="picture"
                                        type="file"
                                        accept="image/*"
                                        onChange={pickPicture}
                                        className="block w-full text-sm text-gray-600"
                                    />
                                </Field>
                            </div>
                        </div>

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

                        <Field label="Email" htmlFor="email" error={errors.email}>
                            <input
                                id="email"
                                type="email"
                                autoComplete="email"
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                className={inputClass}
                                required
                            />
                            {form.data.email.trim().toLowerCase() !== user.email && (
                                <p className="mt-1 text-sm text-amber-600">
                                    Changing your email means you'll need to verify the new address.
                                </p>
                            )}
                        </Field>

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
                                <span className="inline-flex items-center rounded-l-lg border border-r-0 border-gray-300 bg-gray-50 px-3 text-sm text-gray-600">
                                    {prefix ?? '+'}
                                </span>
                                <input
                                    id="phone"
                                    type="tel"
                                    inputMode="numeric"
                                    autoComplete="tel-national"
                                    value={form.data.phone}
                                    onChange={(e) => form.setData('phone', e.target.value)}
                                    className={`${inputClass} rounded-l-none`}
                                    placeholder="Without the country prefix"
                                />
                            </div>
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

                        <h2 className="pt-2 text-lg font-semibold text-gray-900">Address</h2>

                        <Field label="Street & number" htmlFor="street" error={errors.street}>
                            <input
                                id="street"
                                type="text"
                                autoComplete="street-address"
                                value={form.data.street}
                                onChange={(e) => form.setData('street', e.target.value)}
                                className={inputClass}
                            />
                        </Field>

                        <div className="grid gap-5 sm:grid-cols-3">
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
                        </div>

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="w-full rounded-lg bg-indigo-600 px-4 py-3 font-semibold text-white hover:bg-indigo-700 disabled:opacity-50"
                        >
                            {form.processing ? 'Saving...' : 'Save profile'}
                        </button>
                    </form>

                    <form
                        onSubmit={submitPassword}
                        className="space-y-5 rounded-2xl border border-gray-200 bg-white p-8 shadow-sm"
                    >
                        <h2 className="text-lg font-semibold text-gray-900">Change password</h2>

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

                        <button
                            type="submit"
                            disabled={password.processing}
                            className="w-full rounded-lg bg-gray-900 px-4 py-3 font-semibold text-white hover:bg-gray-800 disabled:opacity-50"
                        >
                            {password.processing ? 'Updating...' : 'Update password'}
                        </button>
                    </form>
                </div>
            </div>
        </>
    );
}
