import { useHttp } from '@inertiajs/react';

import { useTranslate } from '../../lib/i18n';
import { Button } from '../ui';

/**
 * Asks the server to email the admin a one-time code for a critical action or a password change. The code itself
 * never comes back to the browser.
 */
export default function EmailCodeButton() {
    const t = useTranslate();
    const http = useHttp<Record<string, never>, { message: string }>({});
    const error = (http.errors as { code?: string }).code;

    return (
        <div className="space-y-2">
            <Button
                variant="secondary"
                size="sm"
                disabled={http.processing}
                onClick={() => {
                    http.post('/admin/confirmation-code').catch(() => {});
                }}
            >
                {http.processing ? t('Sending...') : t('Email me a code')}
            </Button>
            {http.response && !http.hasErrors && (
                <p role="status" className="text-sm text-muted">
                    {http.response.message}
                </p>
            )}
            {error && (
                <p role="alert" className="text-sm font-semibold text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}
