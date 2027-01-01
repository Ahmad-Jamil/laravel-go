import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { useTranslate } from '../../lib/i18n';
import { buttonClass } from '../ui';

export type Column<T> = {
    key: string;
    header: string;
    /** The first column names the row, so it is the row header for screen readers. */
    rowHeader?: boolean;
    className?: string;
    cell: (row: T) => ReactNode;
};

export type PageLinks = {
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
};

/** Previous and next links with the page count. It shows nothing when everything fits on one page. */
export function Pagination({ page, className = '' }: { page: PageLinks; className?: string }) {
    const t = useTranslate();

    if (page.last_page <= 1) return null;

    return (
        <nav aria-label={t('Pages')} className={`flex items-center justify-between gap-3 ${className}`}>
            {page.prev_page_url ? (
                <Link href={page.prev_page_url} preserveScroll className={buttonClass('secondary', 'sm')}>
                    {t('Previous')}
                </Link>
            ) : (
                <span />
            )}

            <span className="text-sm text-muted">
                {t('Page :page of :pages', { page: page.current_page, pages: page.last_page })}
            </span>

            {page.next_page_url ? (
                <Link href={page.next_page_url} preserveScroll className={buttonClass('secondary', 'sm')}>
                    {t('Next')}
                </Link>
            ) : (
                <span />
            )}
        </nav>
    );
}

/** A real table: a captioned header row, aligned columns, a hover row, an empty message and the shared pagination. */
export default function DataTable<T>({
    caption,
    columns,
    rows,
    rowKey,
    empty,
    page,
    actions,
}: {
    /** Names the table for screen readers; it is not shown. */
    caption: string;
    columns: Column<T>[];
    rows: T[];
    rowKey: (row: T) => string | number;
    empty: string;
    page?: PageLinks | null;
    /** The trailing cell of a row, such as its buttons. */
    actions?: { header: string; cell: (row: T) => ReactNode };
}) {
    return (
        <div className="overflow-hidden rounded-xl border border-line bg-white">
            {rows.length === 0 ? (
                <p className="p-6 text-base text-muted">{empty}</p>
            ) : (
                <div className="overflow-x-auto" role="region" tabIndex={0} aria-label={caption}>
                    <table className="w-full text-start text-base">
                        <caption className="sr-only">{caption}</caption>
                        <thead className="bg-paper">
                            <tr className="border-b border-line text-sm text-muted">
                                {columns.map((column) => (
                                    <th
                                        key={column.key}
                                        scope="col"
                                        className={`whitespace-nowrap px-4 py-3 text-start font-semibold first:sm:ps-6 ${column.className ?? ''}`}
                                    >
                                        {column.header}
                                    </th>
                                ))}
                                {actions && (
                                    <th scope="col" className="px-4 py-3 text-end font-semibold last:sm:pe-6">
                                        {actions.header}
                                    </th>
                                )}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-line">
                            {rows.map((row) => (
                                <tr key={rowKey(row)} className="hover:bg-paper/70 focus-within:bg-paper/70">
                                    {columns.map((column) =>
                                        column.rowHeader ? (
                                            <th
                                                key={column.key}
                                                scope="row"
                                                className={`px-4 py-3 text-start font-semibold first:sm:ps-6 ${column.className ?? ''}`}
                                            >
                                                {column.cell(row)}
                                            </th>
                                        ) : (
                                            <td key={column.key} className={`px-4 py-3 ${column.className ?? ''}`}>
                                                {column.cell(row)}
                                            </td>
                                        ),
                                    )}
                                    {actions && (
                                        <td className="px-4 py-3 text-end last:sm:pe-6">{actions.cell(row)}</td>
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {page && <Pagination page={page} className="border-t border-line p-4 sm:px-6" />}
        </div>
    );
}
