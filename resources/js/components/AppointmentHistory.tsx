import { usePage } from '@inertiajs/react';
import { useState } from 'react';

import { formatMoment } from '../lib/appointments';
import { useTranslate } from '../lib/i18n';
import { Button } from './ui';

type HistoryEvent = {
    actor: 'user' | 'vendor' | 'system' | 'admin';
    action: string;
    old_starts_at: string | null;
    new_starts_at: string | null;
    created_at: string;
};

/** What happened to an appointment, loaded when asked for. Times are in the vendor's timezone. */
export default function AppointmentHistory({ appointmentId, timezone }: { appointmentId: number; timezone: string }) {
    const t = useTranslate();
    const { locale } = usePage<{ locale: string }>().props;
    const [events, setEvents] = useState<HistoryEvent[] | null>(null);
    const [failed, setFailed] = useState(false);

    const load = async () => {
        try {
            const response = await fetch(`/appointments/${appointmentId}/history`, {
                headers: { Accept: 'application/json' },
            });
            if (!response.ok) throw new Error(String(response.status));
            setEvents(((await response.json()) as { events: HistoryEvent[] }).events);
        } catch {
            setFailed(true);
        }
    };

    const actors: Record<HistoryEvent['actor'], string> = {
        user: t('The customer'),
        vendor: t('The vendor'),
        system: t('The system'),
        admin: t('An administrator'),
    };

    const at = (iso: string | null) => (iso ? formatMoment(iso, timezone, locale) : '');

    const words = (event: HistoryEvent): string => {
        switch (event.action) {
            case 'booked':
                return t(':actor booked :when.', { actor: actors[event.actor], when: at(event.new_starts_at) });
            case 'rescheduled':
                return t(':actor moved it from :old to :when.', {
                    actor: actors[event.actor],
                    old: at(event.old_starts_at),
                    when: at(event.new_starts_at),
                });
            case 'cancelled':
                return t(':actor cancelled it.', { actor: actors[event.actor] });
            case 'completed':
                return t(':actor closed it as done.', { actor: actors[event.actor] });
            case 'no_show':
                return t(':actor closed it as not shown up.', { actor: actors[event.actor] });
            case 'requested':
                return t(':actor asked for :when.', { actor: actors[event.actor], when: at(event.new_starts_at) });
            case 'accepted':
                return t(':actor accepted the request.', { actor: actors[event.actor] });
            case 'declined':
                return t(':actor declined the request.', { actor: actors[event.actor] });
            case 'expired':
                return t('The request expired without an answer.');
            default:
                return t('A reminder was sent to the customer.');
        }
    };

    if (failed) return <p className="mt-6 text-base text-danger">{t('The history could not be loaded.')}</p>;

    if (events === null) {
        return (
            <div className="mt-6">
                <Button variant="secondary" size="sm" onClick={load}>
                    {t('Show history')}
                </Button>
            </div>
        );
    }

    return (
        <section aria-labelledby={`history-${appointmentId}`} className="mt-6">
            <h3 id={`history-${appointmentId}`} className="font-semibold">
                {t('History')}
            </h3>
            {events.length === 0 ? (
                <p className="mt-1 text-base text-muted">{t('Nothing has happened to it yet.')}</p>
            ) : (
                <ol className="mt-2 space-y-1.5 text-base">
                    {events.map((event, index) => (
                        <li key={index}>
                            <span className="text-muted">{at(event.created_at)}</span> · {words(event)}
                        </li>
                    ))}
                </ol>
            )}
        </section>
    );
}
