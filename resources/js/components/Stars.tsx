import { useTranslate } from '../lib/i18n';

const path = 'M12 2.5l2.9 6.1 6.6.8-4.9 4.6 1.3 6.6L12 17.3 6.1 20.6l1.3-6.6L2.5 9.4l6.6-.8z';

function Star({ filled }: { filled: boolean }) {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" className={`size-5 ${filled ? 'fill-saffron' : 'fill-line'}`}>
            <path d={path} />
        </svg>
    );
}

/** A rating shown as stars, with the number and the count as text, so the meaning never rests on the stars alone. */
export function Rating({ rating, count, single = false }: { rating: number; count: number; single?: boolean }) {
    const t = useTranslate();

    // A few reviews say little, so a vendor with fewer than three is called new.
    if (!single && count < 3) {
        return (
            <span className="text-sm text-muted">{count === 0 ? t('New') : t('New (:count reviews)', { count })}</span>
        );
    }

    const value = rating.toFixed(1);

    return (
        <span className="inline-flex items-center gap-1.5">
            <span className="inline-flex" aria-hidden="true">
                {[1, 2, 3, 4, 5].map((n) => (
                    <Star key={n} filled={n <= Math.round(rating)} />
                ))}
            </span>
            <span className="text-sm font-semibold">
                {single
                    ? t(':count of 5 stars', { count: Math.round(rating) })
                    : t(':rating out of 5, :count reviews', { rating: value, count })}
            </span>
        </span>
    );
}

/** Pick 1 to 5 stars. A radio group, so the keyboard and screen readers work. */
export function StarsInput({
    value,
    onChange,
    legend,
    name = 'rating',
}: {
    name?: string;
    value: number;
    onChange: (rating: number) => void;
    legend: string;
}) {
    const t = useTranslate();

    return (
        <fieldset>
            <legend className="mb-1.5 block text-sm font-semibold">{legend}</legend>
            <div className="flex gap-1">
                {[1, 2, 3, 4, 5].map((n) => (
                    <label
                        key={n}
                        className="cursor-pointer rounded has-focus-visible:outline-2 has-focus-visible:outline-lapis"
                    >
                        <input
                            type="radio"
                            name={name}
                            value={n}
                            checked={value === n}
                            onChange={() => onChange(n)}
                            className="sr-only"
                        />
                        <span className="sr-only">{t(':count of 5 stars', { count: n })}</span>
                        <svg
                            viewBox="0 0 24 24"
                            aria-hidden="true"
                            className={`size-9 ${n <= value ? 'fill-saffron' : 'fill-line'}`}
                        >
                            <path d={path} />
                        </svg>
                    </label>
                ))}
            </div>
        </fieldset>
    );
}
