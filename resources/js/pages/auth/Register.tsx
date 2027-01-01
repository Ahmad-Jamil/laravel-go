import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import CountrySelect from '../../components/CountrySelect';
import { Button, Field, inputClass, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';
import { useTranslate } from '../../lib/i18n';

type Country = {
    id: number;
    country_name: string;
    country_code: string;
    phone_extension: string;
};

type RegisterProps = {
    countries: Country[];
};

export default function Register({ countries }: RegisterProps) {
    const t = useTranslate();
    const { data, setData, post, processing, errors } = useForm({
        name: '',
        email: '',
        country_id: '',
        password: '',
        password_confirmation: '',
        terms: false,
    });

    const termsLinks: Record<string, { href: string; text: string }> = {
        ':terms': { href: '/terms', text: t('Terms of Service') },
        ':privacy': { href: '/privacy', text: t('Privacy Policy') },
    };

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/register');
    };

    return (
        <AuthLayout title={t('Create account')} intro={t('Join us today. It only takes a minute.')}>
            <Head title={t('Create account')} />

            {countries.length === 0 ? (
                <p className="text-sm text-muted">{t('Registration is not open in any country yet.')}</p>
            ) : (
                <form onSubmit={submit} className="space-y-5">
                    <Field label={t('Full name')} htmlFor="name" error={errors.name}>
                        <input
                            id="name"
                            type="text"
                            autoComplete="name"
                            value={data.name}
                            onChange={(e) => setData('name', e.target.value)}
                            className={inputClass}
                            placeholder="John Doe"
                            required
                        />
                    </Field>

                    <Field label={t('Email address')} htmlFor="email" error={errors.email}>
                        <input
                            id="email"
                            type="email"
                            dir="ltr"
                            autoComplete="email"
                            value={data.email}
                            onChange={(e) => setData('email', e.target.value)}
                            className={inputClass}
                            placeholder="you@example.com"
                            required
                        />
                    </Field>

                    <Field label={t('Country')} htmlFor="country_id" error={errors.country_id}>
                        <CountrySelect
                            id="country_id"
                            countries={countries}
                            value={data.country_id}
                            onChange={(value) => setData('country_id', value)}
                            required
                        />
                    </Field>

                    <Field label={t('Password')} htmlFor="password" error={errors.password}>
                        <input
                            id="password"
                            type="password"
                            autoComplete="new-password"
                            value={data.password}
                            onChange={(e) => setData('password', e.target.value)}
                            className={inputClass}
                            placeholder={t('Create a password')}
                            required
                        />
                    </Field>

                    <Field label={t('Confirm password')} htmlFor="password_confirmation">
                        <input
                            id="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            value={data.password_confirmation}
                            onChange={(e) => setData('password_confirmation', e.target.value)}
                            className={inputClass}
                            placeholder={t('Confirm your password')}
                            required
                        />
                    </Field>

                    <div>
                        <label htmlFor="terms" className="flex items-start gap-3 text-base">
                            <input
                                id="terms"
                                type="checkbox"
                                checked={data.terms}
                                onChange={(e) => setData('terms', e.target.checked)}
                                className="mt-1 size-5 shrink-0 rounded border-edge accent-lapis"
                                aria-invalid={errors.terms ? true : undefined}
                                aria-describedby={errors.terms ? 'terms-error' : undefined}
                                required
                            />
                            <span>
                                {t('By creating an account, you agree to our :terms and :privacy.')
                                    .split(/(:terms|:privacy)/)
                                    .map((part, i) =>
                                        termsLinks[part] ? (
                                            <TextLink
                                                key={i}
                                                href={termsLinks[part].href}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                            >
                                                {termsLinks[part].text}
                                            </TextLink>
                                        ) : (
                                            part
                                        ),
                                    )}
                            </span>
                        </label>
                        {errors.terms && (
                            <p id="terms-error" role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                                {errors.terms}
                            </p>
                        )}
                    </div>

                    <div>
                        <Button type="submit" block disabled={processing}>
                            {processing ? t('Creating account...') : t('Create account')}
                        </Button>
                    </div>
                </form>
            )}

            <p className="mt-6 border-t border-line pt-6 text-base">
                {t('Already have an account?')} <TextLink href="/login">{t('Log in')}</TextLink>
            </p>
        </AuthLayout>
    );
}
