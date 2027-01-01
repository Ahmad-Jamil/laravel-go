import { expect, test } from './fixtures';
import { chooseCountry, logIn, logOut, password, users } from './helpers';

test('a new user registers and must verify the email before anything else', async ({ page }) => {
    await page.goto('/register');

    await page.getByLabel('Full name').fill('New Nikos');
    await page.getByLabel('Email address').fill(`nikos-${Date.now()}@example.test`);
    await chooseCountry(page, 'Cyprus (CY)');
    await page.getByLabel('Password', { exact: true }).fill(password);
    await page.getByLabel('Confirm password').fill(password);
    await page.getByRole('checkbox', { name: /Terms of Service/ }).check();
    await page.getByRole('button', { name: 'Create account' }).click();

    await expect(page).toHaveURL(/\/email\/verify/);
    await expect(page.getByRole('button', { name: 'Resend verification email' })).toBeVisible();

    await page.goto('/');
    await expect(page).toHaveURL(/\/email\/verify/);
    await page.goto('/profile');
    await expect(page).toHaveURL(/\/email\/verify/);
});

test('registration rejects a weak password', async ({ page }) => {
    await page.goto('/register');

    await page.getByLabel('Full name').fill('Weak Wendy');
    await page.getByLabel('Email address').fill(`wendy-${Date.now()}@example.test`);
    await chooseCountry(page, 'Cyprus (CY)');
    await page.getByLabel('Password', { exact: true }).fill('short');
    await page.getByLabel('Confirm password').fill('short');
    await page.getByRole('checkbox', { name: /Terms of Service/ }).check();
    await page.getByRole('button', { name: 'Create account' }).click();

    await expect(page.getByRole('alert').first()).toBeVisible();
    await expect(page).toHaveURL(/\/register/);
});

test('registration requires accepting the terms', async ({ page }) => {
    await page.goto('/register');

    const form = page.locator('form');
    await expect(form.getByRole('link', { name: 'Terms of Service' })).toHaveAttribute('href', '/terms');
    await expect(form.getByRole('link', { name: 'Privacy Policy' })).toHaveAttribute('href', '/privacy');
    await expect(page.getByRole('checkbox', { name: /Terms of Service/ })).toHaveAttribute('required', '');
});

test('a verified user logs in, sees the account menu and logs out', async ({ page }) => {
    await logIn(page, users.customer);

    await expect(page).toHaveURL(/\/$/);
    await expect(page.getByRole('heading', { name: 'What do you need today?' })).toBeVisible();

    await logOut(page);
});

test('a wrong password is refused', async ({ page }) => {
    await page.goto('/login');
    await page.getByLabel('Email address').fill(users.customer);
    await page.getByLabel('Password').fill('not-the-password');
    await page.getByRole('button', { name: 'Log in' }).click();

    await expect(page).toHaveURL(/\/login/);
    await expect(page.getByRole('alert').first()).toBeVisible();
});

test('the profile page saves a changed name', async ({ customer: page }) => {
    await page.goto('/profile');

    // The seeded customer lives in Greece, which is not a supported country but stays in their list.
    await page.getByRole('tab', { name: 'Contact' }).click();
    await chooseCountry(page, 'Greece (GR)');
    await page.getByRole('tab', { name: 'Personal information' }).click();

    const save = async (name: string) => {
        await page.getByLabel('Full name').fill(name);
        await Promise.all([
            page.waitForResponse((r) => r.request().method() === 'POST' && new URL(r.url()).pathname === '/profile'),
            page.getByRole('button', { name: 'Save profile' }).click(),
        ]);
        await expect(page.getByLabel('Full name')).toHaveValue(name);
        await expect(page.getByText('Profile updated.')).toBeVisible();
    };

    await save('Customer Carla Jr');
    await save('Customer Carla');
});

test('the Arabic interface is right to left', async ({ arabic: page }) => {
    await page.goto('/');

    await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
    await expect(page.locator('html')).toHaveAttribute('lang', 'ar');
});

test('a customer asks for a copy of their data and downloads it', async ({ customer }) => {
    await customer.goto('/profile');
    await customer.getByRole('tab', { name: 'My data' }).click();
    await customer.getByRole('button', { name: 'Request a copy of my data' }).click();
    await expect(customer.getByText('We are collecting your data. We will email you when it is ready.')).toBeVisible();

    // The queue worker builds the file within moments.
    await customer.getByRole('tab', { name: 'My data' }).click();
    const link = customer.getByRole('link', { name: 'Download my data' });
    await expect(async () => {
        await customer.reload();
        await customer.getByRole('tab', { name: 'My data' }).click();
        await expect(link).toBeVisible({ timeout: 1000 });
    }).toPass({ timeout: 20000 });

    const response = await customer.request.get((await link.getAttribute('href')) ?? '');
    expect(response.ok()).toBe(true);
    expect(await response.text()).toContain('customer@example.test');
});
