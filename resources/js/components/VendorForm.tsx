import { Link, useForm } from '@inertiajs/react';
import type { ChangeEvent, SyntheticEvent } from 'react';

import { Avatar, Button, buttonClass, Field, FormSection, inputClass, Sheet, Wide } from './ui';

import type { Category, Country, Language, Vendor } from '../types/vendor';

type Props = {
    vendor: Vendor | null;
    logoUrl: string | null;
    sinMasked: string | null;
    categories: Category[];
    countries: Country[];
    languages: Language[];
};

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
        <Sheet>
            <form onSubmit={submit}>
                <FormSection title="Business" description="How customers will see you.">
                    <Wide>
                        <div className="flex items-center gap-4">
                            <Avatar src={logoUrl} name={data.name || '?'} size="lg" shape="square" />

                            <div className="min-w-0 flex-1">
                                <Field label="Logo" htmlFor="logo" error={errors.logo}>
                                    <input
                                        id="logo"
                                        type="file"
                                        accept="image/*"
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            setData('logo', e.target.files?.[0] ?? null)
                                        }
                                        className="block w-full text-sm file:me-3 file:min-h-10 file:cursor-pointer file:rounded-lg file:border file:border-edge file:bg-white file:px-3 file:font-semibold"
                                    />
                                </Field>
                            </div>
                        </div>
                    </Wide>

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

                    <fieldset className="sm:col-span-2">
                        <legend className="mb-1.5 text-base font-semibold">Spoken languages</legend>
                        <div className="flex flex-wrap gap-x-6 gap-y-2">
                            {languages.map((language) => (
                                <label key={language.id} className="flex min-h-10 items-center gap-2 text-base">
                                    <input
                                        type="checkbox"
                                        checked={data.language_ids.includes(language.id)}
                                        onChange={() => toggleLanguage(language.id)}
                                        className="size-5 accent-lapis"
                                    />
                                    {language.name}
                                </label>
                            ))}
                        </div>
                        {(errors.language_ids ?? errors['language_ids.0' as keyof typeof errors]) && (
                            <p role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                                {errors.language_ids ?? errors['language_ids.0' as keyof typeof errors]}
                            </p>
                        )}
                    </fieldset>
                </FormSection>

                <FormSection title="Contact">
                    <Field
                        label="Business email"
                        htmlFor="email"
                        error={errors.email}
                        wide
                        hint={
                            emailChanged
                                ? 'Changing the business email deactivates the vendor until the new address is verified.'
                                : !editing
                                  ? "We'll send a link to verify it. The vendor stays pending until you do."
                                  : undefined
                        }
                    >
                        <input
                            id="email"
                            type="email"
                            value={data.email}
                            onChange={(e) => setData('email', e.target.value)}
                            className={inputClass}
                            required
                        />
                    </Field>

                    <Field label="Business phone" htmlFor="phone" error={errors.phone}>
                        <div className="flex">
                            <span className="inline-flex min-w-14 items-center justify-center rounded-s-lg border border-e-0 border-edge bg-paper px-3 font-semibold">
                                {prefix ?? '+'}
                            </span>
                            <input
                                id="phone"
                                type="tel"
                                inputMode="numeric"
                                value={data.phone}
                                onChange={(e) => setData('phone', e.target.value)}
                                className={`${inputClass} rounded-s-none`}
                                placeholder="Without the country prefix"
                                required
                            />
                        </div>
                    </Field>
                </FormSection>

                <FormSection title="Address" description="Optional.">
                    <Field label="Street & number" htmlFor="street" error={errors.street} wide>
                        <input
                            id="street"
                            type="text"
                            value={data.street}
                            onChange={(e) => setData('street', e.target.value)}
                            className={inputClass}
                        />
                    </Field>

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
                </FormSection>

                <FormSection title="Tax details" description="Optional. Stored encrypted.">
                    <Field label="SIN" htmlFor="sin" error={errors.sin}>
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
                    </Field>

                    {sinMasked && (
                        <label className="flex min-h-10 items-center gap-2 text-base">
                            <input
                                type="checkbox"
                                checked={data.clear_sin}
                                onChange={(e) => setData('clear_sin', e.target.checked)}
                                className="size-5 accent-lapis"
                            />
                            Remove the stored SIN
                        </label>
                    )}
                </FormSection>

                <div className="flex flex-wrap gap-3 border-t border-line pt-8">
                    <Button type="submit" disabled={form.processing} className="flex-1">
                        {form.processing ? 'Saving...' : editing ? 'Save vendor' : 'Create vendor'}
                    </Button>

                    <Link href="/vendor" className={buttonClass('secondary')}>
                        Cancel
                    </Link>
                </div>
            </form>
        </Sheet>
    );
}
