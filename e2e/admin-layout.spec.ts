import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';

import { expect, test } from './fixtures';

const tags = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'];

async function expectNoViolations(page: Page) {
    const { violations } = await new AxeBuilder({ page }).withTags(tags).analyze();

    const summary = violations.map(
        (v) => `${v.id} (${v.impact}): ${v.help}\n${v.nodes.map((n) => `    ${n.target.join(' ')}`).join('\n')}`,
    );

    expect(summary, `accessibility violations on ${page.url()}`).toEqual([]);
}

test.describe('on a phone', () => {
    test.use({ viewport: { width: 375, height: 812 } });

    test('my account is reachable from the menu at 375px and nothing scrolls sideways', async ({ admin: page }) => {
        await page.goto('/admin/overview');

        const sideways = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
        expect(sideways).toBe(false);

        await page.getByRole('button', { name: 'Open menu' }).click();
        const drawer = page.getByRole('dialog', { name: 'Menu' });
        await expect(drawer).toBeVisible();

        await drawer.getByRole('link', { name: 'My account' }).click();
        await expect(page).toHaveURL(/\/admin\/account$/);
        await expect(page.getByRole('heading', { name: 'My account', level: 1 })).toBeVisible();
        await expect(page.getByRole('dialog')).toBeHidden();
    });

    test('the menu opens with the keyboard, keeps focus inside, and Escape returns focus to its button', async ({
        admin: page,
    }) => {
        await page.goto('/admin/overview');

        const button = page.getByRole('button', { name: 'Open menu' });
        await button.focus();
        await page.keyboard.press('Enter');

        const drawer = page.getByRole('dialog', { name: 'Menu' });
        await expect(drawer).toBeVisible();

        for (let i = 0; i < 25; i++) {
            await page.keyboard.press('Tab');
            const behind = await page.evaluate(
                () => document.activeElement?.closest('header, main, footer, #admin-main') !== null,
            );
            expect(behind, 'focus never reaches the page behind the open menu').toBe(false);
        }

        await page.keyboard.press('Escape');
        await expect(drawer).toBeHidden();
        await expect(button).toBeFocused();
    });

    test('the menu and the touch targets pass the accessibility rules', async ({ admin: page }) => {
        await page.goto('/admin/overview');
        await expectNoViolations(page);

        await page.getByRole('button', { name: 'Open menu' }).click();
        await expect(page.getByRole('dialog', { name: 'Menu' })).toBeVisible();
        await expectNoViolations(page);

        const small = await page
            .getByRole('dialog', { name: 'Menu' })
            .locator('a, button')
            .evaluateAll((items) =>
                items
                    .map((item) => item.getBoundingClientRect())
                    .filter((box) => box.height < 44 - 0.5)
                    .map((box) => Math.round(box.height)),
            );
        expect(small, 'menu controls shorter than 44px').toEqual([]);
    });
});

test('the account menu opens with Enter, marks the page, and Escape returns focus', async ({ admin: page }) => {
    await page.goto('/admin/countries');

    await expect(page.getByRole('link', { name: 'Countries' }).first()).toHaveAttribute('aria-current', 'page');

    const button = page.getByRole('button', { name: /^Account menu/ });
    await button.focus();
    await page.keyboard.press('Enter');
    await expect(page.getByRole('link', { name: 'My account' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Log out' })).toBeVisible();

    await page.keyboard.press('Escape');
    await expect(page.getByRole('link', { name: 'My account' })).toBeHidden();
    await expect(button).toBeFocused();
});

const pages = [
    ['overview, the layout', '/admin/overview'],
    ['admins list', '/admin/admins'],
    ['countries list', '/admin/countries'],
    ['my account', '/admin/account'],
] as const;

for (const [name, path] of pages) {
    test(`admin: ${name} has no accessibility violations`, async ({ admin: page }) => {
        await page.goto(path);
        await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
        await expectNoViolations(page);
    });
}
