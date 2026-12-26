import type { KeyboardEvent, ReactNode } from 'react';

type Tab = { id: string; label: string };

const tabId = (id: string) => `tab-${id}`;
const panelId = (id: string) => `panel-${id}`;

/** A row of tabs. Arrow keys, Home and End move between them, as the tabs pattern expects. */
export function TabList({
    tabs,
    active,
    onChange,
    label,
}: {
    tabs: Tab[];
    active: string;
    onChange: (id: string) => void;
    label: string;
}) {
    const move = (e: KeyboardEvent<HTMLButtonElement>, index: number) => {
        const last = tabs.length - 1;
        const rtl = getComputedStyle(e.currentTarget).direction === 'rtl';
        const next = {
            ArrowRight: rtl ? index - 1 : index + 1,
            ArrowLeft: rtl ? index + 1 : index - 1,
            Home: 0,
            End: last,
        }[e.key];

        if (next === undefined) {
            return;
        }

        e.preventDefault();
        const target = tabs[(next + tabs.length) % tabs.length];
        onChange(target.id);
        document.getElementById(tabId(target.id))?.focus();
    };

    return (
        <div role="tablist" aria-label={label} className="-mb-px flex gap-1 overflow-x-auto border-b border-line">
            {tabs.map((tab, index) => {
                const selected = tab.id === active;

                return (
                    <button
                        key={tab.id}
                        id={tabId(tab.id)}
                        type="button"
                        role="tab"
                        aria-selected={selected}
                        aria-controls={panelId(tab.id)}
                        tabIndex={selected ? 0 : -1}
                        onClick={() => onChange(tab.id)}
                        onKeyDown={(e) => move(e, index)}
                        className={`min-h-12 shrink-0 border-b-4 px-4 text-base font-semibold whitespace-nowrap transition-colors ${
                            selected
                                ? 'border-lapis text-lapis'
                                : 'border-transparent text-muted hover:border-line hover:text-ink'
                        }`}
                    >
                        {tab.label}
                    </button>
                );
            })}
        </div>
    );
}

/** The content of one tab. Hidden panels stay mounted, so a form that spans tabs keeps its values. */
export function TabPanel({ id, active, children }: { id: string; active: string; children: ReactNode }) {
    return (
        <div id={panelId(id)} role="tabpanel" aria-labelledby={tabId(id)} hidden={id !== active}>
            {children}
        </div>
    );
}
