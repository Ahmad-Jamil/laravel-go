import AxeBuilder from '@axe-core/playwright';
import type { Locator, Page } from '@playwright/test';

import { expect, test } from './fixtures';
import { athensDate, chooseService, vendorPage } from './helpers';

async function book(page: Page, daysAhead: number, note: string, reminder?: string) {
    await vendorPage(page);

    await chooseService(page);
    await page.getByLabel('Day').fill(athensDate(daysAhead));
    const slots = page.getByRole('list', { name: 'Free times' }).getByRole('button');
    await expect(slots.first()).toBeVisible();

    await slots.first().click();
    await page.getByLabel('Note (optional)').fill(note);
    if (reminder) await page.getByLabel('Email reminder (optional)').selectOption({ label: reminder });
    await page.getByRole('button', { name: 'Book appointment' }).click();

    await expect(page).toHaveURL(/\/appointments\?tab=by-me$/);
    await expect(page.getByText('Appointment booked.')).toBeVisible();
    await expect(page.getByText(note)).toBeVisible();
}

test('a customer books, changes the time and cancels an appointment', async ({ customer }) => {
    await book(customer, 2, 'Leaking kitchen tap');

    const row = customer.getByRole('listitem').filter({ hasText: 'Leaking kitchen tap' });
    await expect(row.getByText('Athens Plumbing Co')).toBeVisible();

    await row.getByRole('button', { name: 'Change time' }).click();
    await customer.getByLabel('Day').fill(athensDate(3));
    await row.getByRole('list', { name: 'Free times' }).getByRole('button').nth(2).click();
    await row.getByRole('button', { name: 'Move appointment' }).click();
    await expect(customer.getByText('Appointment rescheduled.')).toBeVisible();

    await row.getByRole('button', { name: 'Cancel appointment' }).click();
    await customer.getByRole('dialog').getByRole('button', { name: 'Cancel appointment' }).click();

    await expect(customer.getByText('Appointment cancelled.')).toBeVisible();
    await expect(customer.getByText('Past and cancelled')).toBeVisible();
});

test('a customer may ask for an email reminder when booking, and may leave it out', async ({ customer }) => {
    await vendorPage(customer);
    await expect(customer.getByLabel('Email reminder (optional)')).toHaveValue('');
    await expect(customer.getByRole('option', { name: 'No reminder' })).toBeAttached();

    await book(customer, 5, 'Reminder please', '30 minutes before');
    const asked = customer.getByRole('listitem').filter({ hasText: 'Reminder please' });
    await expect(asked.getByText('Reminder: 30 minutes before')).toBeVisible();

    await book(customer, 6, 'No reminder wanted');
    const none = customer.getByRole('listitem').filter({ hasText: 'No reminder wanted' });
    await expect(none.getByText(/Reminder:/)).toHaveCount(0);
});

test('a booked slot is taken, and the vendor sees and cancels the appointment', async ({ customer, vendor }) => {
    await book(customer, 4, 'Boiler service');

    await vendor.goto('/appointments?tab=with-me&view=list');
    const withMe = vendor.getByRole('region', { name: 'Appointments booked with me' });
    const row = withMe.getByRole('listitem').filter({ hasText: 'Boiler service' });
    await expect(row.getByText('Customer Carla')).toBeVisible();

    await row.getByRole('button', { name: 'Cancel appointment' }).click();
    await vendor.getByRole('dialog').getByRole('button', { name: 'Cancel appointment' }).click();
    await expect(vendor.getByText('Appointment cancelled.')).toBeVisible();

    await customer.goto('/appointments');
    await expect(customer.getByText('Cancelled by the vendor')).toBeVisible();
});

