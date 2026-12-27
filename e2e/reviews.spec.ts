import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';

import { expect, test } from './fixtures';

// outcomes.spec.ts, which runs before this one, closed appointments of the seeded customer as done.
// Tests here run in order and build on each other: review, rate, community review, reply, report.

const tags = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'];

async function expectNoViolations(page: Page) {
    const { violations } = await new AxeBuilder({ page }).withTags(tags).analyze();
    expect(violations.map((v) => v.id)).toEqual([]);
}

let appointmentId = '';

test('a customer reviews a completed appointment, and it waits for the vendor to rate them', async ({
    customer,
    page,
}) => {
    await customer.goto('/appointments');
    const write = customer.getByRole('link', { name: 'Write a review' });
    await expect(write.first()).toBeVisible();
    await write.first().click();

    await expect(customer.getByRole('heading', { name: /How was your appointment with/ })).toBeVisible();
    appointmentId = /\/appointments\/(\d+)\/review/.exec(customer.url())![1];
    await expectNoViolations(customer);

    // A rating is required.
    const submit = customer.getByRole('button', { name: 'Submit review' });
    await expect(submit).toBeDisabled();
    await customer.getByRole('radio', { name: '4 of 5 stars' }).check({ force: true });
    await customer.getByLabel('Your review (optional)').fill('Fixed the boiler quickly');
    await customer.getByLabel('A private note to the vendor (optional)').fill('Please keep the invoice shorter');
    await submit.click();

    await expect(customer).toHaveURL(/\/vendors\/\d+$/);
    await expect(customer.getByText(/Your review will be published when the vendor has rated you/)).toBeVisible();
    await expect(customer.getByText('Waiting to be published. Only you can see it until then.')).toBeVisible();

    // Nobody else sees it yet.
    await page.goto('/vendors/1');
    await expect(page.getByText('No reviews yet.')).toBeVisible();
    await expect(page.getByText('Fixed the boiler quickly')).toHaveCount(0);
});

test('the vendor rates the customer anonymously, which publishes the review', async ({ customer, vendor, page }) => {
    await vendor.goto(`/appointments/${appointmentId}/rating`);
    await expect(vendor.getByText(/Your rating is anonymous/)).toBeVisible();
    await expectNoViolations(vendor);

    const submit = vendor.getByRole('button', { name: 'Submit rating' });
    await expect(submit).toBeDisabled();
    for (const question of ['Came on time', 'Was polite', 'Followed the agreement']) {
        await vendor
            .getByRole('group', { name: question })
            .getByRole('radio', { name: '5 of 5 stars' })
            .check({ force: true });
    }
    await submit.click();
    await expect(vendor.getByText('Thank you. Your rating is anonymous.')).toBeVisible();

    // The review is public now, with the vendor's page showing it and its rating.
    await page.goto('/vendors/1');
    await expect(page.getByText('Fixed the boiler quickly')).toBeVisible();
    await expect(page.getByText('Customer C.')).toBeVisible();
    await expect(page.getByText('Verified appointment').first()).toBeVisible();
    await expect(page.getByText('Please keep the invoice shorter')).toHaveCount(0);
    await expect(page.getByText('New (1 reviews)').first()).toBeVisible();
    await expectNoViolations(page);

    // The customer's own page shows it with a way to change it.
    await customer.goto('/vendors/1');
    await expect(customer.getByRole('button', { name: 'Edit' })).toBeVisible();

    // The vendor is told, and the appointment reads as rated.
    await vendor.goto('/notifications');
    await expect(vendor.getByText(/gave you 4 of 5 stars/).first()).toBeVisible();
    await vendor.goto('/appointments?tab=with-me&view=list');
    await expect(vendor.getByText('Customer rated').first()).toBeVisible();

    // The appointment on the customer's page is reviewed, and the other one still waits.
    await customer.goto('/appointments');
    await expect(customer.getByText('Reviewed', { exact: true }).first()).toBeVisible();
    await expect(customer.getByRole('link', { name: 'Write a review' })).toHaveCount(1);
});

