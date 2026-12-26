import { expect, test } from './fixtures';

test('a vendor chooses SMS, sees which phone gets it, and the choice is saved', async ({ vendor }) => {
    await vendor.goto('/vendor/settings');
    await vendor.waitForLoadState('networkidle');

    const how = vendor.getByRole('group', { name: 'How you are told about appointments' });
    await expect(how.getByRole('radio', { name: 'Email only' })).toBeChecked();
    await expect(vendor.getByRole('group', { name: 'Send SMS to' })).toHaveCount(0);

    await how.getByRole('radio', { name: 'Email and SMS' }).check();

    // No SMS provider is set up in the test app, so the page says email is used until there is one.
    await expect(vendor.getByText(/Text messages are not switched on yet/)).toBeVisible();

    const where = vendor.getByRole('group', { name: 'Send SMS to' });
    await expect(where.getByRole('radio', { name: /My business phone/ })).toBeChecked();
    await expect(where.getByText('+302101234567')).toBeVisible();

    // The seeded owner has no phone on their profile, so that option is locked and says why.
    const profile = where.getByRole('radio', { name: /My profile phone/ });
    await expect(profile).toBeDisabled();
    await expect(where.getByText('Add a phone number to your profile to use it for SMS.')).toBeVisible();
    await expect(where.getByRole('link', { name: 'Open profile' })).toHaveAttribute('href', '/profile');

    await vendor.getByRole('button', { name: 'Save settings' }).click();
    await expect(vendor.getByText('Settings saved.')).toBeVisible();

    await vendor.reload();
    await expect(how.getByRole('radio', { name: 'Email and SMS' })).toBeChecked();

    // Put it back, so the other specs find a vendor who is told by email only.
    await vendor.waitForLoadState('networkidle');
    await how.getByRole('radio', { name: 'Email only' }).check();
    await vendor.getByRole('button', { name: 'Save settings' }).click();
    await expect(vendor.getByText('Settings saved.')).toBeVisible();
    await expect(how.getByRole('radio', { name: 'Email only' })).toBeChecked();
});
