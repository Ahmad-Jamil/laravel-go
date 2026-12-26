import { expect, test } from './fixtures';
import { logIn, logOut, password, users } from './helpers';

test('a new user registers and must verify the email before anything else', async ({ page }) => {
    await page.goto('/register');

    await page.getByLabel('Full name').fill('New Nikos');
    await page.getByLabel('Email address').fill(`nikos-${Date.now()}@example.test`);
    await page.getByLabel('Country').selectOption({ label: 'Greece (GR)' });
    await page.getByLabel('Password', { exact: true }).fill(password);
    await page.getByLabel('Confirm password').fill(password);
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
    await page.getByLabel('Country').selectOption({ label: 'Greece (GR)' });
    await page.getByLabel('Password', { exact: true }).fill('short');
    await page.getByLabel('Confirm password').fill('short');
    await page.getByRole('button', { name: 'Create account' }).click();

    await expect(page.getByRole('alert').first()).toBeVisible();
    await expect(page).toHaveURL(/\/register/);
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

    await page.getByLabel('Full name').fill('Customer Carla Jr');
    await page.getByRole('button', { name: /^Save/ }).first().click();
    await expect(page.getByLabel('Full name')).toHaveValue('Customer Carla Jr');

    await page.getByLabel('Full name').fill('Customer Carla');
    await page.getByRole('button', { name: /^Save/ }).first().click();
});

test('the Arabic interface is right to left', async ({ arabic: page }) => {
    await page.goto('/');

    await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
    await expect(page.locator('html')).toHaveAttribute('lang', 'ar');
});
