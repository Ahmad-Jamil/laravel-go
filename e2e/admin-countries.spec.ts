import { expect, test } from './fixtures';

test('supporting a country keeps the admin on the countries page with the search kept', async ({ admin: page }) => {
    await page.goto('/admin/countries');

    await page.getByLabel('Search countries to support').fill('Turkey');
    await page.getByRole('button', { name: 'Search' }).nth(1).click();
    await expect(page).toHaveURL(/\/admin\/countries\?available_search=Turkey$/);

    const row = page.getByRole('row', { name: /Turkey/ });
    await row.getByLabel('Support').check();
    await row.getByLabel('Reason').fill('Vendors in Turkey asked for the service.');
    await row.getByRole('button', { name: 'Save' }).click();

    await expect(page.getByText('Country saved.')).toBeVisible();
    await expect(page).toHaveURL(/\/admin\/countries\?available_search=Turkey$/);
    await expect(page.getByRole('heading', { name: 'Countries', level: 1 })).toBeVisible();
    await expect(page.getByLabel('Search countries to support')).toHaveValue('Turkey');
});
