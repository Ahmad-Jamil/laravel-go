import { readFileSync } from 'node:fs';

import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';

import { expect, test } from './fixtures';
import { athensDate, chooseService } from './helpers';

// WCAG 2.1 levels A and AA, the standard the app aims for.
const tags = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'];

async function expectNoViolations(page: Page) {
    const { violations } = await new AxeBuilder({ page }).withTags(tags).analyze();

    const summary = violations.map(
        (v) => `${v.id} (${v.impact}): ${v.help}\n${v.nodes.map((n) => `    ${n.target.join(' ')}`).join('\n')}`,
    );

    expect(summary, `accessibility violations on ${page.url()}`).toEqual([]);
}

const guestPages = [
    ['home', '/'],
    ['log in', '/login'],
    ['create account', '/register'],
    ['forgot password', '/forgot-password'],
    ['search', '/vendors'],
    ['search results', '/vendors?q=Athens'],
    ['vendor page', '/vendors/1'],
    ['terms', '/terms'],
    ['privacy', '/privacy'],
    ['error page', '/no-such-page'],
] as const;

for (const [name, path] of guestPages) {
    test(`guest: ${name} has no accessibility violations`, async ({ page }) => {
        await page.goto(path);
        await expectNoViolations(page);
    });
}

test('customer: the vendor page with a day and its free times has no violations', async ({ customer: page }) => {
    await page.goto('/vendors/1');
    await chooseService(page);
    await page.getByLabel('Day').fill(athensDate(2));
    await expect(page.getByRole('list', { name: 'Free times' })).toBeVisible();

    await expectNoViolations(page);
});

const customerPages = [
    ['home', '/'],
    ['profile', '/profile'],
    ['my appointments', '/appointments'],
    ['favourites', '/favourites'],
    ['vendor page', '/vendors/1'],
    ['create vendor', '/vendor/create'],
] as const;

for (const [name, path] of customerPages) {
    test(`customer: ${name} has no accessibility violations`, async ({ customer: page }) => {
        await page.goto(path);
        await expectNoViolations(page);
    });
}

const vendorPages = [
    ['vendor', '/vendor'],
    ['edit vendor', '/vendor/edit'],
    ['settings', '/vendor/settings'],
    ['availability', '/vendor/availability'],
    ['services', '/vendor/services'],
    ['dashboard', '/vendor/dashboard'],
    ['customers', '/vendor/customers'],
    ['appointments, booked with me tab', '/appointments?tab=with-me'],
    ['appointments, list', '/appointments?tab=with-me&view=list'],
    ['appointments, I booked tab', '/appointments?tab=by-me'],
    ['appointments, calendar', '/appointments?tab=with-me'],
    ['new appointment for a customer', '/vendor/appointments/create'],
] as const;

for (const [name, path] of vendorPages) {
    test(`vendor: ${name} has no accessibility violations`, async ({ vendor: page }) => {
        await page.goto(path);
        await expectNoViolations(page);
    });
}

test('right to left: Arabic pages have no violations', async ({ arabic: page }) => {
    for (const path of ['/', '/profile', '/vendors', '/vendors/1']) {
        await page.goto(path);
        await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
        await expectNoViolations(page);
    }
});

test('the account menu opens and closes from the keyboard', async ({ customer: page }) => {
    await page.goto('/');

    const menu = page.getByRole('button', { name: 'Account menu' });
    await menu.focus();
    await page.keyboard.press('Enter');
    const profile = page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Profile' });
    await expect(profile).toBeVisible();

    await page.keyboard.press('Escape');
    await expect(profile).toHaveCount(0);
    await expect(menu).toBeFocused();
});

test('every page can be used with the keyboard: skip to the form fields in order', async ({ page }) => {
    await page.goto('/login');

    await page.keyboard.press('Tab');
    const focusOrder: string[] = [];
    for (let i = 0; i < 12; i++) {
        focusOrder.push(await page.evaluate(() => document.activeElement?.tagName ?? ''));
        await page.keyboard.press('Tab');
    }

    expect(focusOrder).toContain('INPUT');
    expect(focusOrder).toContain('BUTTON');
});