test('a slot that was booked is no longer offered to anyone', async ({ customer, vendor }) => {
    const slotsUrl = `/vendors/1/slots?date=${athensDate(5)}&service_id=1`;
    const offered: { slots: string[] } = await customer.request.get(slotsUrl).then((r) => r.json());

    await vendorPage(customer);
    await chooseService(customer);
    await customer.getByLabel('Day').fill(athensDate(5));
    await customer.getByRole('list', { name: 'Free times' }).getByRole('button').first().click();
    await customer.getByRole('button', { name: 'Book appointment' }).click();
    await expect(customer.getByText('Appointment booked.')).toBeVisible();

    const remaining: { slots: string[] } = await vendor.request.get(slotsUrl).then((r) => r.json());
    expect(remaining.slots).toHaveLength(offered.slots.length - 1);
    expect(remaining.slots).not.toContain(offered.slots[0]);
});

test('a vendor cannot book its own page', async ({ vendor }) => {
    await vendorPage(vendor);

    await expect(vendor.getByText('You cannot book your own vendor.')).toBeVisible();
    await expect(vendor.getByRole('button', { name: 'Book appointment' })).toHaveCount(0);
});

test('a vendor has two tabs: appointments booked with me, and appointments I booked', async ({ customer, vendor }) => {
    await book(customer, 10, 'Water heater');

    await vendor.goto('/appointments?tab=with-me&view=list');
    await vendor.waitForLoadState('networkidle');

    const withMeTab = vendor.getByRole('tab', { name: /^Booked with me \(\d+\)/ });
    const byMeTab = vendor.getByRole('tab', { name: /^I booked \(\d+\)$/ });
    await expect(withMeTab).toHaveAttribute('aria-selected', 'true');

    const withMe = vendor.getByRole('region', { name: 'Appointments booked with me' });
    await expect(withMe.getByText('Water heater')).toBeVisible();
    await expect(
        withMe.getByRole('listitem').filter({ hasText: 'Water heater' }).getByRole('button', { name: 'Change time' }),
    ).toBeVisible();
    await expect(vendor.getByRole('region', { name: 'Appointments I booked' })).toHaveCount(0);

    await byMeTab.click();
    await expect(vendor).toHaveURL(/\/appointments\?tab=by-me$/);
    const mine = vendor.getByRole('region', { name: 'Appointments I booked' });
    await expect(mine).toBeVisible();
    await expect(mine.getByText('Water heater')).toHaveCount(0);
    await expect(withMe).toHaveCount(0);

    // The tab is in the address, so a reload keeps it.
    await vendor.reload();
    await expect(byMeTab).toHaveAttribute('aria-selected', 'true');

    // A customer without a vendor has no tabs, only their own list.
    await customer.goto('/appointments');
    await expect(customer.getByRole('tab')).toHaveCount(0);
    await expect(customer.getByRole('region', { name: 'Appointments booked with me' })).toHaveCount(0);
    await expect(customer.getByText('Water heater')).toBeVisible();
});

test('the appointment tabs work with the arrow keys', async ({ vendor }) => {
    await vendor.goto('/appointments?tab=with-me&view=list');
    await vendor.waitForLoadState('networkidle');

    await vendor.getByRole('tab', { name: /^Booked with me/ }).focus();
    await vendor.keyboard.press('ArrowRight');

    await expect(vendor.getByRole('tab', { name: /^I booked/ })).toBeFocused();
    await expect(vendor.getByRole('tab', { name: /^I booked/ })).toHaveAttribute('aria-selected', 'true');
    await expect(vendor.getByRole('region', { name: 'Appointments I booked' })).toBeVisible();
});

