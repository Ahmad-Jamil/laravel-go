import { Head, Link } from '@inertiajs/react';

import { buttonClass, TextLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function ResetLinkExpired() {
    return (
        <AuthLayout
            title="Reset link expired"
            intro="This password reset link is invalid, expired, or has already been used."
        >
            <Head title="Reset Link Expired" />

            <Link href="/forgot-password" className={buttonClass('primary', 'md', true)}>
                Request a new reset link
            </Link>

            <p className="mt-6 border-t border-line pt-6 text-base">
                <TextLink href="/login">Back to login</TextLink>
            </p>
        </AuthLayout>
    );
}
