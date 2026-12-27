import { expect, test } from './fixtures';

// e2e:seed books the customer with the vendor 2, 3 and 4 hours ago, so their time has come.

test('a vendor closes started appointments from the list, and the customer is told', async ({ customer, vendor }) => {
    await vendor.goto('/appointments?tab=with-me&view=list');
    await vendor.waitForLoadState('networkidle');

    await expect(vendor.getByRole('tab', { name: /^Booked with me \(\d+\) · 3 to close$/ })).toBeVisible();

    const needs = vendor.getByRole('region', { name: 'Appointments booked with me' });
    await expect(needs.getByRole('heading', { name: 'Needs an outcome' })).toBeVisible();
    const rows = needs.getByRole('listitem').filter({ hasText: 'Customer Carla' });

    // Done closes it at once.
    await rows.first().getByRole('button', { name: 'Done' }).click();
    await expect(vendor.getByText('Appointment closed as done.')).toBeVisible();
    await expect(vendor.getByRole('tab', { name: /· 2 to close$/ })).toBeVisible();

    // Not shown up asks first, because the customer is told and it counts against them.
    await rows.first().getByRole('button', { name: 'Not shown up' }).click();
    const dialog = vendor.getByRole('dialog');
    await expect(dialog.getByText(/their account is blocked/)).toBeVisible();
    await dialog
        .getByRole('button', { name: 'Go back' })
        .or(dialog.getByRole('button', { name: 'Cancel' }))
        .click();
    await expect(dialog).toHaveCount(0);

    await rows.first().getByRole('button', { name: 'Not shown up' }).click();
    await dialog.getByRole('button', { name: 'Not shown up' }).click();
    await expect(vendor.getByText('Appointment closed as not shown up.')).toBeVisible();
    await expect(vendor.getByRole('tab', { name: /· 1 to close$/ })).toBeVisible();

    // Both now read as closed, in the past list.
    const closed = needs.getByRole('listitem');
    await expect(closed.locator('p').getByText('Done', { exact: true })).toHaveCount(1);
    await expect(closed.locator('p').getByText('Not shown up', { exact: true })).toHaveCount(1);

    // The customer has a notice for each, and the done one leads to the review form.
    await customer.goto('/notifications');
    await expect(customer.getByText(/did not show up. That is 1 of 3/)).toBeVisible();
    await customer
        .getByRole('button', { name: /is done. Please submit a review/ })
        .first()
        .click();
    await expect(customer).toHaveURL(/\/appointments\/\d+\/review$/);
});

test('a vendor closes a started appointment from the calendar popup', async ({ vendor }) => {
    await vendor.goto('/appointments?tab=with-me');
    await vendor.waitForLoadState('networkidle');

    const hoursAgo = new Date(Date.now() - 3 * 3_600_000);
    await vendor
        .getByLabel('Go to date')
        .fill(new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Athens' }).format(hoursAgo));

    await vendor
        .getByRole('button', { name: /Customer Carla · Needs an outcome$/ })
        .first()
        .click();
    const popup = vendor.getByRole('dialog', { name: 'Appointment' });
    await expect(popup.getByRole('button', { name: 'Change time' })).toHaveCount(0);

    await popup.getByRole('button', { name: 'Done' }).click();
    await expect(vendor.getByText('Appointment closed as done.')).toBeVisible();
    await expect(popup).toHaveCount(0);
    await expect(vendor.getByRole('button', { name: /Customer Carla · Done$/ }).first()).toBeVisible();
});
