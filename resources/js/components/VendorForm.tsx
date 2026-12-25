import { Link, useForm } from '@inertiajs/react';
import type { ChangeEvent, ReactNode, SyntheticEvent } from 'react';

import type { Category, Country, Language, Vendor } from '../types/vendor';

type Props = {
    vendor: Vendor | null;
    logoUrl: string | null;
    sinMasked: string | null;
    categories: Category[];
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
    htmlFor?: string;
    error?: string;
    children: ReactNode;
}) {
    return (
        <div>
            <label htmlFor={htmlFor} className="mb-1 block text-sm font-medium text-gray-700">
                {label}
            </label>
            {children}
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </div>
    );
}

export default function VendorForm({ vendor, logoUrl, sinMasked, categories, countries, languages }: Props) {
    const editing = vendor !== null;

    const form = useForm<{
        name: string;
        type: string;
        category_id: string;
        country_id: string;
        email: string;
        phone: string;
        street: string;
        area: string;
        city: string;
        postal_code: string;
        sin: string;
        clear_sin: boolean;
        language_ids: number[];
        logo: File | null;
    }>({
        name: vendor?.name ?? '',
        type: vendor?.type ?? 'company',
        category_id: vendor ? String(vendor.category_id) : '',
        country_id: vendor ? String(vendor.country_id) : '',
        email: vendor?.email ?? '',
        phone: vendor?.phone ?? '',
        street: vendor?.street ?? '',
        area: vendor?.area ?? '',
        city: vendor?.city ?? '',
        postal_code: vendor?.postal_code ?? '',
        sin: '',
        clear_sin: false,
        language_ids: vendor?.languages?.map((language) => language.id) ?? [],
        logo: null,
    });

    const { data, setData, errors } = form;
    const prefix = countries.find((c) => String(c.id) === data.country_id)?.phone_extension;
    const emailChanged = editing && data.email.trim().toLowerCase() !== vendor.email;

    const toggleLanguage = (id: number) => {
        setData(
            'language_ids',
            data.language_ids.includes(id)
                ? data.language_ids.filter((current) => current !== id)
                : [...data.language_ids, id],
        );
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.post(editing ? '/vendor/update' : '/vendor', { forceFormData: true, preserveScroll: true });
    };

    return (
        <form onSubmit={submit} className="space-y-5 rounded-2xl border border-gray-200 bg-white p-8 shadow-sm">
            <div className="flex items-center gap-4">
                {logoUrl ? (
                    <img src={logoUrl} alt="Logo" className="h-16 w-16 rounded-lg object-cover" />
                ) : (
                    <div className="flex h-16 w-16 items-center justify-center rounded-lg bg-gray-100 text-xl font-semibold text-gray-400">
                        {data.name.charAt(0).toUpperCase() || '?'}
                    </div>
                )}

                <div className="flex-1">
                    <Field label="Logo" htmlFor="logo" error={errors.logo}>
                        <input
                            id="logo"
                            type="file"
                            accept="image/*"
                            onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                setData('logo', e.target.files?.[0] ?? null)
                            }
                            className="block w-full text-sm text-gray-600"
                        />
                    </Field>
                </div>
            </div>

            <Field label="Business name" htmlFor="name" error={errors.name}>
                <input
                    id="name"
                    type="text"
                    value={data.name}
                    onChange={(e) => setData('name', e.target.value)}
                    className={inputClass}
                    required
                />
            </Field>

            <div className="grid gap-5 sm:grid-cols-2">
                <Field label="Type" htmlFor="type" error={errors.type}>
                    <select
                        id="type"
                        value={data.type}
                        onChange={(e) => setData('type', e.target.value)}
                        className={inputClass}
                    >
                        <option value="company">Company</option>
                        <option value="individual">Individual</option>
                    </select>
                </Field>

                <Field label="Category" htmlFor="category_id" error={errors.category_id}>
                    <select
                        id="category_id"
                        value={data.category_id}
                        onChange={(e) => setData('category_id', e.target.value)}
                        className={inputClass}
                        required
                    >
                        <option value="">Select a category</option>
                        {categories.map((category) => (
                            <option key={category.id} value={category.id}>
                                {category.name}
                            </option>
                        ))}
                    </select>
                </Field>
            </div>

            <Field label="Working country" htmlFor="country_id" error={errors.country_id}>
                <select
                    id="country_id"
                    value={data.country_id}
                    onChange={(e) => setData('country_id', e.target.value)}
                    className={inputClass}
                    required
                >
                    <option value="">Select a country</option>
                    {countries.map((country) => (
                        <option key={country.id} value={country.id}>
                            {country.country_name} ({country.country_code})
                        </option>
                    ))}
                </select>
            </Field>

            <Field label="Business email" htmlFor="email" error={errors.email}>
                <input
                    id="email"
                    type="email"
                    value={data.email}
                    onChange={(e) => setData('email', e.target.value)}
                    className={inputClass}
                    required
                />
                {emailChanged ? (
                    <p className="mt-1 text-sm text-amber-600">
                        Changing the business email deactivates the vendor until the new address is verified.
                    </p>
                ) : (
                    !editing && (
                        <p className="mt-1 text-sm text-gray-500">
                            We'll send a link to verify it. The vendor stays pending until you do.
                        </p>
                    )
                )}
            </Field>

            <Field label="Business phone" htmlFor="phone" error={errors.phone}>
                <div className="flex">
                    <span className="inline-flex items-center rounded-l-lg border border-r-0 border-gray-300 bg-gray-50 px-3 text-sm text-gray-600">
                        {prefix ?? '+'}
                    </span>
                    <input
                        id="phone"
                        type="tel"
                        inputMode="numeric"
                        value={data.phone}
                        onChange={(e) => setData('phone', e.target.value)}
                        className={`${inputClass} rounded-l-none`}
                        placeholder="Without the country prefix"
                        required
                    />
                </div>
            </Field>

            <Field label="Spoken languages" error={errors.language_ids ?? errors['language_ids.0' as keyof typeof errors]}>
                <div className="flex flex-wrap gap-4">
                    {languages.map((language) => (
                        <label key={language.id} className="flex items-center gap-2 text-sm text-gray-700">
                            <input
                                type="checkbox"
                                checked={data.language_ids.includes(language.id)}
                                onChange={() => toggleLanguage(language.id)}
                                className="h-4 w-4 rounded border-gray-300 text-indigo-600"
                            />
                            {language.name}
                        </label>
                    ))}
                </div>
            </Field>

            <h2 className="pt-2 text-lg font-semibold text-gray-900">Address</h2>

            <Field label="Street & number" htmlFor="street" error={errors.street}>
                <input
                    id="street"
                    type="text"
                    value={data.street}
                    onChange={(e) => setData('street', e.target.value)}
                    className={inputClass}
                />
            </Field>

            <div className="grid gap-5 sm:grid-cols-3">
                <Field label="Area" htmlFor="area" error={errors.area}>
                    <input
                        id="area"
                        type="text"
                        value={data.area}
                        onChange={(e) => setData('area', e.target.value)}
                        className={inputClass}
                    />
                </Field>

                <Field label="City" htmlFor="city" error={errors.city}>
                    <input
                        id="city"
                        type="text"
                        value={data.city}
                        onChange={(e) => setData('city', e.target.value)}
                        className={inputClass}
                    />
                </Field>

                <Field label="Postal code" htmlFor="postal_code" error={errors.postal_code}>
                    <input
                        id="postal_code"
                        type="text"
                        value={data.postal_code}
                        onChange={(e) => setData('postal_code', e.target.value)}
                        className={inputClass}
                    />
                </Field>
            </div>

            <Field label="SIN (optional)" htmlFor="sin" error={errors.sin}>
                <input
                    id="sin"
                    type="text"
                    autoComplete="off"
                    value={data.sin}
                    onChange={(e) => setData('sin', e.target.value)}
                    className={inputClass}
                    disabled={data.clear_sin}
                    placeholder={sinMasked ? `${sinMasked} (leave empty to keep)` : ''}
                />
                {sinMasked && (
                    <label className="mt-2 flex items-center gap-2 text-sm text-gray-600">
                        <input
                            type="checkbox"
                            checked={data.clear_sin}
                            onChange={(e) => setData('clear_sin', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300"
                        />
                        Remove the stored SIN
                    </label>
                )}
            </Field>

            <div className="flex gap-3">
                <button
                    type="submit"
                    disabled={form.processing}
                    className="flex-1 rounded-lg bg-indigo-600 px-4 py-3 font-semibold text-white hover:bg-indigo-700 disabled:opacity-50"
                >
                    {form.processing ? 'Saving...' : editing ? 'Save vendor' : 'Create vendor'}
                </button>

                <Link
                    href="/vendor"
                    className="rounded-lg border border-gray-300 px-4 py-3 font-semibold text-gray-700 hover:bg-gray-50"
                >
                    Cancel
                </Link>
            </div>
        </form>
    );
}
