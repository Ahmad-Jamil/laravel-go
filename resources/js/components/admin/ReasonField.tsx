import { useTranslate } from '../../lib/i18n';
import { Field, inputClass } from '../ui';

/** The reason every admin action asks for. The server checks it again and keeps it in the log. */
export default function ReasonField({
    id = 'reason',
    value,
    onChange,
    error,
}: {
    id?: string;
    value: string;
    onChange: (value: string) => void;
    error?: string;
}) {
    const t = useTranslate();

    return (
        <Field label={t('Reason (kept in the log)')} htmlFor={id} hint={t('At least 10 characters.')} error={error}>
            <textarea
                id={id}
                rows={3}
                maxLength={1000}
                value={value}
                onChange={(e) => onChange(e.target.value)}
                className={inputClass}
                required
            />
        </Field>
    );
}
