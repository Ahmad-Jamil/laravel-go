import { usePage } from '@inertiajs/react';

import { useTranslate } from '../lib/i18n';
import { TextLink } from './ui';

export default function Footer({ className = '' }: { className?: string }) {
    const t = useTranslate();
    const { name } = usePage<{ name: string }>().props;

    return (
        <footer className={`border-t border-line bg-white ${className}`}>
            <div className="mx-auto flex w-full max-w-5xl flex-col gap-3 px-5 py-6 text-sm text-muted sm:flex-row sm:items-center sm:justify-between">
                <p>{t('© :year :name. All rights reserved.', { year: new Date().getFullYear(), name })}</p>

                <nav aria-label={t('Legal')} className="flex flex-wrap gap-x-6 gap-y-2">
                    <TextLink href="/terms">{t('Terms of Service')}</TextLink>
                    <TextLink href="/privacy">{t('Privacy Policy')}</TextLink>
                </nav>
            </div>
        </footer>
    );
}
