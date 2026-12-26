import { Link, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { ChangeEvent, ReactNode, SyntheticEvent } from 'react';

import { useTranslate } from '../lib/i18n';
import { TabList, TabPanel } from './Tabs';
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

type PanelProps = { id: string; label: string; editing: boolean; tab: string; children: ReactNode };

/** One group of fields: a tab when creating, a titled section on one long page when editing. */
function Panel({ id, label, editing, tab, children }: PanelProps) {
    if (!editing) {
        return (
            <TabPanel id={id} active={tab}>
                {children}
            </TabPanel>
        );
    }

    return (
        <section
            id={id}
            aria-labelledby={`${id}-title`}
            className="scroll-mt-24 border-t border-line py-8 first:border-t-0 first:pt-0"
        >
            <h2 id={`${id}-title`} className="mb-4 font-display text-2xl font-bold">
                {label}
            </h2>
            {children}
        </section>
    );
}

export default function VendorForm({ vendor, logoUrl, sinMasked, categories, countries, languages }: Props) {
    const t = useTranslate();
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
        description: string;
        services: string[];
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
        description: vendor?.description ?? '',
        services: vendor?.services?.map((service) => service.name) ?? [],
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

    const setService = (index: number, name: string) => {
        setData(
            'services',
            data.services.map((current, i) => (i === index ? name : current)),
        );
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form.transform((values) => ({
            ...values,
            services: values.services.map((name) => name.trim()).filter(Boolean),
        }));
        form.post(editing ? '/vendor/update' : '/vendor', { forceFormData: true, preserveScroll: true });
    };

    const tabs = [
        { id: 'business', label: t('Business') },
        { id: 'about', label: t('About') },
        { id: 'contact', label: t('Contact') },
        { id: 'tax', label: t('Tax details') },
    ];
    const [tab, setTab] = useState('business');
    const label = (id: string) => tabs.find((item) => item.id === id)?.label ?? '';

    // Open the first tab that has an error, so none is left hidden.
    const failureKey = Object.keys(errors).join(',');
    useEffect(() => {
        const fields: Record<string, string[]> = {
            business: ['logo', 'name', 'type', 'category_id', 'country_id', 'language_ids'],
            about: ['description', 'services'],
            contact: ['email', 'phone', 'street', 'area', 'city', 'postal_code'],
            tax: ['sin'],
        };
        const failing = tabs.find(({ id }) =>
            Object.keys(errors).some((key) => fields[id].some((field) => key === field || key.startsWith(`${field}.`))),
        );
        if (failing) {
            setTab(failing.id);
            if (editing) {
                document.getElementById(failing.id)?.scrollIntoView({ block: 'start' });
            }
        }
    }, [failureKey]); // eslint-disable-line react-hooks/exhaustive-deps

    const categoryName = categories.find((c) => String(c.id) === data.category_id)?.name;

    const content = (
        <Sheet className={editing ? '' : 'rounded-t-none border-t-0'}>
            <form onSubmit={submit} noValidate={!editing}>
                <Panel id="business" label={label('business')} editing={editing} tab={tab}>
                    <p className="mb-5 text-sm text-muted">{t('How customers will see you.')}</p>
                    <div className="grid gap-5 sm:grid-cols-2">
                        <Wide>
                            <div className="flex items-center gap-4">
                                <Avatar src={logoUrl} name={data.name || '?'} size="lg" shape="square" />

                                <div className="min-w-0 flex-1">
                                    <Field label={t('Logo')} htmlFor="logo" error={errors.logo}>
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

                        <Field label={t('Business name')} htmlFor="name" error={errors.name}>
                            <input
                                id="name"
                                type="text"
                                value={data.name}
                                onChange={(e) => setData('name', e.target.value)}
                                className={inputClass}
                                required
                            />
                        </Field>

                        <Field label={t('Type')} htmlFor="type" error={errors.type}>
                            <select
                                id="type"
                                value={data.type}
                                onChange={(e) => setData('type', e.target.value)}
                                className={inputClass}
                            >
                                <option value="company">{t('Company')}</option>
                                <option value="individual">{t('Individual')}</option>
                            </select>
                        </Field>

                        <Field label={t('Category')} htmlFor="category_id" error={errors.category_id}>
                            <select
                                id="category_id"
                                value={data.category_id}
                                onChange={(e) => setData('category_id', e.target.value)}
                                className={inputClass}
                                required
                            >
                                <option value="">{t('Select a category')}</option>
                                {categories.map((category) => (
                                    <option key={category.id} value={category.id}>
                                        {t(category.name)}
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field label={t('Working country')} htmlFor="country_id" error={errors.country_id}>
                            <select
                                id="country_id"
                                value={data.country_id}
                                onChange={(e) => setData('country_id', e.target.value)}
                                className={inputClass}
                                required
                            >
                                <option value="">{t('Select a country')}</option>
                                {countries.map((country) => (
                                    <option key={country.id} value={country.id}>
                                        {country.country_name} ({country.country_code})
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <fieldset className="sm:col-span-2">
                            <legend className="mb-1.5 text-base font-semibold">{t('Spoken languages')}</legend>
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
                    </div>
                </Panel>

                <Panel id="about" label={label('about')} editing={editing} tab={tab}>
                    <p className="mb-5 text-sm text-muted">{t('What you do and the services you offer.')}</p>
                    <div className="grid gap-5 sm:grid-cols-2">
                        <Field label={t('Description')} htmlFor="description" error={errors.description} wide>
                            <textarea
                                id="description"
                                rows={4}
                                value={data.description}
                                onChange={(e) => setData('description', e.target.value)}
                                className={inputClass}
                            />
                        </Field>

                        <fieldset className="sm:col-span-2">
                            <legend className="mb-1.5 text-base font-semibold">{t('Services offered')}</legend>

                            <ul className="space-y-2">
                                {data.services.map((name, index) => (
                                    <li key={index} className="flex gap-2">
                                        <input
                                            type="text"
                                            aria-label={t('Service')}
                                            value={name}
                                            onChange={(e) => setService(index, e.target.value)}
                                            className={inputClass}
                                        />
                                        <Button
                                            variant="secondary"
                                            onClick={() =>
                                                setData(
                                                    'services',
                                                    data.services.filter((_, i) => i !== index),
                                                )
                                            }
                                        >
                                            {t('Remove')}
                                        </Button>
                                    </li>
                                ))}
                            </ul>

                            {Object.entries(errors)
                                .filter(([key]) => key === 'services' || key.startsWith('services.'))
                                .map(([key, message]) => (
                                    <p key={key} role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                                        {message}
                                    </p>
                                ))}

                            {data.services.length < 20 && (
                                <Button
                                    size="sm"
                                    variant="secondary"
                                    className="mt-3"
                                    onClick={() => setData('services', [...data.services, ''])}
                                >
                                    {t('Add a service')}
                                </Button>
                            )}
                        </fieldset>
                    </div>
                </Panel>

                <Panel id="contact" label={label('contact')} editing={editing} tab={tab}>
                    <FormSection title={t('Contact')}>
                        <Field
                            label={t('Business email')}
                            htmlFor="email"
                            error={errors.email}
                            wide
                            hint={
                                emailChanged
                                    ? t(
                                          'Changing the business email deactivates the vendor until the new address is verified.',
                                      )
                                    : !editing
                                      ? t("We'll send a link to verify it. The vendor stays pending until you do.")
                                      : undefined
                            }
                        >
                            <input
                                id="email"
                                type="email"
                                dir="ltr"
                                value={data.email}
                                onChange={(e) => setData('email', e.target.value)}
                                className={inputClass}
                                required
                            />
                        </Field>

                        <Field label={t('Business phone')} htmlFor="phone" error={errors.phone}>
                            <div dir="ltr" className="flex">
                                <span className="inline-flex min-w-14 items-center justify-center rounded-s-lg border border-e-0 border-edge bg-paper px-3 font-semibold">
                                    {prefix ?? '+'}
                                </span>
                                <input
                                    id="phone"
                                    type="tel"
                                    dir="ltr"
                                    inputMode="numeric"
                                    value={data.phone}
                                    onChange={(e) => setData('phone', e.target.value)}
                                    className={`${inputClass} rounded-s-none`}
                                    placeholder={t('Without the country prefix')}
                                    required
                                />
                            </div>
                        </Field>
                    </FormSection>

                    <FormSection title={t('Address')} description={t('Optional.')}>
                        <Field label={t('Street & number')} htmlFor="street" error={errors.street} wide>
                            <input
                                id="street"
                                type="text"
                                value={data.street}
                                onChange={(e) => setData('street', e.target.value)}
                                className={inputClass}
                            />
                        </Field>

                        <Field label={t('Area')} htmlFor="area" error={errors.area}>
                            <input
                                id="area"
                                type="text"
                                value={data.area}
                                onChange={(e) => setData('area', e.target.value)}
                                className={inputClass}
                            />
                        </Field>

                        <Field label={t('City')} htmlFor="city" error={errors.city}>
                            <input
                                id="city"
                                type="text"
                                value={data.city}
                                onChange={(e) => setData('city', e.target.value)}
                                className={inputClass}
                            />
                        </Field>

                        <Field label={t('Postal code')} htmlFor="postal_code" error={errors.postal_code}>
                            <input
                                id="postal_code"
                                type="text"
                                value={data.postal_code}
                                onChange={(e) => setData('postal_code', e.target.value)}
                                className={inputClass}
                            />
                        </Field>
                    </FormSection>
                </Panel>

                <Panel id="tax" label={label('tax')} editing={editing} tab={tab}>
                    <p className="mb-5 text-sm text-muted">{t('Optional. Stored encrypted.')}</p>
                    <div className="grid gap-5 sm:grid-cols-2">
                        <Field label={t('SIN')} htmlFor="sin" error={errors.sin}>
                            <input
                                id="sin"
                                type="text"
                                autoComplete="off"
                                value={data.sin}
                                onChange={(e) => setData('sin', e.target.value)}
                                className={inputClass}
                                disabled={data.clear_sin}
                                placeholder={sinMasked ? t(':sin (leave empty to keep)', { sin: sinMasked }) : ''}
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
                                {t('Remove the stored SIN')}
                            </label>
                        )}
                    </div>
                </Panel>

                <div
                    className={`flex flex-wrap gap-3 border-t border-line pt-6 ${
                        editing
                            ? 'sticky bottom-0 -mx-6 -mb-6 mt-4 bg-white/95 px-6 pb-6 backdrop-blur sm:-mx-10 sm:-mb-10 sm:px-10 sm:pb-10'
                            : 'mt-8'
                    }`}
                >
                    <Button type="submit" disabled={form.processing} className="flex-1">
                        {form.processing ? t('Saving...') : editing ? t('Save vendor') : t('Create vendor')}
                    </Button>

                    <Link href="/vendor" className={buttonClass('secondary')}>
                        {t('Cancel')}
                    </Link>
                </div>
            </form>
        </Sheet>
    );

    if (!editing) {
        return (
            <>
                <TabList tabs={tabs} active={tab} onChange={setTab} label={t('Vendor')} />
                {content}
            </>
        );
    }

    return (
        <div className="grid items-start gap-8 lg:grid-cols-[15rem_1fr]">
            <aside className="space-y-6 lg:sticky lg:top-24">
                <div className="flex items-center gap-3 rounded-2xl border border-line bg-white p-4">
                    <Avatar src={logoUrl} name={data.name || '?'} size="md" shape="square" />
                    <div className="min-w-0">
                        <p className="truncate font-display text-lg font-bold">{data.name || '—'}</p>
                        {categoryName && <p className="truncate text-sm text-muted">{t(categoryName)}</p>}
                    </div>
                </div>

                <nav aria-label={t('Edit vendor')} className="hidden lg:block">
                    <ul className="border-s-2 border-line">
                        {tabs.map((item) => (
                            <li key={item.id}>
                                <a
                                    href={`#${item.id}`}
                                    className="-ms-0.5 block border-s-2 border-transparent px-4 py-2 text-base font-semibold text-muted hover:border-lapis hover:text-lapis"
                                >
                                    {item.label}
                                </a>
                            </li>
                        ))}
                    </ul>
                </nav>
            </aside>

            {content}
        </div>
    );
}
