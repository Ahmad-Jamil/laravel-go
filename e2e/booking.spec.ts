import type { Page } from '@playwright/test';

import { expect, test } from './fixtures';
import { athensDate, vendorPage } from './helpers';

async function book(page: Page, daysAhead: number, note: string) {
    await vendorPage(page);

    await page.getByLabel('Day').fill(athensDate(daysAhead));
    const slots = page.getByRole('list', { name: 'Free times' }).getByRole('button');
    await expect(slots.first()).toBeVisible();

    await slots.first().click();
    await page.getByLabel('Note (optional)').fill(note);
    await page.getByRole('button', { name: 'Book appointment' }).click();

    await expect(page).toHaveURL(/\/appointments$/);
    await expect(page.getByText('Appointment booked.')).toBeVisible();
    await expect(page.getByText(note)).toBeVisible();
}

test('a customer books, changes the time and cancels an appointment', async ({ customer }) => {
    await book(customer, 2, 'Leaking kitchen tap');

    const row = customer.getByRole('listitem').filter({ hasText: 'Leaking kitchen tap' });
    await expect(row.getByText('Athens Plumbing Co')).toBeVisible();

    await row.getByRole('button', { name: 'Change time' }).click();
    await customer.getByLabel('Day').fill(athensDate(3));
    await row.getByRole('list', { name: 'Free times' }).getByRole('button').nth(2).click();
    await row.getByRole('button', { name: 'Move appointment' }).click();
    await expect(customer.getByText('Appointment rescheduled.')).toBeVisible();

    await row.getByRole('button', { name: 'Cancel appointment' }).click();
    await customer.getByRole('dialog').getByRole('button', { name: 'Cancel appointment' }).click();

    await expect(customer.getByText('Appointment cancelled.')).toBeVisible();
    await expect(customer.getByText('Past and cancelled')).toBeVisible();
});

test('a booked slot is taken, and the vendor sees and cancels the appointment', async ({ customer, vendor }) => {
    await book(customer, 4, 'Boiler service');

    await vendor.goto('/appointments');
    const withMe = vendor.getByRole('region', { name: 'Appointments booked with me' });
    const row = withMe.getByRole('listitem').filter({ hasText: 'Boiler service' });
    await expect(row.getByText('Customer Carla')).toBeVisible();

    await row.getByRole('button', { name: 'Cancel appointment' }).click();
    await vendor.getByRole('dialog').getByRole('button', { name: 'Cancel appointment' }).click();
    await expect(vendor.getByText('Appointment cancelled.')).toBeVisible();

    await customer.goto('/appointments');
    await expect(customer.getByText('Cancelled by the vendor')).toBeVisible();
});

test('a slot that was booked is no longer offered to anyone', async ({ customer, vendor }) => {
    const slotsUrl = `/vendors/1/slots?date=${athensDate(5)}`;
    const offered: { slots: string[] } = await customer.request.get(slotsUrl).then((r) => r.json());

    await vendorPage(customer);
    await customer.getByLabel('Day').fill(athensDate(5));
    await customer.getByRole('list', { name: 'Free times' }).getByRole('button').first().click();
    await customer.getByRole('button', { name: 'Book appointment' }).click();
    await expect(customer.getByText('Appointment booked.')).toBeVisible();

    const remaining: { slots: string[] } = await vendor.request.get(slotsUrl).then((r) => r.json());
    expect(remaining.slots).toHaveLength(offered.slots.length - 1);
    expect(remaining.slots).not.toContain(offered.slots[0]);
});

test('a vendor cannot book its own page', async ({ vendor }) => {
    await vendorPage(vendor);

    await expect(vendor.getByText('You cannot book your own vendor.')).toBeVisible();
    await expect(vendor.getByRole('button', { name: 'Book appointment' })).toHaveCount(0);
});

test('a vendor sees two sections: appointments I booked, and appointments booked with me', async ({
    customer,
    vendor,
}) => {
    await book(customer, 10, 'Water heater');

    await vendor.goto('/');
    await vendor.getByRole('button', { name: 'Account menu' }).click();
    await vendor.getByRole('link', { name: 'My appointments' }).click();

    const mine = vendor.getByRole('region', { name: 'Appointments I booked' });
    const withMe = vendor.getByRole('region', { name: 'Appointments booked with me' });
    await expect(mine).toBeVisible();
    await expect(withMe.getByText('Water heater')).toBeVisible();
    await expect(mine.getByText('Water heater')).toHaveCount(0);
    await expect(
        withMe.getByRole('listitem').filter({ hasText: 'Water heater' }).getByRole('button', { name: 'Change time' }),
    ).toBeVisible();

    await customer.goto('/appointments');
    await expect(customer.getByRole('region', { name: 'Appointments booked with me' })).toHaveCount(0);
    await expect(customer.getByText('Water heater')).toBeVisible();
});
