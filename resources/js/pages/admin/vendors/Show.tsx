import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppointmentDetail, { useStatusLabel } from '../../../components/admin/AppointmentDetail';
import ReasonField from '../../../components/admin/ReasonField';
import StaffNotes from '../../../components/admin/StaffNotes';
import { Button, buttonClass, ConfirmDialog, Notice, Sheet } from '../../../components/ui';
import StatusBadge from '../../../components/admin/StatusBadge';
import AdminLayout from '../../../layouts/AdminLayout';
import PageHeader from '../../../components/admin/PageHeader';
import { useAdminTime, useCan } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { AppointmentFull, VendorDetail, VendorHistory } from '../../../types/adminVendor';

// The limits of actions.SendActivationReminders.
const reminderLimit = 3;
const reminderGapMs = 24 * 60 * 60 * 1000;

const statuses = ['booked', 'completed', 'no_show', 'cancelled'];
const reload = ['history', 'filters'];
const labels = { pending: 'Pending', active: 'Active', disabled: 'Disabled' };

export default function Show({
    vendor,
    history,
    filters,
    appointment,
}: {
    vendor: VendorDetail;
    history?: VendorHistory;
    filters?: { status: string };
    appointment?: AppointmentFull;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const can = useCan();
    const statusLabel = useStatusLabel();
    const {
        status: notice,
        errors,
        locale,
    } = usePage<{
        status?: string | null;
        errors: Record<string, string>;
        locale: string;
    }>().props;
    const [openId, setOpenId] = useState<number | null>(appointment?.id ?? null);
    const [action, setAction] = useState<'disable' | 'enable' | 'reminder' | null>(null);
    const [reason, setReason] = useState('');
    const [processing, setProcessing] = useState(false);

    const status = filters?.status ?? '';
    const historyUrl = `/admin/vendors/${vendor.id}/appointments`;
    const back =
        (typeof window !== 'undefined' && window.sessionStorage.getItem('adminVendorsList')) || '/admin/vendors';
    const day = (weekday: number) =>
        new Intl.DateTimeFormat(locale.replace('_', '-'), { weekday: 'long', timeZone: 'UTC' }).format(
            new Date(Date.UTC(2024, 0, 7 + weekday)),
        );

    // The history belongs to its own route, so the page asks for it when it opens.
    useEffect(() => {
        if (!history && can('appointments.view')) {
            router.get(historyUrl, {}, { only: reload, preserveState: true, preserveScroll: true, replace: true });
        }
    }, []);

    const filter = (value: string) =>
        router.get(historyUrl, value ? { status: value } : {}, {
            only: reload,
            preserveState: true,
            preserveScroll: true,
        });

    const toggle = (id: number) => {
        if (openId === id) {
            setOpenId(null);

            return;
        }
        setOpenId(id);
        if (appointment?.id !== id) {
            router.get(`${historyUrl}/${id}`, status ? { status } : {}, {
                only: ['appointment'],
                preserveState: true,
                preserveScroll: true,
            });
        }
    };

    const close = () => {
        setAction(null);
        setReason('');
    };

    const confirm = () => {
        setProcessing(true);

        const options = {
            preserveScroll: true,
            onSuccess: close,
            onError: (problems: Record<string, string>) => {
                if (!problems.reason) close();
            },
            onFinish: () => setProcessing(false),
        };
        const url = `/admin/vendors/${vendor.id}/disabled`;

        if (action === 'disable') router.post(url, { reason }, options);
        if (action === 'enable') router.delete(url, { ...options, data: { reason } });
        if (action === 'reminder') router.post(`/admin/vendors/${vendor.id}/reminders`, { reason }, options);
    };

    const reminders = vendor.reminders;
    const notActivated = !vendor.email_verified_at && !vendor.deleted_at;
    const lastReminder = reminders.last_at ? new Date(reminders.last_at).getTime() : null;
    const reminderBlock =
        reminders.count >= reminderLimit
            ? t('The limit of :count reminders has been reached.', { count: reminderLimit })
            : lastReminder !== null && Date.now() - lastReminder < reminderGapMs
              ? t('A reminder was sent less than 24 hours ago.')
              : null;

    const opened = appointment && appointment.id === openId ? appointment : null;
    const counts = Object.entries(vendor.appointments);
    const address = [vendor.street, vendor.area, vendor.city, vendor.postal_code].filter(Boolean).join(', ');
    const yes = (value: boolean) => (value ? t('Yes') : t('No'));
    const fields: [string, string][] = [
        [t('Type'), vendor.type === 'company' ? t('Company') : t('Individual')],
        [t('Category'), vendor.category ? t(vendor.category) : '—'],
        [t('Country'), vendor.country || '—'],
        [t('Email'), vendor.email],
        [t('Phone'), vendor.phone || '—'],
        [t('Address'), address || '—'],
        [t('Description'), vendor.description || '—'],
        [
            t('Visibility'),
            vendor.paused_at
                ? t('Paused since :date', { date: time.dateTime(vendor.paused_at) })
                : vendor.listed
                  ? t('Listed')
                  : t('Not listed'),
        ],
        [t('Booking enabled'), yes(vendor.booking_enabled)],
        [t('Requires approval'), yes(vendor.requires_approval)],
        [t('Capacity'), String(vendor.capacity)],
        [t('Slot length'), t(':count minutes', { count: vendor.slot_minutes })],
        [t('Time zone'), vendor.timezone ?? '—'],
        [
            t('Rating'),
            vendor.average_rating === null
                ? t('No reviews')
                : t(':rating from :count reviews', { rating: vendor.average_rating.toFixed(1), count: vendor.reviews }),
        ],
        [t('Tax number'), vendor.has_tax_number ? t('On file') : t('Not on file')],
        [t('Registered'), time.dateTime(vendor.created_at)],
        [t('Email verified'), vendor.email_verified_at ? time.dateTime(vendor.email_verified_at) : t('Not activated')],
    ];

    return (
        <AdminLayout>
            <Head title={vendor.name} />

            <Link href={back} className="text-sm underline">
                {t('Back to vendors')}
            </Link>

            <div className="mt-3">
                <PageHeader
                    title={vendor.name}
                    action={<StatusBadge status={vendor.status} label={t(labels[vendor.status])} />}
                />
            </div>
            {notice && <Notice className="mt-6">{notice}</Notice>}
            {vendor.deleted_at && (
                <p className="mt-2 text-base text-muted">
                    {t('Closed on :date', { date: time.date(vendor.deleted_at) })}
                </p>
            )}
            {vendor.status === 'disabled' && (
                <p className="mt-2 text-base text-muted">
                    {vendor.disabled_at
                        ? t('Disabled on :date by :admin: :reason', {
                              date: time.dateTime(vendor.disabled_at),
                              admin: vendor.disabled_by ?? '—',
                              reason: vendor.disabled_reason ?? '—',
                          })
                        : t('Disabled before records were kept.')}
                </p>
            )}
            {!vendor.revealed && !vendor.deleted_at && !can('users.view_contact') && (
                <p className="mt-2 text-sm text-muted">{t('Contact details are hidden for your role.')}</p>
            )}

            {!vendor.deleted_at && (
                <div className="mt-4 flex flex-wrap gap-3">
                    {vendor.status === 'disabled'
                        ? can('vendors.enable') && (
                              <Button variant="secondary" onClick={() => setAction('enable')}>
                                  {t('Enable')}
                              </Button>
                          )
                        : can('vendors.disable') && (
                              <Button variant="danger" onClick={() => setAction('disable')}>
                                  {t('Disable')}
                              </Button>
                          )}
                </div>
            )}

            <Sheet className="mt-6">
                <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
                    {fields.map(([label, value]) => (
                        <div key={label} className="contents">
                            <dt className="text-muted">{label}</dt>
                            <dd className="font-medium break-words">{value}</dd>
                        </div>
                    ))}
                    <dt className="text-muted">{t('Appointments')}</dt>
                    <dd className="font-medium">
                        {counts.length === 0
                            ? '—'
                            : counts.map(([name, total]) => `${statusLabel(name)}: ${total}`).join(' · ')}
                    </dd>
                    <dt className="text-muted">{t('Services')}</dt>
                    <dd className="font-medium">
                        {vendor.services.length === 0
                            ? '—'
                            : vendor.services.map((service) => (
                                  <span key={service.id} className="block">
                                      {service.name} · {t(':count minutes', { count: service.duration_minutes })}
                                      {service.price_cents !== null && ` · ${(service.price_cents / 100).toFixed(2)}`}
                                      {!service.active && ` · ${t('Inactive')}`}
                                  </span>
                              ))}
                    </dd>
                    <dt className="text-muted">{t('Working hours')}</dt>
                    <dd className="font-medium">
                        {vendor.hours.length === 0
                            ? '—'
                            : vendor.hours.map((hours, index) => (
                                  <span key={index} className="block">
                                      {day(hours.weekday)} · {hours.opens_at} - {hours.closes_at}
                                  </span>
                              ))}
                    </dd>
                    {!vendor.email_verified_at && !vendor.deleted_at && (
                        <>
                            <dt className="text-muted">{t('Reminders')}</dt>
                            <dd className="font-medium">
                                {reminders.count === 0 || !reminders.last_at
                                    ? t('Never reminded')
                                    : t('Reminders sent: :count (last :date)', {
                                          count: reminders.count,
                                          date: time.dateTime(reminders.last_at),
                                      })}
                                {notActivated && can('vendors.send_reminder') && (
                                    <span className="mt-2 block">
                                        <Button
                                            type="button"
                                            size="sm"
                                            disabled={reminderBlock !== null}
                                            onClick={() => setAction('reminder')}
                                        >
                                            {t('Send reminder')}
                                        </Button>
                                        {reminderBlock && (
                                            <span className="ms-3 text-sm text-muted">{reminderBlock}</span>
                                        )}
                                    </span>
                                )}
                            </dd>
                        </>
                    )}
                </dl>
            </Sheet>

            <section className="mt-10">
                <h2 className="font-display text-2xl font-bold">{t('Assigned user')}</h2>
                <Sheet className="mt-4">
                    {vendor.owner_deleted ? (
                        <p className="text-base text-muted">{t('Account deleted')}</p>
                    ) : (
                        <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
                            <dt className="text-muted">{t('Name')}</dt>
                            <dd className="font-medium">{vendor.owner.name}</dd>
                            <dt className="text-muted">{t('Email')}</dt>
                            <dd className="font-medium break-words">{vendor.owner.email}</dd>
                            <dt className="text-muted">{t('Country')}</dt>
                            <dd className="font-medium">{vendor.owner_country || '—'}</dd>
                            <dt className="text-muted">{t('Status')}</dt>
                            <dd className="font-medium">
                                {vendor.owner.email_verified_at ? t('Activated') : t('Not activated')}
                                {vendor.owner.blocked_at && ` · ${t('Blocked')}`}
                            </dd>
                        </dl>
                    )}
                    <Link href={`/admin/users/${vendor.owner.id}`} className="mt-4 inline-block text-sm underline">
                        {t('Open the user')}
                    </Link>
                </Sheet>
            </section>

            {can('appointments.view') && (
                <section className="mt-10">
                    <div className="flex flex-wrap items-end justify-between gap-4">
                        <h2 className="font-display text-2xl font-bold">{t('Appointments')}</h2>
                        <label className="text-sm">
                            <span className="me-2 text-muted">{t('Status')}</span>
                            <select
                                value={status}
                                onChange={(e) => filter(e.target.value)}
                                className="rounded-lg border border-line bg-paper px-3 py-2"
                            >
                                <option value="">{t('All')}</option>
                                {statuses.map((value) => (
                                    <option key={value} value={value}>
                                        {statusLabel(value)}
                                    </option>
                                ))}
                            </select>
                        </label>
                    </div>

                    <div className="mt-4 grid gap-6 lg:grid-cols-[1fr_minmax(0,24rem)]">
                        <Sheet className="!p-0">
                            {!history ? (
                                <p className="p-6 text-base text-muted">{t('Loading…')}</p>
                            ) : history.data.length === 0 ? (
                                <p className="p-6 text-base text-muted">{t('No appointments.')}</p>
                            ) : (
                                <ul className="divide-y divide-line">
                                    {history.data.map((row) => (
                                        <li key={row.id}>
                                            <button
                                                type="button"
                                                onClick={() => toggle(row.id)}
                                                aria-expanded={openId === row.id}
                                                className={`flex w-full flex-wrap items-center gap-3 p-4 text-start hover:bg-surface sm:px-6 ${
                                                    openId === row.id ? 'bg-surface' : ''
                                                }`}
                                            >
                                                <div className="min-w-0 flex-1">
                                                    <p className="truncate font-semibold">{row.customer_name || '—'}</p>
                                                    <p className="truncate text-sm text-muted">
                                                        {time.dateTime(row.starts_at)} · {row.service_name ?? '—'}
                                                    </p>
                                                </div>
                                                <span className="rounded-full border border-edge px-3 py-1 text-xs font-semibold">
                                                    {statusLabel(row.status)}
                                                </span>
                                            </button>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </Sheet>

                        {opened && (
                            <Sheet>
                                <AppointmentDetail appointment={opened} />
                            </Sheet>
                        )}
                    </div>

                    {history && history.last_page > 1 && (
                        <nav aria-label={t('Pages')} className="mt-6 flex items-center justify-between gap-3">
                            {history.prev_page_url ? (
                                <Link
                                    href={history.prev_page_url}
                                    only={reload}
                                    preserveScroll
                                    className={buttonClass('secondary', 'sm')}
                                >
                                    {t('Previous')}
                                </Link>
                            ) : (
                                <span />
                            )}
                            <span className="text-sm text-muted">
                                {t('Page :page of :pages', { page: history.current_page, pages: history.last_page })}
                            </span>
                            {history.next_page_url ? (
                                <Link
                                    href={history.next_page_url}
                                    only={reload}
                                    preserveScroll
                                    className={buttonClass('secondary', 'sm')}
                                >
                                    {t('Next')}
                                </Link>
                            ) : (
                                <span />
                            )}
                        </nav>
                    )}
                </section>
            )}

            {vendor.notes && <StaffNotes notes={vendor.notes} url={`/admin/vendors/${vendor.id}/notes`} />}

            <ConfirmDialog
                open={action !== null}
                title={
                    action === 'reminder'
                        ? t('Send an activation reminder?')
                        : action === 'enable'
                          ? t('Enable this vendor?')
                          : t('Disable this vendor?')
                }
                description={
                    action === 'reminder'
                        ? t('The vendor is emailed the activation link again.')
                        : action === 'enable'
                          ? t("The vendor comes back to the status its owner's email verification allows.")
                          : t(
                                'The vendor disappears from the site and its upcoming appointments are cancelled. Customers are told.',
                            )
                }
                confirmLabel={
                    action === 'reminder'
                        ? t('Send reminder')
                        : action === 'enable'
                          ? t('Enable vendor')
                          : t('Disable vendor')
                }
                processing={processing}
                onConfirm={confirm}
                onCancel={close}
            >
                <ReasonField value={reason} onChange={setReason} error={errors.reason} />
            </ConfirmDialog>
        </AdminLayout>
    );
}
