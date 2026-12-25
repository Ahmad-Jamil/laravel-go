import { Head, Link, router, usePage } from '@inertiajs/react';

import { Avatar, Button, buttonClass, Notice, Sheet } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Vendor } from '../../types/vendor';

type ShowProps = {
    vendor: Vendor | null;
    logo_url: string | null;
};

const statusStyles: Record<Vendor['status'], { dot: string; label: string }> = {
    pending: { dot: 'bg-saffron', label: 'Pending' },
    active: { dot: 'bg-success', label: 'Active' },
    disabled: { dot: 'bg-muted', label: 'Disabled' },
};

function Row({ label, value }: { label: string; value: string | null | undefined }) {
    return (
        <div className="grid gap-1 py-3 sm:grid-cols-[12rem_1fr] sm:gap-6">
            <dt className="text-sm text-muted">{label}</dt>
            <dd className="font-semibold">{value || '—'}</dd>
        </div>
    );
}

export default function Show({ vendor, logo_url }: ShowProps) {
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <AppLayout width="form">
            <Head title="Vendor" />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">Vendor</h1>

            {status && <Notice className="mt-6">{status}</Notice>}

            {vendor === null ? (
                <Sheet className="mt-8">
                    <h2 className="font-display text-2xl font-bold">No vendor yet</h2>
                    <p className="mt-2 max-w-[48ch] text-base text-muted">
                        Register your business or service to appear in search.
                    </p>
                    <Link href="/vendor/create" className={`${buttonClass('primary')} mt-6`}>
                        Create vendor
                    </Link>
                </Sheet>
            ) : (
                <>
                    {!vendor.email_verified_at && (
                        <Notice tone="warning" className="mt-6">
                            <p>
                                Verify your business email <strong>{vendor.email}</strong> to activate this vendor.
                                Until then it won't appear in search.
                            </p>
                            <Button
                                size="sm"
                                variant="secondary"
                                className="mt-3"
                                onClick={() => router.post('/vendor/verification-notification')}
                            >
                                Resend verification email
                            </Button>
                        </Notice>
                    )}

                    <Sheet className="mt-8">
                        <div className="flex items-center gap-4">
                            <Avatar src={logo_url} name={vendor.name} size="lg" shape="square" />

                            <div className="min-w-0 flex-1">
                                <h2 className="font-display text-3xl font-bold leading-tight">{vendor.name}</h2>
                                <p className="mt-1 flex items-center gap-2 text-base text-muted">
                                    <span className="capitalize">{vendor.type}</span>
                                    <span aria-hidden="true">/</span>
                                    <span className="inline-flex items-center gap-1.5 font-semibold text-ink">
                                        <span
                                            aria-hidden="true"
                                            className={`size-2.5 rounded-full ${statusStyles[vendor.status].dot}`}
                                        />
                                        {statusStyles[vendor.status].label}
                                    </span>
                                </p>
                            </div>
                        </div>

                        <dl className="mt-6 divide-y divide-line border-t border-line">
                            <Row label="Category" value={vendor.category?.name} />
                            <Row label="Working country" value={vendor.country?.country_name} />
                            <Row label="Business email" value={vendor.email} />
                            <Row
                                label="Business phone"
                                value={`${vendor.country?.phone_extension ?? ''} ${vendor.phone}`.trim()}
                            />
                            <Row
                                label="Spoken languages"
                                value={vendor.languages?.map((language) => language.name).join(', ')}
                            />
                            <Row
                                label="Address"
                                value={[vendor.street, vendor.area, vendor.city, vendor.postal_code]
                                    .filter(Boolean)
                                    .join(', ')}
                            />
                        </dl>

                        <Link href="/vendor/edit" className={`${buttonClass('primary')} mt-6`}>
                            Edit vendor
                        </Link>
                    </Sheet>
                </>
            )}
        </AppLayout>
    );
}
