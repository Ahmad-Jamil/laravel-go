import { Head, useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { Button, Field, inputClass, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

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
    const { data, setData, post, processing, errors } = useForm({
        name: '',
        email: '',
        country_id: '',
        password: '',
        password_confirmation: '',
    });

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        post('/register');
    };

    return (
        <AuthLayout
            title="Create account"
            wide
            intro="Join us today. It only takes a minute."
            note={<>By creating an account, you agree to our Terms of Service and Privacy Policy.</>}
        >
            <Head title="Create Account" />

            <form onSubmit={submit} className="grid gap-5 sm:grid-cols-2">
                <Field label="Full name" htmlFor="name" error={errors.name}>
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

                <Field label="Email address" htmlFor="email" error={errors.email}>
                    <input
                        id="email"
                        type="email"
                        autoComplete="email"
                        value={data.email}
                        onChange={(e) => setData('email', e.target.value)}
                        className={inputClass}
                        placeholder="you@example.com"
                        required
                    />
                </Field>

                <Field label="Country" htmlFor="country_id" error={errors.country_id} wide>
                    <select
                        id="country_id"
                        value={data.country_id}
                        onChange={(e) => setData('country_id', e.target.value)}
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

                <Field label="Password" htmlFor="password" error={errors.password}>
                    <input
                        id="password"
                        type="password"
                        autoComplete="new-password"
                        value={data.password}
                        onChange={(e) => setData('password', e.target.value)}
                        className={inputClass}
                        placeholder="Create a password"
                        required
                    />
                </Field>

                <Field label="Confirm password" htmlFor="password_confirmation">
                    <input
                        id="password_confirmation"
                        type="password"
                        autoComplete="new-password"
                        value={data.password_confirmation}
                        onChange={(e) => setData('password_confirmation', e.target.value)}
                        className={inputClass}
                        placeholder="Confirm your password"
                        required
                    />
                </Field>

                <div className="sm:col-span-2">
                    <Button type="submit" block disabled={processing}>
                        {processing ? 'Creating account...' : 'Create account'}
                    </Button>
                </div>
            </form>

            <p className="mt-6 border-t border-line pt-6 text-base">
                Already have an account? <TextLink href="/login">Log in</TextLink>
            </p>
        </AuthLayout>
    );
}
