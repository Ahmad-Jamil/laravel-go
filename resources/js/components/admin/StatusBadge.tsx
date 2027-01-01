import { useTranslate } from '../../lib/i18n';

type Tone = 'good' | 'warn' | 'bad' | 'info' | 'neutral';

/** Every status the admin area shows, with its words. The word always carries the meaning; the color only adds to it. */
const statuses: Record<string, { label: string; tone: Tone }> = {
    active: { label: 'Active', tone: 'good' },
    invited: { label: 'Invited', tone: 'info' },
    locked: { label: 'Locked', tone: 'warn' },
    deactivated: { label: 'Deactivated', tone: 'bad' },
    enabled: { label: 'Enabled', tone: 'good' },
    disabled: { label: 'Disabled', tone: 'neutral' },
    activated: { label: 'Activated', tone: 'good' },
    not_activated: { label: 'Not activated', tone: 'warn' },
    blocked: { label: 'Blocked', tone: 'bad' },
    suspended: { label: 'Suspended', tone: 'warn' },
    pending: { label: 'Pending', tone: 'warn' },
    supported: { label: 'Supported', tone: 'good' },
};

const tones: Record<Tone, string> = {
    good: 'bg-[#e3f4e8] text-[#0f5a2b] ring-[#0f5a2b]/25',
    warn: 'bg-[#fdf0d5] text-[#7a4700] ring-[#7a4700]/25',
    bad: 'bg-[#fbe4e1] text-[#9b1c12] ring-[#9b1c12]/25',
    info: 'bg-[#e1e9fb] text-[#1e3a8a] ring-[#1e3a8a]/25',
    neutral: 'bg-paper text-muted ring-edge/40',
};

/** A small pill with the status in words. An unknown status is shown as it is, in a neutral tone. */
export default function StatusBadge({ status, label }: { status: string; label?: string }) {
    const t = useTranslate();
    const known = statuses[status];
    const text = label ?? (known ? t(known.label) : status);

    return (
        <span
            className={`inline-flex items-center whitespace-nowrap rounded-full px-2.5 py-0.5 text-sm font-semibold ring-1 ring-inset ${tones[known?.tone ?? 'neutral']}`}
        >
            {text}
        </span>
    );
}
