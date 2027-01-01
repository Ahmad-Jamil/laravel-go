import { test as setup } from '@playwright/test';

import { adminLogIn, logIn, users } from './helpers';

// Each seeded user logs in once. The login route is throttled, and the specs would otherwise hit the limit.
for (const [role, email] of Object.entries(users)) {
    setup(`log in as the ${role}`, async ({ page }) => {
        await logIn(page, email);
        await page.context().storageState({ path: `e2e/.auth/${role}.json` });
    });
}

setup('log in as the admin', async ({ page }) => {
    await adminLogIn(page);
    await page.context().storageState({ path: 'e2e/.auth/admin.json' });
});
