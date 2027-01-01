import { Head, router } from '@inertiajs/react';

import { Button, Sheet } from '../../components/ui';
import AdminLayout from '../../layouts/AdminLayout';
import PageHeader from '../../components/admin/PageHeader';
import { useTranslate } from '../../lib/i18n';

export default function NoAccess() {
    const t = useTranslate();

    return (
        <AdminLayout>
            <Head title={t('No access yet')} />

            <PageHeader title={t('No access yet')} />

            <Sheet className="mt-8">
                <p className="text-base">
                    {t('Your account has no access yet. Ask a super admin to give you a role.')}
                </p>
                <Button className="mt-5" variant="secondary" onClick={() => router.post('/admin/logout')}>
                    {t('Log out')}
                </Button>
            </Sheet>
        </AdminLayout>
    );
}
