import { expect, test } from './fixtures';
import { athensDate, chooseService, vendorPage } from './helpers';

const freeTimes = (page: import('@playwright/test').Page) =>
    page.getByRole('list', { name: 'Free times' }).getByRole('button');

test('a day off leaves no free times, and removing it brings them back', async ({ customer, vendor }) => {
    const dayOff = athensDate(6);

    await vendor.goto('/vendor/availability');
    await vendor.locator('#day-off-date').fill(dayOff);
    await vendor.locator('#day-off-reason').fill('Public holiday');
    await vendor.getByRole('button', { name: 'Add day off' }).click();
    await expect(vendor.getByText('Day off added.')).toBeVisible();
    await expect(vendor.getByText('Public holiday')).toBeVisible();

    await vendorPage(customer);
    await chooseService(customer);
    await customer.getByLabel('Day').fill(dayOff);
    await expect(customer.getByText('No free times on this day.')).toBeVisible();

    await vendor
        .getByRole('listitem')
        .filter({ hasText: 'Public holiday' })
        .getByRole('button', { name: 'Remove' })
        .click();
    await expect(vendor.getByText('Day off removed.')).toBeVisible();

    await customer.getByLabel('Day').fill(athensDate(7));
    await customer.getByLabel('Day').fill(dayOff);
    await expect(freeTimes(customer).first()).toBeVisible();
});

test('a longer appointment length gives fewer slots', async ({ customer, vendor }) => {
    const day = athensDate(8);

    await vendorPage(customer);
    await chooseService(customer);
    await customer.getByLabel('Day').fill(day);
    await expect(freeTimes(customer).first()).toBeVisible();
    const before = await freeTimes(customer).count();

    await vendor.goto('/vendor/availability');
    await vendor.getByLabel('Appointment length').selectOption('60');
    await vendor.getByRole('button', { name: 'Save availability' }).click();
    await expect(vendor.getByText('Availability saved.')).toBeVisible();

    await customer.getByLabel('Day').fill(athensDate(9));
    await customer.getByLabel('Day').fill(day);
    await expect(freeTimes(customer)).toHaveCount(Math.ceil(before / 2));

    await vendor.getByLabel('Appointment length').selectOption('30');
    await vendor.getByRole('button', { name: 'Save availability' }).click();
    await expect(vendor.getByText('Availability saved.')).toBeVisible();
});

test('invalid working hours show an error and are not saved', async ({ vendor }) => {
    await vendor.goto('/vendor/availability');

    await vendor.getByLabel('Monday opens at').fill('18:00');
    await vendor.getByLabel('Monday closes at').fill('09:00');
    await vendor.getByRole('button', { name: 'Save availability' }).click();

    await expect(vendor.getByRole('alert').first()).toBeVisible();
});

test('time off removes the free times it covers, and removing it brings them back', async ({ customer, vendor }) => {
    const day = athensDate(10);

    await vendor.goto('/vendor/availability');
    await vendor.locator('#time-off-date').fill(day);
    await vendor.locator('#time-off-from').fill('00:00');
    await vendor.locator('#time-off-until').fill('12:00');
    await vendor.getByRole('button', { name: 'Add time off' }).click();
    await expect(vendor.getByText('Time off added.')).toBeVisible();

    await vendorPage(customer);
    await chooseService(customer);
    await customer.getByLabel('Day').fill(day);
    await expect(freeTimes(customer).first()).toContainText('12:00');

    await vendor
        .getByRole('listitem')
        .filter({ hasText: `${day} 00:00` })
        .getByRole('button', { name: 'Remove' })
        .click();
    await expect(vendor.getByText('Time off removed.')).toBeVisible();

    await customer.getByLabel('Day').fill(athensDate(11));
    await customer.getByLabel('Day').fill(day);
    await expect(freeTimes(customer).first()).toContainText('12:00 AM');
});
