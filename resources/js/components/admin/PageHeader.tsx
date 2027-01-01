import type { ReactNode } from 'react';

/** The title of an admin page, with an optional line under it and an optional main action on the far side. */
export default function PageHeader({
    title,
    description,
    action,
    eyebrow,
}: {
    title: string;
    description?: string;
    action?: ReactNode;
    eyebrow?: ReactNode;
}) {
    return (
        <header className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
            <div className="min-w-0">
                {eyebrow && <div className="mb-1 text-sm">{eyebrow}</div>}
                <h1 className="font-display text-2xl font-bold leading-tight text-ink">{title}</h1>
                {description && <p className="mt-1 max-w-prose text-base text-muted">{description}</p>}
            </div>
            {action && <div className="flex shrink-0 flex-wrap items-center gap-3">{action}</div>}
        </header>
    );
}
