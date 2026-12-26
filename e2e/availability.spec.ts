import { expect, test } from './fixtures';
import { athensDate, vendorPage } from './helpers';

const freeTimes = (page: import('@playwright/test').Page) =>
    page.getByRole('list', { name: 'Free times' }).getByRole('button');

test('a day off leaves no free times, and removing it brings them back', async ({ customer, vendor }) => {
    const dayOff = athensDate(6);

    await vendor.goto('/vendor/availability');
    await vendor.getByLabel('Date', { exact: true }).fill(dayOff);
    await vendor.getByLabel('Reason (optional)').fill('Public holiday');
    await vendor.getByRole('button', { name: 'Add day off' }).click();
    await expect(vendor.getByText('Day off added.')).toBeVisible();
    await expect(vendor.getByText('Public holiday')).toBeVisible();

    await vendorPage(customer);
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
    await customer.getByLabel('Day').fill(day);
    await expect(freeTimes(customer).first()).toBeVisible();
    const before = await freeTimes(customer).count();

    await vendor.goto('/vendor/availability');
    await vendor.getByLabel('Appointment length').selectOption('60');
    await vendor.getByRole('button', { name: 'Save availability' }).click();
    await expect(vendor.getByText('Availability saved.')).toBeVisible();

    await customer.getByLabel('Day').fill(athensDate(9));
    await customer.getByLabel('Day').fill(day);
    await expect(freeTimes(customer)).toHaveCount(Math.floor(before / 2));

    await vendor.getByLabel('Appointment length').selectOption('30');
    await vendor.getByRole('button', { name: 'Save availability' }).click();
    await expect(vendor.getByText('Availability saved.')).toBeVisible();
});

test('invalid working hours show an error and are not saved', async ({ vendor }) => {
    await vendor.goto('/vendor/availability');

    await vendor.getByLabel('Opens at').first().fill('18:00');
    await vendor.getByLabel('Closes at').first().fill('09:00');
    await vendor.getByRole('button', { name: 'Save availability' }).click();

    await expect(vendor.getByRole('alert').first()).toBeVisible();
});
