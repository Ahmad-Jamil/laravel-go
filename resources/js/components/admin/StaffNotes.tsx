import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { useAdminTime, useCan } from '../../lib/adminTime';
import { useTranslate } from '../../lib/i18n';
import type { StaffNote } from '../../types/adminUser';
import { Button, Field, inputClass, Sheet } from '../ui';

// models.MaxNoteLength
const maxLength = 2000;

/** The staff notes on a user or vendor: newest first, append-only, shown as plain text. */
export default function StaffNotes({ notes, url }: { notes: StaffNote[]; url: string }) {
    const t = useTranslate();
    const time = useAdminTime();
    const can = useCan();
    const form = useForm({ body: '' });

    const submit = (e: FormEvent) => {
        e.preventDefault();
        form.post(url, { preserveScroll: true, onSuccess: () => form.reset() });
    };

    return (
        <section className="mt-10">
            <h2 className="font-display text-2xl font-bold">{t('Staff notes')}</h2>
            <p className="mt-1 text-sm text-muted">
                {t('Only admins see these notes. They cannot be changed or removed.')}
            </p>

            {can('notes.write') && (
                <form onSubmit={submit} className="mt-4 space-y-3">
                    <Field
                        label={t('New note')}
                        htmlFor="staff-note"
                        hint={t(':count of :max characters', { count: form.data.body.length, max: maxLength })}
                        error={form.errors.body}
                    >
                        <textarea
                            id="staff-note"
                            rows={3}
                            maxLength={maxLength}
                            value={form.data.body}
                            onChange={(e) => form.setData('body', e.target.value)}
                            className={inputClass}
                            required
                        />
                    </Field>
                    <Button type="submit" size="sm" disabled={form.processing || form.data.body.trim() === ''}>
                        {t('Add note')}
                    </Button>
                </form>
            )}

            <Sheet className="mt-4 !p-0">
                {notes.length === 0 ? (
                    <p className="p-6 text-base text-muted">{t('No notes yet.')}</p>
                ) : (
                    <ul className="divide-y divide-line">
                        {notes.map((note) => (
                            <li key={note.id} className="p-4 sm:px-6">
                                <p className="text-sm text-muted">
                                    {note.author} · {time.dateTime(note.created_at)}
                                </p>
                                <p className="mt-1 text-base break-words whitespace-pre-wrap">{note.body}</p>
                            </li>
                        ))}
                    </ul>
                )}
            </Sheet>
        </section>
    );
}
