import type { Page } from '@playwright/test';

import { expect, test } from './fixtures';
import { athensDate, chooseService, vendorPage } from './helpers';

const bell = (page: Page) => page.getByRole('button', { name: /^Notifications/ });
const panel = (page: Page) => page.locator('#notifications-panel');

async function book(page: Page, daysAhead: number, note: string) {
    await vendorPage(page);

    await chooseService(page);
    await page.getByLabel('Day').fill(athensDate(daysAhead));
    await page.getByRole('list', { name: 'Free times' }).getByRole('button').first().click();
    await page.getByLabel('Note (optional)').fill(note);
    await page.getByRole('button', { name: 'Book appointment' }).click();
    await expect(page.getByText('Appointment booked.')).toBeVisible();
}

test('a booking reaches the vendor, who opens it from the bell', async ({ customer, vendor }) => {
    await book(customer, 6, 'Dripping shower');

    await vendor.goto('/');
    await expect(bell(vendor)).toHaveAccessibleName(/Notifications, \d+ unread/);

    await vendor.waitForLoadState('networkidle');
    await bell(vendor).click();
    const item = panel(vendor)
        .getByRole('button', { name: /Unread: Customer Carla booked/ })
        .first();
    await expect(item).toBeVisible();

    await item.click();
    await expect(vendor).toHaveURL(/\/appointments\?tab=with-me$/);

    await bell(vendor).click();
    await expect(
        panel(vendor)
            .getByRole('button', { name: /^Customer Carla booked/ })
            .first(),
    ).toBeVisible();
});

test('the customer is told when the vendor cancels, and can mark everything read', async ({ customer, vendor }) => {
    await book(customer, 7, 'Radiator');

    await vendor.goto('/appointments?tab=with-me&view=list');
    const row = vendor
        .getByRole('region', { name: 'Appointments booked with me' })
        .getByRole('listitem')
        .filter({ hasText: 'Radiator' });
    await row.getByRole('button', { name: 'Cancel appointment' }).click();
    await vendor.getByRole('dialog').getByRole('button', { name: 'Cancel appointment' }).click();
    await expect(vendor.getByText('Appointment cancelled.')).toBeVisible();

    await customer.goto('/');
    await expect(bell(customer)).toHaveAccessibleName(/Notifications, \d+ unread/);

    await bell(customer).click();
    await expect(
        panel(customer)
            .getByText(/Athens Plumbing Co cancelled your appointment on/)
            .first(),
    ).toBeVisible();

    await panel(customer).getByRole('button', { name: 'Mark all read' }).click();
    await expect(bell(customer)).toHaveAccessibleName('Notifications');
});

test('the history page lists notifications, newest first', async ({ customer, vendor }) => {
    await book(customer, 8, 'Gutter');

    await vendor.goto('/notifications');
    await expect(vendor.getByRole('heading', { name: 'Notifications', level: 1 })).toBeVisible();
    await expect(vendor.getByRole('list').getByRole('button').first()).toContainText('Customer Carla booked');
});