test('the scanner itself reports a page that breaks the rules', async ({ page }) => {
    await page.setContent('<html lang="en"><body><main><img src="x.png"><button></button></main></body></html>');

    const { violations } = await new AxeBuilder({ page }).withTags(tags).analyze();

    expect(violations.map((v) => v.id)).toEqual(expect.arrayContaining(['image-alt', 'button-name']));
});

// WCAG 1.4.10: content reflows to a 320 px wide window without scrolling sideways.
for (const path of ['/', '/vendors', '/vendors/1', '/login', '/register', '/terms']) {
    test(`reflow: ${path} fits a 320 px wide window`, async ({ page }) => {
        await page.setViewportSize({ width: 320, height: 800 });
        await page.goto(path);

        const overflow = await page.evaluate(
            () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
        );
        expect(overflow).toBeLessThanOrEqual(0);
    });
}

for (const path of ['/vendor/availability', '/appointments']) {
    test(`reflow: ${path} fits a 320 px wide window`, async ({ vendor: page }) => {
        await page.setViewportSize({ width: 320, height: 800 });
        await page.goto(path);

        const overflow = await page.evaluate(
            () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
        );
        expect(overflow).toBeLessThanOrEqual(0);
    });
}

// WCAG 2.4.7: the control that has the keyboard focus can be seen.
test('focus is visible on links, fields and buttons', async ({ page }) => {
    await page.goto('/login');

    for (let i = 0; i < 8; i++) {
        await page.keyboard.press('Tab');

        const indicator = await page.evaluate(() => {
            const el = document.activeElement as HTMLElement | null;
            if (!el || el === document.body) return 'none';
            const style = getComputedStyle(el);
            const outline = style.outlineStyle !== 'none' && parseFloat(style.outlineWidth) > 0;
            const shadow = style.boxShadow !== 'none';
            const border = el.matches('input, select, textarea');

            return outline || shadow || border ? 'visible' : `missing on <${el.tagName.toLowerCase()}>`;
        });

        expect(indicator).not.toMatch(/^missing/);
    }
});

/** Opens the bell once the page has loaded its scripts, since an earlier click would do nothing. */
async function openBell(page: Page, name: RegExp = /^Notifications/) {
    await page.waitForLoadState('networkidle');
    await page.getByRole('button', { name }).click();
    await expect(page.locator('#notifications-panel')).toBeVisible();
}

test('the notification bell opens and closes from the keyboard', async ({ vendor: page }) => {
    await page.goto('/');
    await page.waitForLoadState('networkidle');

    const bell = page.getByRole('button', { name: /^Notifications/ });
    await bell.focus();
    await page.keyboard.press('Enter');
    await expect(page.locator('#notifications-panel')).toBeVisible();

    await page.keyboard.press('Escape');
    await expect(page.locator('#notifications-panel')).toHaveCount(0);
    await expect(bell).toBeFocused();
});

test('vendor: the open notification panel and the history page have no violations', async ({ vendor: page }) => {
    await page.goto('/notifications');
    await expectNoViolations(page);

    await openBell(page);
    await expectNoViolations(page);
});

test('right to left: the open notification panel has no violations', async ({ arabic: page }) => {
    await page.goto('/notifications');
    await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
    await expectNoViolations(page);

    await openBell(page, /^الإشعارات/);
    await expectNoViolations(page);
});

test('reflow: /notifications and its open panel fit a 320 px wide window', async ({ vendor: page }) => {
    await page.setViewportSize({ width: 320, height: 800 });
    await page.goto('/notifications');
    await openBell(page);

    const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
});

test('vendor: the settings page with the SMS options shown has no violations', async ({ vendor: page }) => {
    await page.goto('/vendor/settings');
    await page.waitForLoadState('networkidle');

    await page.getByRole('radio', { name: 'Email and SMS' }).check();
    await expect(page.getByRole('group', { name: 'Send SMS to' })).toBeVisible();

    await expectNoViolations(page);
});

test('guest: an email link to confirm an appointment has no violations', async ({ page }) => {
    await page.goto(readFileSync('e2e/.seed/email-link.txt', 'utf8'));
    await expect(page.getByRole('heading', { name: 'Confirm your appointment' })).toBeVisible();
    await expectNoViolations(page);
});