test('a vendor can see appointments as a calendar by day, week and month, and act on them', async ({
    customer,
    vendor,
}) => {
    await book(customer, 3, 'Calendar boiler check');

    await vendor.goto('/appointments');
    await vendor.waitForLoadState('networkidle');
    await vendor.evaluate(() => localStorage.removeItem('appointments-view'));

    // The calendar is the default, and it comes first in the switch.
    await expect(vendor.getByRole('button', { name: 'Calendar', exact: true })).toHaveAttribute('aria-pressed', 'true');

    // Day view starts on today, in the vendor's timezone.
    const today = vendor.getByRole('heading', { level: 3 }).first();
    await expect(today).toContainText(String(new Date().getFullYear()));
    await expect(vendor.getByRole('table', { name: 'Appointments by time' })).toBeVisible();

    await vendor.getByLabel('Go to date').fill(athensDate(3));
    const booking = vendor.getByRole('button', { name: /Customer Carla$/ });
    await expect(booking.first()).toBeVisible();

    // Opening a booking shows a popup with the same actions as the list.
    const selected = vendor.getByRole('dialog', { name: 'Appointment' });
    let opened: Locator | null = null;
    for (const candidate of await booking.all()) {
        await candidate.click();
        if (await selected.getByText('Calendar boiler check').isVisible()) {
            opened = candidate;
            break;
        }
        await vendor.keyboard.press('Escape');
    }
    expect(opened).not.toBeNull();
    await expect(selected.getByText('Calendar boiler check')).toBeVisible();
    await expect(selected.getByRole('button', { name: 'Change time' })).toBeVisible();

    // The history of the booking is loaded when asked for.
    await selected.getByRole('button', { name: 'Show history' }).click();
    await expect(selected.getByRole('heading', { name: 'History' })).toBeVisible();

    // Escape closes it and puts focus back on the booking.
    await vendor.keyboard.press('Escape');
    await expect(selected).toHaveCount(0);
    await expect(opened as Locator).toBeFocused();
    await (opened as Locator).click();
    await expect(selected).toBeVisible();

    // The open popup has no accessibility violations.
    const { violations } = await new AxeBuilder({ page: vendor })
        .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'])
        .analyze();
    expect(violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);

    await selected.getByRole('button', { name: 'Close' }).click();
    await expect(selected).toHaveCount(0);

    // The week and month views show the same booking, and a month day opens its day.
    await vendor.getByRole('button', { name: 'Week', exact: true }).click();
    await expect(vendor.getByRole('table', { name: 'Appointments by time' })).toBeVisible();
    await expect(vendor.getByRole('button', { name: /Customer Carla$/ }).first()).toBeVisible();

    // A month day opens its day.
    await vendor.getByRole('button', { name: 'Month', exact: true }).click();
    const month = vendor.getByRole('table', { name: 'Appointments by day' });
    await expect(month).toBeVisible();
    const dayName = new Intl.DateTimeFormat('en', {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        timeZone: 'UTC',
    }).format(new Date(`${athensDate(3)}T00:00:00Z`));
    await month.getByRole('button', { name: new RegExp(`^${dayName}, \\d+ booked$`) }).click();
    await expect(vendor.getByRole('table', { name: 'Appointments by time' })).toBeVisible();

    // Cancelling asks in the same popup, and the booking then leaves the calendar.
    await vendor
        .getByRole('button', { name: /Customer Carla$/ })
        .first()
        .click();
    await expect(selected.getByText('Calendar boiler check')).toBeVisible();
    await selected.getByRole('button', { name: 'Cancel appointment' }).click();
    await expect(vendor.getByRole('dialog')).toHaveCount(1);
    await vendor.getByRole('dialog').getByRole('button', { name: 'Keep it' }).click();
    await expect(selected.getByText('Calendar boiler check')).toBeVisible();
    await selected.getByRole('button', { name: 'Cancel appointment' }).click();
    await vendor.getByRole('dialog').getByRole('button', { name: 'Cancel appointment' }).click();
    await expect(vendor.getByText('Appointment cancelled.')).toBeVisible();
    await expect(vendor.getByRole('dialog')).toHaveCount(0);
    await expect(vendor.getByRole('button', { name: 'Calendar', exact: true })).toHaveAttribute('aria-pressed', 'true');

    // A vendor who picks the list gets the list on the next visit.
    await vendor.getByRole('button', { name: 'List', exact: true }).click();
    await expect(vendor).toHaveURL(/tab=with-me&view=list$/);
    await vendor.goto('/appointments');
    await expect(vendor.getByRole('button', { name: 'List', exact: true })).toHaveAttribute('aria-pressed', 'true');
    await vendor.getByRole('button', { name: 'Calendar', exact: true }).click();
    await vendor.goto('/appointments');
    await expect(vendor.getByRole('button', { name: 'Calendar', exact: true })).toHaveAttribute('aria-pressed', 'true');
});

