import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppointmentDetail, { useStatusLabel } from '../../../components/admin/AppointmentDetail';
import CriticalActionDialog, { type Confirmation } from '../../../components/admin/CriticalActionDialog';
import StaffNotes from '../../../components/admin/StaffNotes';
import { Button, buttonClass, Notice, Sheet } from '../../../components/ui';
import AdminLayout from '../../../layouts/AdminLayout';
import { useAdminTime, useCan } from '../../../lib/adminTime';
import { useTranslate } from '../../../lib/i18n';
import type { AppointmentFull, AppointmentHistory, UserDetail } from '../../../types/adminUser';

// The limits of actions.SendActivationReminders.
const reminderLimit = 3;
const reminderGapMs = 24 * 60 * 60 * 1000;

const statuses = ['booked', 'completed', 'no_show', 'cancelled'];
const reload = ['history', 'filters'];

export default function Show({
    person,
    history,
    filters,
    appointment,
}: {
    person: UserDetail;
    history?: AppointmentHistory;
    filters?: { status: string };
    appointment?: AppointmentFull;
}) {
    const t = useTranslate();
    const time = useAdminTime();
    const can = useCan();
    const statusLabel = useStatusLabel();
    const { status: notice, errors } = usePage<{ status?: string | null; errors: Record<string, string> }>().props;
    const [openId, setOpenId] = useState<number | null>(appointment?.id ?? null);
    const [suspending, setSuspending] = useState(false);
    const [processing, setProcessing] = useState(false);

    const status = filters?.status ?? '';
    const historyUrl = `/admin/users/${person.id}/appointments`;
    const back = (typeof window !== 'undefined' && window.sessionStorage.getItem('adminUsersList')) || '/admin/users';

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

    const userUrl = `/admin/users/${person.id}`;
    const changeSuspension = (confirmation: Confirmation) => {
        setProcessing(true);
        const options = {
            preserveScroll: true,
            onSuccess: () => setSuspending(false),
            onFinish: () => setProcessing(false),
        };
        if (person.suspended_at) {
            router.delete(`${userUrl}/suspension`, { ...options, data: confirmation });
        } else {
            router.post(`${userUrl}/suspension`, confirmation, options);
        }
    };
    const endSessions = () => {
        if (window.confirm(t('Log this user out on every device?'))) {
            router.delete(`${userUrl}/sessions`, { preserveScroll: true });
        }
    };

    const reminders = person.reminders;
    const notActivated = !person.email_verified_at && !person.deleted_at && !person.blocked_at;
    const lastReminder = reminders.last_at ? new Date(reminders.last_at).getTime() : null;
    const reminderBlock =
        reminders.count >= reminderLimit
            ? t('The limit of :count reminders has been reached.', { count: reminderLimit })
            : lastReminder !== null && Date.now() - lastReminder < reminderGapMs
              ? t('A reminder was sent less than 24 hours ago.')
              : null;

    const opened = appointment && appointment.id === openId ? appointment : null;
    const counts = Object.entries(person.appointments);
    const fields: [string, string][] = [
        [t('Email'), person.email],
        [t('Phone'), person.phone ?? '—'],
        [t('Country'), person.country || '—'],
        [t('Registered'), time.dateTime(person.created_at)],
        [t('Email verified'), person.email_verified_at ? time.dateTime(person.email_verified_at) : t('Not activated')],
        [
            t('Blocked'),
            person.blocked_at
                ? t(':date (:count of :limit no-shows)', {
                      date: time.dateTime(person.blocked_at),
                      count: person.no_shows,
                      limit: person.no_show_limit,
                  })
                : t('No (:count of :limit no-shows)', { count: person.no_shows, limit: person.no_show_limit }),
        ],
        [t('Last login'), person.last_login_at ? time.dateTime(person.last_login_at) : '—'],
        [t('Reviews written'), String(person.reviews)],
    ];

    return (
        <AdminLayout>
            <Head title={person.name} />

            <Link href={back} className="text-sm underline">
                {t('Back to users')}
            </Link>

            <h1 className="mt-3 font-display text-4xl font-bold sm:text-5xl">{person.name}</h1>
            {notice && <Notice className="mt-6">{notice}</Notice>}
            {person.deleted_at && (
                <p className="mt-2 text-base text-muted">
                    {t('Account deleted on :date', { date: time.date(person.deleted_at) })}
                </p>
            )}
            {person.suspended_at && (
                <p className="mt-2 text-base text-muted">
                    {t('Suspended on :date by :admin: :reason', {
                        date: time.dateTime(person.suspended_at),
                        admin: person.suspended_by ?? '—',
                        reason: person.suspended_reason ?? '—',
                    })}
                </p>
            )}
            {!person.revealed && !person.deleted_at && !can('users.view_contact') && (
                <p className="mt-2 text-sm text-muted">{t('Contact details are hidden for your role.')}</p>
            )}

            {!person.deleted_at && (
                <div className="mt-4 flex flex-wrap gap-3">
                    {person.blocked_at && can('users.unblock') && (
                        <Button
                            variant="secondary"
                            onClick={() => router.delete(`${userUrl}/block`, { preserveScroll: true })}
                        >
                            {t('Unblock')}
                        </Button>
                    )}
                    {can('users.suspend') &&
                        (person.suspended_at ? (
                            <Button variant="secondary" onClick={() => setSuspending(true)}>
                                {t('Reactivate')}
                            </Button>
                        ) : (
                            <Button variant="danger" onClick={() => setSuspending(true)}>
                                {t('Suspend')}
                            </Button>
                        ))}
                    {can('users.send_password_reset') && (
                        <Button
                            variant="secondary"
                            onClick={() => router.post(`${userUrl}/password-reset`, {}, { preserveScroll: true })}
                        >
                            {t('Send password reset')}
                        </Button>
                    )}
                    {can('users.logout_everywhere') && (
                        <Button variant="secondary" onClick={endSessions}>
                            {t('Log out everywhere')}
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
                    {!person.email_verified_at && !person.deleted_at && (
                        <>
                            <dt className="text-muted">{t('Reminders')}</dt>
                            <dd className="font-medium">
                                {reminders.count === 0 || !reminders.last_at
                                    ? t('Never reminded')
                                    : t('Reminders sent: :count (last :date)', {
                                          count: reminders.count,
                                          date: time.dateTime(reminders.last_at),
                                      })}
                                {notActivated && can('users.send_reminder') && (
                                    <span className="mt-2 block">
                                        <Button
                                            type="button"
                                            size="sm"
                                            disabled={reminderBlock !== null}
                                            onClick={() =>
                                                router.post(
                                                    `/admin/users/${person.id}/reminders`,
                                                    {},
                                                    { preserveScroll: true },
                                                )
                                            }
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
                    <dt className="text-muted">{t('Vendor')}</dt>
                    <dd className="font-medium">
                        {person.vendor_id ? (
                            <Link href={`/admin/vendors/${person.vendor_id}`} className="underline">
                                {t('Open the vendor')}
                            </Link>
                        ) : (
                            '—'
                        )}
                    </dd>
                </dl>
            </Sheet>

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
                                                    <p className="truncate font-semibold">{row.vendor_name}</p>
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

            {person.notes && <StaffNotes notes={person.notes} url={`${userUrl}/notes`} />}

            <CriticalActionDialog
                open={suspending}
                title={person.suspended_at ? t('Reactivate this user?') : t('Suspend this user?')}
                description={
                    person.suspended_at
                        ? t('The user can log in again, unless they are blocked for no-shows. They are emailed.')
                        : t(
                              'The user is logged out and cannot log in until reactivated. They are emailed a fixed message, never your reason.',
                          )
                }
                confirmLabel={person.suspended_at ? t('Reactivate user') : t('Suspend user')}
                processing={processing}
                errors={errors}
                onConfirm={changeSuspension}
                onCancel={() => setSuspending(false)}
            />
        </AdminLayout>
    );
}
