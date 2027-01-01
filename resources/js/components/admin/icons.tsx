import type { ReactNode } from 'react';

/** Small outline icons, drawn inline so the admin area needs no icon package. They are decoration: the label is beside them. */
function Icon({ children, className = 'size-5' }: { children: ReactNode; className?: string }) {
    return (
        <svg
            viewBox="0 0 24 24"
            aria-hidden="true"
            focusable="false"
            className={`${className} shrink-0`}
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
        >
            {children}
        </svg>
    );
}

type IconProps = { className?: string };

export const icons = {
    overview: (p: IconProps) => (
        <Icon {...p}>
            <path d="M4 20V10m6 10V4m6 16v-7m4 7H2" />
        </Icon>
    ),
    users: (p: IconProps) => (
        <Icon {...p}>
            <circle cx="9" cy="8" r="3.2" />
            <path d="M3 20c0-3.3 2.7-5.5 6-5.5s6 2.2 6 5.5M16 5.2a3.2 3.2 0 0 1 0 5.6M18 14.8c1.8.7 3 2.3 3 5.2" />
        </Icon>
    ),
    vendors: (p: IconProps) => (
        <Icon {...p}>
            <path d="M4 10 5.5 4h13L20 10M4 10c0 1.4 1.1 2.5 2.5 2.5S9 11.4 9 10c0 1.4 1.1 2.5 2.5 2.5h1c1.4 0 2.5-1.1 2.5-2.5 0 1.4 1.1 2.5 2.5 2.5S20 11.4 20 10M5.5 12.5V20h13v-7.5M10 20v-4h4v4" />
        </Icon>
    ),
    reviews: (p: IconProps) => (
        <Icon {...p}>
            <path d="m12 3.5 2.5 5.1 5.6.8-4 4 1 5.6-5.1-2.7-5.1 2.7 1-5.6-4-4 5.6-.8Z" />
        </Icon>
    ),
    categories: (p: IconProps) => (
        <Icon {...p}>
            <rect x="4" y="4" width="6.5" height="6.5" rx="1.2" />
            <rect x="13.5" y="4" width="6.5" height="6.5" rx="1.2" />
            <rect x="4" y="13.5" width="6.5" height="6.5" rx="1.2" />
            <rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.2" />
        </Icon>
    ),
    countries: (p: IconProps) => (
        <Icon {...p}>
            <circle cx="12" cy="12" r="8.5" />
            <path d="M3.5 12h17M12 3.5c2.4 2.4 3.6 5.2 3.6 8.5s-1.2 6.1-3.6 8.500c-2.4-2.4-3.6-5.2-3.6-8.500S9.6 5.9 12 3.500Z" />
        </Icon>
    ),
    roles: (p: IconProps) => (
        <Icon {...p}>
            <path d="M12 3.5 5 6v5.500c0 4.2 2.8 7.5 7 9 4.2-1.5 7-4.8 7-9V6Z" />
            <path d="m9.2 12 2 2 3.8-4" />
        </Icon>
    ),
    admins: (p: IconProps) => (
        <Icon {...p}>
            <circle cx="12" cy="8" r="3.5" />
            <path d="M5 20c0-3.6 3.1-6 7-6s7 2.4 7 6" />
        </Icon>
    ),
    menu: (p: IconProps) => (
        <Icon {...p}>
            <path d="M4 7h16M4 12h16M4 17h16" />
        </Icon>
    ),
    close: (p: IconProps) => (
        <Icon {...p}>
            <path d="m6 6 12 12M18 6 6 18" />
        </Icon>
    ),
    account: (p: IconProps) => (
        <Icon {...p}>
            <circle cx="12" cy="8" r="3.5" />
            <path d="M5 20c0-3.6 3.1-6 7-6s7 2.4 7 6" />
        </Icon>
    ),
    bell: (p: IconProps) => (
        <Icon {...p}>
            <path d="M6 9a6 6 0 1 1 12 0c0 4 1.5 5.5 2 6.500H4c.500-1 2-2.5 2-6.500Zm4 9.500a2 2 0 0 0 4 0" />
        </Icon>
    ),
    logout: (p: IconProps) => (
        <Icon {...p}>
            <path d="M14 4h4.500A1.5 1.5 0 0 1 20 5.500v13a1.5 1.5 0 0 1-1.5 1.500H14M10 8l-4 4 4 4M6 12h10" />
        </Icon>
    ),
    chevron: (p: IconProps) => (
        <Icon {...p}>
            <path d="m6 9 6 6 6-6" />
        </Icon>
    ),
    search: (p: IconProps) => (
        <Icon {...p}>
            <circle cx="11" cy="11" r="6.5" />
            <path d="m16 16 4 4" />
        </Icon>
    ),
} as const;
