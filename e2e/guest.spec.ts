import { expect, test } from './fixtures';
import { vendorPage } from './helpers';

test('a guest finds a vendor from the home page and reads its public page', async ({ page }) => {
    await page.goto('/');
    await expect(page.getByRole('link', { name: 'Create account' }).first()).toBeVisible();
    await expect(page.getByRole('link', { name: 'Log in' }).first()).toBeVisible();

    await vendorPage(page);

    await expect(page.getByText('Boiler repair')).toBeVisible();
    await expect(page.getByRole('link', { name: 'bookings@athens-plumbing.example.test' })).toHaveCount(0);
    await expect(page.getByText('to see the contact details.')).toBeVisible();
});

test('searching by name and category narrows the results', async ({ page }) => {
    await page.goto('/vendors');

    await page.getByLabel('Name').fill('Athens');
    await page.getByRole('button', { name: 'Search' }).click();
    await expect(page).toHaveURL(/q=Athens/);
    await expect(page.getByRole('link', { name: /Athens Plumbing Co/ }).first()).toBeVisible();

    await page.getByLabel('Name').fill('No such vendor');
    await page.getByRole('button', { name: 'Search' }).click();
    await expect(page).toHaveURL(/q=No\+such\+vendor|q=No%20such%20vendor/);
    await expect(page.getByRole('link', { name: /Athens Plumbing Co/ })).toHaveCount(0);
});

test('a guest is asked to log in before booking', async ({ page }) => {
    await vendorPage(page);

    const booking = page.locator('section').filter({ hasText: 'Book an appointment' });
    await expect(booking.getByRole('link', { name: 'Log in' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Book appointment' })).toHaveCount(0);
});

test('protected pages send a guest to log in', async ({ page }) => {
    for (const path of ['/profile', '/vendor', '/appointments', '/vendor/availability']) {
        await page.goto(path);
        await expect(page).toHaveURL(/\/login/);
    }
});

test('the legal pages open from the footer', async ({ page }) => {
    await page.goto('/');

    await page.getByRole('contentinfo').getByRole('link', { name: 'Terms of Service' }).click();
    await expect(page).toHaveURL(/\/terms$/);

    await page.getByRole('contentinfo').getByRole('link', { name: 'Privacy Policy' }).click();
    await expect(page).toHaveURL(/\/privacy$/);
});

test('an unknown page shows the error page', async ({ page }) => {
    const response = await page.goto('/no-such-page');

    expect(response?.status()).toBe(404);
});

test('a guest narrows the search to vendors with a free time this week', async ({ page }) => {
    await page.goto('/vendors');
    await page.getByLabel('Availability').selectOption('week');
    await page.getByRole('button', { name: 'Search' }).click();
    await expect(page).toHaveURL(/available=week/);

    // The seeded vendor is open all day, every day.
    await expect(page.getByRole('link', { name: /Athens Plumbing Co/ }).first()).toBeVisible();

    await page.getByLabel('Rating').selectOption('4');
    await page.getByRole('button', { name: 'Search' }).click();
    await expect(page).toHaveURL(/min_rating=4/);
});
