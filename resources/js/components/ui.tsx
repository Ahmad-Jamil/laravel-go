import { Link } from '@inertiajs/react';
import { useEffect, useRef } from 'react';

import { useTranslate } from '../lib/i18n';
import type { ComponentProps, ReactNode } from 'react';

type Variant = 'primary' | 'secondary' | 'danger';
type Size = 'md' | 'sm';

export const inputClass =
    'block w-full min-h-11 rounded-lg border border-edge bg-white px-3.5 py-2 text-base text-ink placeholder:text-muted/70 focus:border-lapis read-only:bg-paper disabled:bg-paper disabled:text-muted';

/** Class names for a control that looks like a button, so links and buttons share one look. */
export function buttonClass(variant: Variant = 'primary', size: Size = 'md', block = false) {
    const base =
        'inline-flex items-center justify-center gap-2 rounded-lg font-semibold transition-colors disabled:cursor-not-allowed disabled:opacity-60';
    const sizes = size === 'sm' ? 'min-h-10 px-4 text-sm' : 'min-h-12 px-6 text-base';
    const looks = {
        primary: 'bg-lapis text-white hover:bg-lapis-dark',
        secondary: 'border border-edge bg-white text-ink hover:bg-paper',
        danger: 'bg-danger text-white hover:opacity-90',
    }[variant];

    return `${base} ${sizes} ${looks} ${block ? 'w-full' : ''}`;
}

export function Button({
    variant = 'primary',
    size = 'md',
    block = false,
    className = '',
    type = 'button',
    ...props
}: ComponentProps<'button'> & { variant?: Variant; size?: Size; block?: boolean }) {
    return <button type={type} className={`${buttonClass(variant, size, block)} ${className}`} {...props} />;
}

/** A text link that stays recognisable as a link without relying on color alone. */
export function TextLink({ className = '', ...props }: ComponentProps<typeof Link>) {
    return (
        <Link
            className={`font-semibold text-lapis underline underline-offset-4 hover:text-lapis-dark ${className}`}
            {...props}
        />
    );
}

/** A map pin holding a check mark: find a professional, then book. */
export function PinMark({ className = 'size-7' }: { className?: string }) {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" className={className}>
            <path
                d="M12 1.5C7.3 1.5 3.5 5.2 3.5 9.8c0 5.9 6.7 11.9 7.6 12.6.5.4 1.3.4 1.8 0 .9-.7 7.6-6.7 7.6-12.6 0-4.6-3.8-8.3-8.5-8.3Z"
                fill="var(--color-lapis)"
            />
            <path d="M12 4.3 14.9 10H9.1Z" fill="var(--color-saffron)" />
            <path d="M12 15.7 9.1 10h5.8Z" fill="white" />
            <circle cx="12" cy="10" r="1.05" fill="var(--color-lapis)" />
        </svg>
    );
}

export function Wordmark({ name }: { name: string }) {
    return (
        <span className="inline-flex items-center gap-2 font-display text-2xl font-bold leading-none text-ink">
            <PinMark />
            {name}
        </span>
    );
}

/** Background and figure colors for a default picture, picked from the name so each person keeps theirs. */
const placeholderTones = [
    { bg: '#dbe4fb', fg: '#1e3a8a' },
    { bg: '#fdeec2', fg: '#8a5a00' },
    { bg: '#d6f0de', fg: '#15673a' },
    { bg: '#f3dcec', fg: '#7a2a63' },
    { bg: '#d9edf3', fg: '#1f5f75' },
];

function toneFor(name: string) {
    let hash = 0;
    for (const char of name) {
        hash = (hash * 31 + char.charCodeAt(0)) >>> 0;
    }

    return placeholderTones[hash % placeholderTones.length];
}

/** A person's silhouette for people, a shop front for businesses. */
function Placeholder({ name, shape, className }: { name: string; shape: 'circle' | 'square'; className: string }) {
    const { bg, fg } = toneFor(name);

    return (
        <svg viewBox="0 0 64 64" aria-hidden="true" className={`${className} shrink-0`} style={{ backgroundColor: bg }}>
            {shape === 'circle' ? (
                <g fill={fg}>
                    <circle cx="32" cy="24" r="11" />
                    <path d="M10 64c0-13 9.8-23 22-23s22 10 22 23Z" />
                </g>
            ) : (
                <g fill={fg}>
                    <path d="M10 22 15 12h34l5 10c0 3.3-2.5 6-5.5 6s-5.5-2.7-5.5-6c0 3.3-2.5 6-5.5 6s-5.5-2.7-5.5-6c0 3.3-2.5 6-5.5 6s-5.5-2.7-5.5-6c0 3.3-2.5 6-5.5 6s-5.5-2.7-5.5-6Z" />
                    <path d="M16 31h32v21H38V40H26v12H16Z" />
                </g>
            )}
        </svg>
    );
}

