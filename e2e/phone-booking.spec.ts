import { expect, test } from './fixtures';
import { athensDate } from './helpers';

// The seeded customer has the phone 6900000001 on their profile, in Greece.

async function pickSlot(page: import('@playwright/test').Page, daysAhead: number) {
    await page.getByLabel('Service').selectOption({ index: 1 });
    await page.getByLabel('Day').fill(athensDate(daysAhead));
    const slots = page.getByRole('list', { name: 'Free times' }).getByRole('button');
    await expect(slots.first()).toBeVisible();
    await slots.first().click();
}

test('a vendor books for a customer who phoned and has an account, and the customer confirms', async ({
    customer,
    vendor,
}) => {
    await vendor.goto('/vendor/appointments/create');
    await vendor.getByLabel('Phone', { exact: true }).fill('6900000001');
    await vendor.getByRole('button', { name: 'Find customer' }).click();

    // Only part of the name is shown.
    const candidate = vendor.getByRole('radio', { name: /Customer C\./ });
    await expect(candidate).toBeVisible();
    await expect(vendor.getByText('Customer Carla')).toHaveCount(0);
    await candidate.check();

    await pickSlot(vendor, 14);
    await vendor.getByLabel('Note (optional)').fill('Phoned about the boiler');
    await vendor.getByRole('button', { name: 'Book appointment' }).click();

    await expect(vendor).toHaveURL(/\/appointments\?tab=with-me/);
    await expect(vendor.getByText('Appointment booked for Customer Carla.')).toBeVisible();

    // The customer sees who booked it, and confirms it.
    await customer.goto('/appointments');
    const row = customer.getByRole('listitem').filter({ hasText: 'Phoned about the boiler' });
    await expect(row.getByText('Booked by the vendor')).toBeVisible();
    await row.getByRole('button', { name: 'Confirm' }).click();
    await expect(customer.getByText('Appointment confirmed.')).toBeVisible();
    await expect(row.getByRole('button', { name: 'Confirm' })).toHaveCount(0);
});

test('a customer can say a vendor-booked appointment is not theirs', async ({ customer, vendor }) => {
    await vendor.goto('/vendor/appointments/create');
    await vendor.getByLabel('Phone', { exact: true }).fill('6900000001');
    await vendor.getByRole('button', { name: 'Find customer' }).click();
    await vendor.getByRole('radio', { name: /Customer C\./ }).check();
    await pickSlot(vendor, 15);
    await vendor.getByLabel('Note (optional)').fill('Not mine');
    await vendor.getByRole('button', { name: 'Book appointment' }).click();
    await expect(vendor.getByText('Appointment booked for Customer Carla.')).toBeVisible();

    await customer.goto('/appointments');
    const row = customer.getByRole('listitem').filter({ hasText: 'Not mine' });
    await row.getByRole('button', { name: 'This is not mine' }).click();
    await customer.getByRole('dialog').getByRole('button', { name: 'Cancel appointment' }).click();
    await expect(customer.getByText('Appointment cancelled.')).toBeVisible();
});

test('a vendor books for someone with no account, and finds them again by name', async ({ vendor }) => {
    await vendor.goto('/vendor/appointments/create');
    await vendor.getByLabel('Phone', { exact: true }).fill('6911111111');
    await vendor.getByLabel('Name', { exact: true }).fill('Nikos Walk-in');
    await vendor.getByRole('button', { name: 'Find customer' }).click();
    await expect(vendor.getByText('Nobody found. Add a new customer.')).toBeVisible();
    await expect(vendor.getByRole('radio', { name: 'None of these, a new customer' })).toBeChecked();

    await pickSlot(vendor, 16);
    await vendor.getByRole('button', { name: 'Book appointment' }).click();
    await expect(vendor.getByText('Appointment booked for Nikos Walk-in.')).toBeVisible();

    await vendor.goto('/appointments?tab=with-me&view=list');
    await expect(vendor.getByRole('listitem').filter({ hasText: 'Nikos Walk-in' }).first()).toBeVisible();

    // Their name finds them among the vendor's own customers.
    await vendor.goto('/vendor/appointments/create');
    await vendor.getByLabel('Name', { exact: true }).fill('nikos');
    await vendor.getByRole('button', { name: 'Find customer' }).click();
    await expect(vendor.getByRole('radio', { name: /Nikos Walk-in/ })).toBeVisible();
});

test('the phone alone cannot book without finding the customer first', async ({ vendor }) => {
    await vendor.goto('/vendor/appointments/create');
    await vendor.getByLabel('Phone', { exact: true }).fill('6922222222');
    await pickSlot(vendor, 17);

    await expect(vendor.getByRole('button', { name: 'Book appointment' })).toBeDisabled();
});
