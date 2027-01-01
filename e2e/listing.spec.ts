import { expect, test } from './fixtures';

test('a vendor hides itself from the search and shows again', async ({ customer, vendor }) => {
    const search = async () => {
        await customer.goto('/vendors?q=Athens');
        return customer.getByRole('link', { name: /Athens Plumbing Co/ });
    };

    await vendor.goto('/vendor/settings');
    await vendor.getByLabel('Show my business in search').uncheck();
    await vendor.getByRole('button', { name: 'Save settings' }).click();
    await expect(vendor.getByText(/^Settings saved\./)).toBeVisible();

    try {
        await expect(await search()).toHaveCount(0);
    } finally {
        await vendor.goto('/vendor/settings');
        await vendor.getByLabel('Show my business in search').check();
        await vendor.getByRole('button', { name: 'Save settings' }).click();
        await expect(vendor.getByText(/^Settings saved\./)).toBeVisible();
    }

    await expect((await search()).first()).toBeVisible();
});
