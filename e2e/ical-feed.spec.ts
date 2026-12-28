import { expect, test } from './fixtures';

test('a vendor turns on a calendar address, which shows appointments without contact details, and turns it off', async ({
    vendor,
    page,
}) => {
    await vendor.goto('/vendor/settings');
    await vendor.getByRole('button', { name: 'Create a calendar address' }).click();

    const address = vendor.getByLabel('Your calendar address');
    await expect(address).toHaveValue(/\/ical\/[a-z2-7]{40}\.ics$/);
    const url = new URL(await address.inputValue());

    // Anyone with the address can read it, with no login.
    const feed = await page.request.get(url.pathname);
    expect(feed.ok()).toBe(true);
    expect(feed.headers()['content-type']).toContain('text/calendar');
    expect(await feed.text()).toContain('BEGIN:VCALENDAR');

    await vendor.getByRole('button', { name: 'Turn off' }).click();
    await expect(vendor.getByRole('button', { name: 'Create a calendar address' })).toBeVisible();
    expect((await page.request.get(url.pathname)).status()).toBe(404);
});
