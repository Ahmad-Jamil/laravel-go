import { test as setup } from '@playwright/test';

import { logIn, users } from './helpers';

// Each seeded user logs in once. The login route is throttled, and the specs would otherwise hit the limit.
for (const [role, email] of Object.entries(users)) {
    setup(`log in as the ${role}`, async ({ page }) => {
        await logIn(page, email);
        await page.context().storageState({ path: `e2e/.auth/${role}.json` });
    });
}
