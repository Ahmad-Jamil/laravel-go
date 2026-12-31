import { usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { useTranslate } from '../../lib/i18n';
import type { AdminProp } from '../../types/admin';
import { Button, Field, inputClass } from '../ui';
import EmailCodeButton from './EmailCodeButton';

export type Confirmation = { reason: string; code: string };

/**
 * A modal for a critical admin action: it asks why, and for a fresh code sent by email unless one was confirmed in
 * the last few minutes. The server checks both again.
 */
export default function CriticalActionDialog({
    open,
    title,
    description,
    confirmLabel,
    processing = false,
    errors = {},
    onConfirm,
    onCancel,
}: {
    open: boolean;
    title: string;
    description: string;
    confirmLabel: string;
    processing?: boolean;
    errors?: { reason?: string; code?: string };
    onConfirm: (confirmation: Confirmation) => void;
    onCancel: () => void;
}) {
    const t = useTranslate();
    const { admin } = usePage<{ admin: AdminProp }>().props;
    const dialog = useRef<HTMLDialogElement>(null);
    const [reason, setReason] = useState('');
    const [code, setCode] = useState('');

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

        if (!open) {
            setReason('');
            setCode('');
        }
    }, [open]);

    return (
        <dialog
            ref={dialog}
            aria-labelledby="critical-title"
            aria-describedby="critical-description"
            onCancel={(e) => {
                e.preventDefault();
                onCancel();
            }}
            onClick={(e) => e.target === dialog.current && onCancel()}
            className="m-auto w-[calc(100%-2rem)] max-w-md rounded-2xl border border-line bg-white p-6 text-ink shadow-xl backdrop:bg-ink/40 sm:p-8"
        >
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    onConfirm({ reason, code });
                }}
            >
                <h2 id="critical-title" className="font-display text-xl font-bold">
                    {title}
                </h2>
                <p id="critical-description" className="mt-2 text-base text-muted">
                    {description}
                </p>

                <div className="mt-5 space-y-4">
                    <Field
                        label={t('Reason (kept in the log)')}
                        htmlFor="critical-reason"
                        hint={t('At least 10 characters.')}
                        error={errors.reason}
                    >
                        <textarea
                            id="critical-reason"
                            rows={3}
                            maxLength={1000}
                            value={reason}
                            onChange={(e) => setReason(e.target.value)}
                            className={inputClass}
                            required
                        />
                    </Field>

                    {!admin.confirmed && (
                        <>
                            {open && <EmailCodeButton />}
                            <Field
                                label={t('Code from the email')}
                                htmlFor="critical-code"
                                hint={t('Enter the 6-digit code we emailed you.')}
                                error={errors.code}
                            >
                                <input
                                    id="critical-code"
                                    dir="ltr"
                                    inputMode="numeric"
                                    autoComplete="one-time-code"
                                    maxLength={6}
                                    value={code}
                                    onChange={(e) => setCode(e.target.value)}
                                    className={inputClass}
                                    required
                                />
                            </Field>
                        </>
                    )}
                </div>

                <div className="mt-8 flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                    <Button variant="secondary" onClick={onCancel} disabled={processing}>
                        {t('Cancel')}
                    </Button>
                    <Button type="submit" variant="danger" disabled={processing}>
                        {confirmLabel}
                    </Button>
                </div>
            </form>
        </dialog>
    );
}
