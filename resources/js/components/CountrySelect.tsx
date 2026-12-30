import { useMemo, useRef, useState } from 'react';

import { useTranslate } from '../lib/i18n';
import { inputClass } from './ui';

type Country = {
    id: number;
    country_name: string;
    country_code?: string;
    phone_extension?: string;
};

type CountrySelectProps = {
    id: string;
    countries: Country[];
    value: string;
    onChange: (value: string) => void;
    required?: boolean;
    placeholder?: string;
    suffix?: 'code' | 'phone_extension';
};

const label = (country: Country, suffix: 'code' | 'phone_extension') =>
    `${country.country_name} (${suffix === 'code' ? country.country_code : country.phone_extension})`;

export default function CountrySelect({
    id,
    countries,
    value,
    onChange,
    required,
    placeholder,
    suffix = 'code',
}: CountrySelectProps) {
    const t = useTranslate();
    const selected = countries.find((country) => String(country.id) === value);
    const [query, setQuery] = useState<string | null>(null);
    const [active, setActive] = useState(0);
    const open = query !== null;
    const ref = useRef<HTMLDivElement>(null);

    const matches = useMemo(() => {
        const needle = (query ?? '').trim().toLowerCase();

        return needle
            ? countries.filter(
                  (c) =>
                      c.country_name.toLowerCase().includes(needle) ||
                      (c.country_code ?? '').toLowerCase().includes(needle) ||
                      (c.phone_extension ?? '').includes(needle),
              )
            : countries;
    }, [countries, query]);

    const choose = (country: Country) => {
        onChange(String(country.id));
        setQuery(null);
    };

    const onKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === 'ArrowDown') {
            e.preventDefault();
            setQuery(query ?? '');
            setActive((i) => Math.min(i + 1, matches.length - 1));
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            setActive((i) => Math.max(i - 1, 0));
        } else if (e.key === 'Enter' && open) {
            e.preventDefault();
            if (matches[active]) choose(matches[active]);
        } else if (e.key === 'Escape') {
            setQuery(null);
        }
    };

    return (
        <div
            ref={ref}
            className="relative"
            onBlur={(e) => {
                if (!ref.current?.contains(e.relatedTarget)) setQuery(null);
            }}
        >
            <input
                id={id}
                type="text"
                role="combobox"
                aria-expanded={open}
                aria-controls={`${id}-list`}
                autoComplete="off"
                className={inputClass}
                placeholder={placeholder ?? t('Select your country')}
                value={open ? query : selected ? label(selected, suffix) : ''}
                required={required && !selected}
                onFocus={() => {
                    setQuery('');
                    setActive(0);
                }}
                onChange={(e) => {
                    setQuery(e.target.value);
                    setActive(0);
                }}
                onKeyDown={onKeyDown}
            />

            {open && (
                <ul
                    id={`${id}-list`}
                    role="listbox"
                    className="absolute z-20 mt-1 max-h-60 w-full overflow-auto rounded-lg border border-gray-200 bg-white py-1 shadow-lg"
                >
                    {matches.length === 0 && (
                        <li className="px-3 py-2 text-sm text-gray-500">{t('No countries found')}</li>
                    )}

                    {matches.map((country, index) => (
                        <li
                            key={country.id}
                            role="option"
                            aria-selected={String(country.id) === value}
                            className={`cursor-pointer px-3 py-2 text-sm ${index === active ? 'bg-gray-100' : ''}`}
                            onMouseDown={(e) => e.preventDefault()}
                            onMouseEnter={() => setActive(index)}
                            onClick={() => choose(country)}
                        >
                            {label(country, suffix)}
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
