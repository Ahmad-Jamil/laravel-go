import { Link } from '@inertiajs/react';

import { useTranslate } from '../lib/i18n';
import type { VendorCard as Card } from '../types/vendor';
import { Rating } from './Stars';
import { Avatar } from './ui';

/** A vendor in a list, linking to its public page. */
export default function VendorCard({ vendor }: { vendor: Card }) {
    const t = useTranslate();
    const place = [vendor.area, vendor.city].filter(Boolean).join(', ');

    return (
        <Link
            href={`/vendors/${vendor.id}`}
            className="flex items-center gap-4 rounded-2xl border border-line bg-white p-4 transition-colors hover:border-lapis"
        >
            <Avatar src={vendor.logo_url} name={vendor.name} size="md" shape="square" />

            <span className="min-w-0 flex-1">
                <span className="block truncate font-semibold">
                    {vendor.name}
                    {vendor.paused && (
                        <span className="ms-2 rounded-full border border-line px-2 py-0.5 text-xs font-semibold text-muted">
                            {t('Paused')}
                        </span>
                    )}
                </span>
                <span className="block truncate text-sm text-muted">
                    {t(vendor.category)} · {t(vendor.type === 'company' ? 'Company' : 'Individual')}
                </span>
                {place && <span className="block truncate text-sm text-muted">{place}</span>}
                <span className="mt-1 block">
                    <Rating rating={vendor.rating} count={vendor.review_count} />
                </span>
            </span>
        </Link>
    );
}
