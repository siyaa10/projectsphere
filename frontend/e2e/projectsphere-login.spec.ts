import { test, expect } from '@playwright/test';

const runtime = globalThis as typeof globalThis & {
  process?: {
    env: Record<string, string | undefined>;
  };
};

test('Super Admin can sign in and view the platform dashboard', async ({ page }) => {
const email = runtime.process?.env['SUPER_ADMIN_EMAIL'];
const password = runtime.process?.env['SUPER_ADMIN_PASSWORD'];

  expect(email, 'Super Admin email must be configured').toBeTruthy();
  expect(password, 'Super Admin password must be configured').toBeTruthy();

  await page.goto('/login');

  await page.locator('#email').fill(email!);
  await page.locator('#password').fill(password!);

  await page.getByRole('button', { name: 'Sign In' }).click();

  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();

  await expect(page.getByText('Total Organizations')).toBeVisible();
  await expect(page.getByText('Recent Organizations')).toBeVisible();
  await expect(page.getByText('Platform Activity')).toBeVisible();
});
