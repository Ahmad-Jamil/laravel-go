import { Head, Link, router, usePage } from '@inertiajs/react';

import type { Vendor } from '../../types/vendor';

type ShowProps = {
    vendor: Vendor | null;
    logo_url: string | null;
};

const statusStyles: Record<Vendor['status'], string> = {
    pending: 'bg-amber-50 text-amber-700 border-amber-200',
    active: 'bg-green-50 text-green-700 border-green-200',
    disabled: 'bg-gray-100 text-gray-600 border-gray-200',
};

function Row({ label, value }: { label: string; value: string | null | undefined }) {
    return (
        <div className="flex justify-between gap-4 py-3 text-sm">
            <dt className="text-gray-500">{label}</dt>
            <dd className="text-right font-medium text-gray-900">{value || '—'}</dd>
        </div>
    );
}

export default function Show({ vendor, logo_url }: ShowProps) {
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <>
            <Head title="Vendor" />

            <div className="min-h-screen bg-gray-50 px-4 py-12">
                <div className="mx-auto w-full max-w-2xl space-y-6">
                    <div className="flex items-center justify-between">
                        <h1 className="text-3xl font-bold text-gray-900">Vendor</h1>
                        <Link href="/" className="text-sm font-medium text-indigo-600 hover:text-indigo-500">
                            Back to home
                        </Link>
                    </div>

                    {status && (
                        <p className="rounded-lg border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                            {status}
                        </p>
                    )}

                    {vendor === null ? (
                        <div className="rounded-2xl border border-gray-200 bg-white p-8 text-center shadow-sm">
                            <p className="text-gray-600">
                                You haven't registered a vendor yet. Register your business or service to appear in
                                search.
                            </p>
                            <Link
                                href="/vendor/create"
                                className="mt-6 inline-block rounded-lg bg-indigo-600 px-6 py-3 font-semibold text-white hover:bg-indigo-700"
                            >
                                Create vendor
                            </Link>
                        </div>
                    ) : (
                        <>
                            {!vendor.email_verified_at && (
                                <div className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
                                    <p>
                                        Verify your business email <strong>{vendor.email}</strong> to activate this
                                        vendor. Until then it won't appear in search.
                                    </p>
                                    <button
                                        onClick={() => router.post('/vendor/verification-notification')}
                                        className="mt-2 font-semibold underline"
                                    >
                                        Resend verification email
                                    </button>
                                </div>
                            )}

                            <div className="rounded-2xl border border-gray-200 bg-white p-8 shadow-sm">
                                <div className="flex items-center gap-4">
                                    {logo_url ? (
                                        <img src={logo_url} alt="Logo" className="h-16 w-16 rounded-lg object-cover" />
                                    ) : (
                                        <div className="flex h-16 w-16 items-center justify-center rounded-lg bg-gray-100 text-xl font-semibold text-gray-400">
                                            {vendor.name.charAt(0).toUpperCase()}
                                        </div>
                                    )}

                                    <div className="flex-1">
                                        <h2 className="text-xl font-semibold text-gray-900">{vendor.name}</h2>
                                        <p className="text-sm capitalize text-gray-500">{vendor.type}</p>
                                    </div>

                                    <span
                                        className={`rounded-full border px-3 py-1 text-xs font-semibold capitalize ${statusStyles[vendor.status]}`}
                                    >
                                        {vendor.status}
                                    </span>
                                </div>

                                <dl className="mt-6 divide-y divide-gray-100">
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

                                <Link
                                    href="/vendor/edit"
                                    className="mt-6 inline-block rounded-lg bg-indigo-600 px-6 py-3 font-semibold text-white hover:bg-indigo-700"
                                >
                                    Edit vendor
                                </Link>
                            </div>
                        </>
                    )}
                </div>
            </div>
        </>
    );
}
