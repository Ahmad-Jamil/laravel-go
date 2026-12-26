import { Head } from '@inertiajs/react';

import AppLayout from '../layouts/AppLayout';
import { Sheet } from './ui';

export type LegalSection = { title: string; body: string };

/** A plain document page: a title, an introduction and numbered sections. */
export default function LegalDocument({
    title,
    intro,
    sections,
}: {
    title: string;
    intro: string;
    sections: LegalSection[];
}) {
    return (
        <AppLayout width="form">
            <Head title={title} />

            <h1 className="font-display text-4xl font-bold sm:text-5xl">{title}</h1>
            <p className="mt-3 max-w-[60ch] text-base text-muted">{intro}</p>

            <Sheet className="mt-8">
                <ol className="space-y-8">
                    {sections.map((section, index) => (
                        <li key={section.title}>
                            <h2 className="font-display text-xl font-bold">
                                {index + 1}. {section.title}
                            </h2>
                            <p className="mt-2 max-w-[65ch] text-base">{section.body}</p>
                        </li>
                    ))}
                </ol>
            </Sheet>
        </AppLayout>
    );
}