test('the calendar moves between days, weeks and months', async ({ vendor }) => {
    await vendor.goto('/appointments?tab=with-me&view=calendar');
    await vendor.waitForLoadState('networkidle');

    const heading = vendor.getByRole('heading', { level: 3 }).first();
    const first = await heading.textContent();

    await vendor.getByRole('button', { name: 'Next day' }).click();
    await expect(heading).not.toHaveText(first ?? '');
    await vendor.getByRole('button', { name: 'Today' }).click();
    await expect(heading).toHaveText(first ?? '');

    await vendor.getByRole('button', { name: 'Month', exact: true }).click();
    const month = await heading.textContent();
    await vendor.getByRole('button', { name: 'Next month' }).click();
    await expect(heading).not.toHaveText(month ?? '');
    await vendor.getByRole('button', { name: 'Previous month' }).click();
    await expect(heading).toHaveText(month ?? '');
});

async function customerIn(
    browser: import('@playwright/test').Browser,
    baseURL: string | undefined,
    timezoneId: string,
) {
    const context = await browser.newContext({ baseURL, storageState: 'e2e/.auth/customer.json', timezoneId });

    return context.newPage();
}

test('a customer elsewhere sees the vendor’s zone and their own time beside it', async ({ browser, baseURL }) => {
    const page = await customerIn(browser, baseURL, 'Europe/London');
    await book(page, 12, 'Zone check from London');

    const row = page.getByRole('listitem').filter({ hasText: 'Zone check from London' });
    await expect(row.getByText(/(GMT\+2|EET)$/)).toBeVisible();
    await expect(row.getByText(/^Your time: .*(GMT(\+0)?|UTC)$/)).toBeVisible();
});

test('a customer in the vendor’s zone sees no second time', async ({ browser, baseURL }) => {
    const page = await customerIn(browser, baseURL, 'Europe/Athens');
    await book(page, 13, 'Zone check from Athens');

    const row = page.getByRole('listitem').filter({ hasText: 'Zone check from Athens' });
    await expect(row.getByText(/(GMT\+2|EET)$/)).toBeVisible();
    await expect(row.getByText(/Your time:/)).toHaveCount(0);
});

test('a vendor who approves bookings accepts a customer request', async ({ customer, vendor }) => {
    const approval = async (on: boolean) => {
        await vendor.goto('/vendor/settings');
        await vendor.getByLabel('Accept each booking myself').setChecked(on);
        await vendor.getByRole('button', { name: 'Save settings' }).click();
        await expect(vendor.getByText(/^Settings saved\./)).toBeVisible();
    };

    await approval(true);
    try {
        await vendorPage(customer);
        await chooseService(customer);
        await customer.getByLabel('Day').fill(athensDate(23));
        await customer.getByRole('list', { name: 'Free times' }).getByRole('button').first().click();
        await customer.getByLabel('Note (optional)').fill('Please accept my request');
        await customer.getByRole('button', { name: 'Book appointment' }).click();
        await expect(customer.getByText('Request sent. The vendor has 24 hours to accept it.')).toBeVisible();

        const mine = customer.getByRole('listitem').filter({ hasText: 'Please accept my request' });
        await expect(mine.getByText('Request', { exact: true })).toBeVisible();
        await expect(mine.getByRole('button', { name: 'Cancel request' })).toBeVisible();
        await expect(mine.getByRole('button', { name: 'Change time' })).toHaveCount(0);

        await vendor.goto('/appointments?tab=with-me&view=list');
        const request = vendor.getByRole('listitem').filter({ hasText: 'Please accept my request' });
        await request.getByRole('button', { name: 'Accept' }).click();
        await expect(vendor.getByText('Request accepted.')).toBeVisible();
        await expect(request.getByRole('button', { name: 'Accept' })).toHaveCount(0);

        await customer.reload();
        await expect(mine.getByText('Request', { exact: true })).toHaveCount(0);
        await expect(mine.getByRole('button', { name: 'Cancel appointment' })).toBeVisible();
    } finally {
        await approval(false);
    }
});
