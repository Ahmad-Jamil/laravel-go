import { test as base } from '@playwright/test';
import type { Page } from '@playwright/test';

type Roles = { customer: Page; vendor: Page; arabic: Page; admin: Page };

/** Pages that are already signed in, each in its own browser context, so one test can act as several users. */
export const test = base.extend<Roles>({
    customer: async ({ browser, baseURL }, use) => use(await signedIn(browser, baseURL, 'customer')),
    vendor: async ({ browser, baseURL }, use) => use(await signedIn(browser, baseURL, 'vendor')),
    arabic: async ({ browser, baseURL }, use) => use(await signedIn(browser, baseURL, 'arabic')),
    admin: async ({ browser, baseURL }, use) => use(await signedIn(browser, baseURL, 'admin')),
});

export { expect } from '@playwright/test';

async function signedIn(browser: import('@playwright/test').Browser, baseURL: string | undefined, role: string) {
    const context = await browser.newContext({ baseURL, storageState: `e2e/.auth/${role}.json` });

    return context.newPage();
}
