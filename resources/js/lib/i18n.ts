import { usePage } from '@inertiajs/react';
import { useEffect } from 'react';

type Replacements = Record<string, string | number>;

type LocaleProps = {
    locale: string;
    dir: 'ltr' | 'rtl';
    translations: Record<string, string>;
};

/** Translates English text with the current language's texts. Missing translations read as written in English. */
export function useTranslate() {
    const { translations } = usePage<LocaleProps>().props;

    return (text: string, replacements: Replacements = {}): string => {
        const names = Object.keys(replacements).sort((a, b) => b.length - a.length);

        return names.reduce(
            (result, name) => result.replaceAll(`:${name}`, String(replacements[name])),
            translations?.[text] ?? text,
        );
    };
}

/** Keeps the page's language and direction in step with the user's language across page visits. */
export function useDocumentLocale() {
    const { locale, dir } = usePage<LocaleProps>().props;

    useEffect(() => {
        document.documentElement.lang = locale.replace('_', '-');
        document.documentElement.dir = dir;
    }, [locale, dir]);
}
