import { expect, test } from './fixtures';

test('a vendor opens a customer, reads the history and keeps a private note the customer never sees', async ({
    customer,
    vendor,
}) => {
    await vendor.goto('/vendor/customers');
    await vendor.getByLabel('Search by name').fill('Carla');
    await vendor.getByRole('button', { name: 'Search' }).click();
    await vendor.getByRole('link', { name: /Customer Carla/ }).click();

    await expect(vendor.getByRole('heading', { name: /Customer Carla/, level: 1 })).toBeVisible();

    await vendor.getByLabel('Your private note').fill('Prefers mornings');
    await vendor.getByRole('button', { name: 'Save note' }).click();
    await expect(vendor.getByText('Note saved.')).toBeVisible();
    await expect(vendor.getByLabel('Your private note')).toHaveValue('Prefers mornings');

    await customer.goto('/appointments');
    await expect(customer.getByText('Prefers mornings')).toHaveCount(0);
});
