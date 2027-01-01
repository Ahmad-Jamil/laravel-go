import { readFileSync } from 'node:fs';

import { expect } from '@playwright/test';
import type { Page } from '@playwright/test';

export const password = 'Passw0rd-e2e';

export const users = {
    customer: 'customer@example.test',
    vendor: 'vendor@example.test',
    arabic: 'arabic@example.test',
} as const;

export async function logIn(page: Page, email: string) {
    await page.goto('/login');
    await page.getByLabel('Email address').fill(email);
    await page.getByLabel('Password').fill(password);
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.waitForURL((url) => !url.pathname.startsWith('/login'));
}

export async function logOut(page: Page) {
    await page.getByRole('button', { name: 'Account menu' }).click();
    await page.getByRole('button', { name: 'Log out' }).click();
    await expect(page).toHaveURL(/\/login$/);
}

/** A calendar date in Athens, the vendor's timezone, some days from now. */
export function athensDate(daysAhead: number): string {
    const moment = new Date(Date.now() + daysAhead * 86_400_000);

    return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Athens' }).format(moment);
}

export async function vendorPage(page: Page) {
    await page.goto('/vendors');
    await page
        .getByRole('link', { name: /Athens Plumbing Co/ })
        .first()
        .click();
    await expect(page.getByRole('heading', { name: 'Athens Plumbing Co', level: 1 })).toBeVisible();
}

/** The vendor offers services, so a customer chooses one before the free times are listed. */
export async function chooseService(page: Page) {
    await page.getByRole('radio', { name: /Boiler repair/ }).check();
}

/** Picks a country in the searchable country field: type to filter, then choose the match. */
export async function chooseCountry(page: Page, label: string) {
    const field = page.getByLabel('Country');
    await field.click();
    await field.fill(label.split(' (')[0]);
    await page.getByRole('option', { name: label }).click();
    await expect(field).toHaveValue(label);
}

export const adminEmail = 'admin@example.test';

/**
 * Logs in at /admin. The first login on a browser is a new device, so the code that would be texted is read from
 * the file the app writes in local development.
 */
export async function adminLogIn(page: Page) {
    await page.goto('/admin/login');
    await page.getByLabel('Email address').fill(adminEmail);
    await page.getByLabel('Password').fill(password);
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.waitForURL('**/admin/login/code');

    const line = readFileSync('storage/logs/admin-login-code.txt', 'utf8');
    const code = new RegExp(`${adminEmail} (\\d{6})`).exec(line)?.[1];
    expect(code, 'the login code the app wrote for the admin').toBeTruthy();

    await page.getByLabel('Code').fill(code ?? '');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.waitForURL((url) => url.pathname.startsWith('/admin') && !url.pathname.startsWith('/admin/login'));
}
