import { test, expect, Page } from '@playwright/test';

function getEnv(key: string): string | undefined {
  return process.env[key]?.trim() || undefined;
}

async function signIn(page: Page, email: string, password: string): Promise<void> {
  await page.goto('/login');
  await page.locator('#email').fill(email);
  await page.locator('#password').fill(password);
  await page.getByRole('button', { name: 'Sign In' }).click();
  await expect(page).toHaveURL(/\/dashboard$/);
}

test.describe('ProjectSphere Role Workflows, RBAC, and Session Management', () => {
  test('2. Invalid login credentials display authentication error without redirecting', async ({
    page,
  }) => {
    await page.goto('/login');
    await page.locator('#email').fill('nonexistent.user@projectsphere.local');
    await page.locator('#password').fill('WrongPassword!999');
    await page.getByRole('button', { name: 'Sign In' }).click();

    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole('alert')).toBeVisible();
  });

  test('3. Organization Admin can sign in and access organization-scoped navigation', async ({
    page,
  }) => {
    const email = getEnv('E2E_ORG_ADMIN_EMAIL');
    const password = getEnv('E2E_ORG_ADMIN_PASSWORD') || getEnv('DEMO_USER_PASSWORD');
    test.skip(!email || !password, 'E2E_ORG_ADMIN_EMAIL and password env vars are required');

    await signIn(page, email!, password!);
    await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();

    const nav = page.getByRole('navigation', { name: 'Main navigation' });
    await expect(nav.getByRole('link', { name: 'Employees' })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'Organization Profile' })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'Projects', exact: true })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'Audit Logs' })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'Organizations' })).toHaveCount(0);

    await nav.getByRole('link', { name: 'Employees' }).click();
    await expect(page).toHaveURL(/\/employees$/);
    await expect(page.getByRole('heading', { name: 'Employees' })).toBeVisible();
  });

  test('4. Project Manager can sign in and access project and task navigation', async ({
    page,
  }) => {
    const email = getEnv('E2E_PM_EMAIL');
    const password = getEnv('E2E_PM_PASSWORD') || getEnv('DEMO_USER_PASSWORD');
    test.skip(!email || !password, 'E2E_PM_EMAIL and password env vars are required');

    await signIn(page, email!, password!);
    await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();

    const nav = page.getByRole('navigation', { name: 'Main navigation' });
    await expect(nav.getByRole('link', { name: 'Projects', exact: true })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'All Tasks' })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'My Tasks' })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'Employees' })).toHaveCount(0);
    await expect(nav.getByRole('link', { name: 'Organizations' })).toHaveCount(0);
  });

  test('5. Team Member can sign in and view My Tasks', async ({ page }) => {
    const email = getEnv('E2E_TEAM_MEMBER_EMAIL');
    const password = getEnv('E2E_TEAM_MEMBER_PASSWORD') || getEnv('DEMO_USER_PASSWORD');
    test.skip(!email || !password, 'E2E_TEAM_MEMBER_EMAIL and password env vars are required');

    await signIn(page, email!, password!);
    await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();

    const nav = page.getByRole('navigation', { name: 'Main navigation' });
    await expect(nav.getByRole('link', { name: 'My Tasks' })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'All Tasks' })).toHaveCount(0);
    await expect(nav.getByRole('link', { name: 'Employees' })).toHaveCount(0);

    await nav.getByRole('link', { name: 'My Tasks' }).click();
    await expect(page).toHaveURL(/\/my-tasks$/);
    await expect(page.getByRole('heading', { name: 'My Tasks' })).toBeVisible();
  });

  test('6. Project Manager can create a project and task and clean up created records', async ({
    page,
  }) => {
    const email = getEnv('E2E_PM_EMAIL');
    const password = getEnv('E2E_PM_PASSWORD') || getEnv('DEMO_USER_PASSWORD');
    test.skip(!email || !password, 'E2E_PM_EMAIL and password env vars are required');

    const uniqueSuffix = Date.now().toString();
    const projectName = `E2E Playwright Project ${uniqueSuffix}`;
    const taskTitle = `E2E Playwright Task ${uniqueSuffix}`;

    await signIn(page, email!, password!);

    // Navigate to Projects and create a unique project
    await page.getByRole('link', { name: 'Projects', exact: true }).click();
    await expect(page).toHaveURL(/\/projects$/);
    await page.getByRole('button', { name: '+ New Project' }).click();
    await page.locator('#projName').fill(projectName);
    await page.locator('#projDesc').fill('Automated Playwright E2E verification project');
    await page.locator('#projPriority').selectOption('HIGH');
    await page.locator('#projStatus').selectOption('ACTIVE');
    await page.getByRole('button', { name: 'Create Project' }).click();

    await expect(page.getByText(projectName)).toBeVisible();

    // Navigate to All Tasks and create a unique task in that project
    await page.getByRole('link', { name: 'All Tasks' }).click();
    await expect(page).toHaveURL(/\/tasks$/);
    await page.getByRole('button', { name: '+ New Task' }).click();
    await page.locator('#taskProject').selectOption({ label: projectName });
    await page.locator('#taskTitle').fill(taskTitle);
    await page.locator('#taskPriority').selectOption('HIGH');
    await page.getByRole('button', { name: 'Create Task' }).click();

    await expect(page.getByText(taskTitle)).toBeVisible();

    // Clean up: delete the created task then the created project
    const taskRow = page.locator('tr', { hasText: taskTitle });
    await taskRow.getByRole('button', { name: 'Delete' }).click();
    await page.getByRole('button', { name: 'Delete Task' }).click();
    await expect(page.getByText(taskTitle)).toHaveCount(0);

    await page.getByRole('link', { name: 'Projects', exact: true }).click();
    const projRow = page.locator('tr', { hasText: projectName });
    await projRow.getByRole('button', { name: 'Delete' }).click();
    await page.getByRole('button', { name: 'Delete Project' }).click();
    await expect(page.locator('tr', { hasText: projectName })).toHaveCount(0);
  });

  test('7. Role-based route guards block unauthorized direct URL navigation', async ({
    page,
  }) => {
    const email = getEnv('E2E_TEAM_MEMBER_EMAIL');
    const password = getEnv('E2E_TEAM_MEMBER_PASSWORD') || getEnv('DEMO_USER_PASSWORD');
    test.skip(!email || !password, 'E2E_TEAM_MEMBER_EMAIL and password env vars are required');

    await signIn(page, email!, password!);

    // Team Member attempting to navigate to Super Admin or Org Admin routes is redirected to /dashboard
    await page.goto('/organizations');
    await expect(page).toHaveURL(/\/dashboard$/);

    await page.goto('/employees');
    await expect(page).toHaveURL(/\/dashboard$/);

    await page.goto('/audit-logs');
    await expect(page).toHaveURL(/\/dashboard$/);
  });

  test('8. Sign Out clears session and redirects protected routes back to login', async ({
    page,
  }) => {
    const email = getEnv('SUPER_ADMIN_EMAIL');
    const password = getEnv('SUPER_ADMIN_PASSWORD');
    test.skip(!email || !password, 'SUPER_ADMIN_EMAIL and SUPER_ADMIN_PASSWORD are required');

    await signIn(page, email!, password!);
    await page.getByRole('button', { name: 'Sign Out' }).click();

    await expect(page).toHaveURL(/\/login$/);

    // Attempting to access protected dashboard after logout redirects to /login
    await page.goto('/dashboard');
    await expect(page).toHaveURL(/\/login$/);
  });
});