test('someone with no appointment writes a community review, which is labelled and not counted', async ({
    arabic,
    page,
}) => {
    await arabic.goto('/vendors/1');
    await arabic.locator('summary', { hasText: 'اكتب مراجعة' }).click();
    await expect(arabic.getByLabel('مراجعتك (اختياري)')).toBeVisible();
    await arabic.locator('label', { has: arabic.getByRole('radio', { name: '1 من 5 نجوم' }) }).click();
    await arabic.getByLabel('مراجعتك (اختياري)').fill('Nobody picked up the phone');
    await arabic.getByRole('button', { name: 'إرسال المراجعة' }).click();
    await expect(arabic.getByText('شكرًا على مراجعتك.')).toBeVisible();

    await page.goto('/vendors/1');
    const other = page.getByRole('heading', { name: 'Reviews from other visitors' });
    await expect(other).toBeVisible();
    await expect(page.getByText('Nobody picked up the phone')).toBeVisible();
    await expect(page.getByText('Not a verified customer')).toBeVisible();
    // Still one counted review, the verified one.
    await expect(page.getByText('New (1 reviews)').first()).toBeVisible();
    await expectNoViolations(page);
});

test('the vendor replies to a review, reports another, and cannot change either', async ({ customer, vendor }) => {
    await vendor.goto('/vendor/reviews');
    await expectNoViolations(vendor);

    const verified = vendor.getByRole('listitem').filter({ hasText: 'Fixed the boiler quickly' });
    await expect(verified.getByText('Please keep the invoice shorter')).toBeVisible();
    await verified.getByLabel('Your reply').fill('Thank you, we will keep invoices shorter');
    await verified.getByRole('button', { name: 'Send reply' }).click();
    await expect(vendor.getByText('Reply sent.')).toBeVisible();
    await expect(verified.getByLabel('Your reply')).toHaveCount(0);
    await expect(verified.getByText('Thank you, we will keep invoices shorter')).toBeVisible();

    const community = vendor.getByRole('listitem').filter({ hasText: 'Nobody picked up the phone' });
    await community.getByRole('button', { name: 'Report this review' }).click();
    await community.getByLabel('Why are you reporting it?').selectOption('fake');
    await community.getByRole('button', { name: 'Report review' }).click();
    await expect(vendor.getByText('Thank you. An admin will look at this review.')).toBeVisible();
    await expect(community.getByText('Reported. An admin will look at it.')).toBeVisible();

    // There is no way to edit or delete a review from here.
    await expect(vendor.getByRole('button', { name: /Delete|Edit/ })).toHaveCount(0);

    // The customer is told about the reply, and it shows under their review.
    await customer.goto('/notifications');
    await expect(customer.getByText(/replied to your review/).first()).toBeVisible();
    await customer.goto('/vendors/1');
    await expect(customer.getByText('Thank you, we will keep invoices shorter')).toBeVisible();
});

test('a customer changes their review and the rating follows', async ({ customer }) => {
    await customer.goto('/vendors/1');
    await customer.getByRole('button', { name: 'Edit' }).click();
    await customer
        .locator('label', { has: customer.getByRole('radio', { name: '5 of 5 stars' }) })
        .last()
        .click();
    await customer.getByRole('button', { name: 'Save changes' }).click();
    await expect(customer.getByText('Review updated.')).toBeVisible();
    await expect(customer.getByText('5 of 5 stars').first()).toBeVisible();
});

test('a guest is sent to log in from a review form', async ({ page }) => {
    await page.goto('/appointments/1/review');
    await expect(page).toHaveURL(/\/login/);
});

test('search can sort by rating', async ({ page }) => {
    await page.goto('/vendors');
    await page.getByLabel('Sort by').selectOption('rating');
    await page.getByRole('button', { name: 'Search' }).click();
    await expect(page).toHaveURL(/sort=rating/);
});