/** A picture, or a default one in a color taken from the name when there is none. */
export function Avatar({
    src,
    name,
    size = 'md',
    shape = 'circle',
}: {
    src?: string | null;
    name: string;
    size?: 'sm' | 'md' | 'lg';
    shape?: 'circle' | 'square';
}) {
    const box = { sm: 'size-10', md: 'size-14', lg: 'size-20' }[size];
    const round = shape === 'circle' ? 'rounded-full' : 'rounded-xl';

    return src ? (
        <img src={src} alt="" className={`${box} ${round} shrink-0 border border-line object-cover`} />
    ) : (
        <Placeholder name={name} shape={shape} className={`${box} ${round} overflow-hidden`} />
    );
}

/** A flat white panel for forms and records. */
export function Sheet({ children, className = '' }: { children: ReactNode; className?: string }) {
    return <div className={`rounded-2xl border border-line bg-white p-6 sm:p-10 ${className}`}>{children}</div>;
}

const noticeTones = {
    success: 'border-s-success',
    warning: 'border-s-caution',
    error: 'border-s-danger',
} as const;

/** A status message with a colored bar. The text carries the meaning, the color only reinforces it. */
export function Notice({
    tone = 'success',
    children,
    className = '',
}: {
    tone?: keyof typeof noticeTones;
    children: ReactNode;
    className?: string;
}) {
    return (
        <div
            role={tone === 'error' ? 'alert' : 'status'}
            className={`rounded-lg border border-line border-s-4 bg-white px-4 py-3 text-base ${noticeTones[tone]} ${className}`}
        >
            {children}
        </div>
    );
}

export function Field({
    label,
    htmlFor,
    error,
    hint,
    wide = false,
    children,
}: {
    label: string;
    htmlFor?: string;
    error?: string;
    hint?: ReactNode;
    /** Span both columns inside a form section. */
    wide?: boolean;
    children: ReactNode;
}) {
    return (
        <div className={wide ? 'sm:col-span-2' : undefined}>
            <label htmlFor={htmlFor} className="mb-1.5 block text-sm font-semibold text-ink">
                {label}
            </label>
            {children}
            {hint && <p className="mt-1.5 text-sm text-muted">{hint}</p>}
            {error && (
                <p role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}

/** Items in a section that always take the full row, such as a picture or a list of checkboxes. */
export function Wide({ children }: { children: ReactNode }) {
    return <div className="sm:col-span-2">{children}</div>;
}

/** A titled group of fields. On wide screens the title sits beside a two-column grid of fields. */
export function FormSection({
    title,
    description,
    children,
}: {
    title: string;
    description?: string;
    children: ReactNode;
}) {
    return (
        <section className="grid gap-5 border-t border-line py-8 first:border-t-0 first:pt-0 last:pb-0 md:grid-cols-[14rem_1fr] md:gap-10">
            <div>
                <h2 className="font-display text-xl font-bold">{title}</h2>
                {description && <p className="mt-1 text-sm text-muted">{description}</p>}
            </div>
            <div className="grid content-start gap-5 sm:grid-cols-2">{children}</div>
        </section>
    );
}

/** A modal that asks the user to confirm a destructive action. Built on the native dialog, so focus and Escape work. */
export function ConfirmDialog({
    open,
    title,
    description,
    confirmLabel,
    processing = false,
    children,
    onConfirm,
    onCancel,
}: {
    open: boolean;
    title: string;
    description: string;
    confirmLabel: string;
    processing?: boolean;
    /** Extra fields shown between the description and the buttons, such as a reason. */
    children?: ReactNode;
    onConfirm: () => void;
    onCancel: () => void;
}) {
    const t = useTranslate();
    const dialog = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        const element = dialog.current;
        if (!element) {
            return;
        }

        if (open && !element.open) {
            element.showModal();
        } else if (!open && element.open) {
            element.close();
        }
    }, [open]);

    return (
        <dialog
            ref={dialog}
            aria-labelledby="confirm-title"
            aria-describedby="confirm-description"
            onCancel={(e) => {
                e.preventDefault();
                onCancel();
            }}
            onClick={(e) => e.target === dialog.current && onCancel()}
            className="m-auto w-[calc(100%-2rem)] max-w-md rounded-2xl border border-line bg-white p-6 text-ink shadow-xl backdrop:bg-ink/40 sm:p-8"
        >
            <h2 id="confirm-title" className="font-display text-xl font-bold">
                {title}
            </h2>
            <p id="confirm-description" className="mt-2 text-base text-muted">
                {description}
            </p>

            {children && <div className="mt-5 space-y-4">{children}</div>}

            <div className="mt-8 flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                <Button variant="secondary" onClick={onCancel} disabled={processing}>
                    {t('Cancel')}
                </Button>
                <Button variant="danger" onClick={onConfirm} disabled={processing}>
                    {confirmLabel}
                </Button>
            </div>
        </dialog>
    );
}
