import { useForm } from '@inertiajs/react';
import type { SyntheticEvent } from 'react';

import { useTranslate } from '../lib/i18n';
import { StarsInput } from './Stars';
import { Button, Field, inputClass } from './ui';

type Values = { rating: number; body: string; private_note: string };

/** A review to write or change: stars, text for everyone and a private note for the vendor. */
export default function ReviewForm({
    action,
    method,
    initial = { rating: 0, body: '', private_note: '' },
    submitLabel,
    idPrefix,
    onCancel,
}: {
    action: string;
    method: 'post' | 'put';
    initial?: Values;
    submitLabel: string;
    /** Keeps field ids apart when several forms share a page. */
    idPrefix: string;
    onCancel?: () => void;
}) {
    const t = useTranslate();
    const form = useForm<Values>(initial);

    const submit = (e: SyntheticEvent<HTMLFormElement>) => {
        e.preventDefault();
        form[method](action, { preserveScroll: true, onSuccess: onCancel });
    };

    return (
        <form onSubmit={submit} className="mt-4 space-y-5">
            <div>
                <StarsInput
                    name={`${idPrefix}-rating`}
                    value={form.data.rating}
                    onChange={(rating) => form.setData('rating', rating)}
                    legend={t('Your rating')}
                />
                {form.errors.rating && (
                    <p role="alert" className="mt-1.5 text-sm font-semibold text-danger">
                        {form.errors.rating}
                    </p>
                )}
            </div>

            <Field label={t('Your review (optional)')} htmlFor={`${idPrefix}-body`} error={form.errors.body}>
                <textarea
                    id={`${idPrefix}-body`}
                    rows={4}
                    maxLength={1000}
                    value={form.data.body}
                    onChange={(e) => form.setData('body', e.target.value)}
                    className={inputClass}
                />
            </Field>

            <Field
                label={t('A private note to the vendor (optional)')}
                htmlFor={`${idPrefix}-note`}
                error={form.errors.private_note}
                hint={t('Only the vendor sees this. Use it to say what could be better.')}
            >
                <textarea
                    id={`${idPrefix}-note`}
                    rows={2}
                    maxLength={1000}
                    value={form.data.private_note}
                    onChange={(e) => form.setData('private_note', e.target.value)}
                    className={inputClass}
                />
            </Field>

            <div className="flex flex-wrap gap-2">
                <Button type="submit" disabled={form.data.rating === 0 || form.processing}>
                    {submitLabel}
                </Button>
                {onCancel && (
                    <Button type="button" variant="secondary" onClick={onCancel}>
                        {t('Cancel')}
                    </Button>
                )}
            </div>
        </form>
    );
}
