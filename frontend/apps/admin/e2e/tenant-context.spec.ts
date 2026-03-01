import type { Page } from '@playwright/test';

import { expect, test } from '@playwright/test';

const apiOrigin = 'http://localhost:7788';
const sseOrigin = 'http://localhost:7789';

type MockPortalOptions = {
  permissionCodes: string[];
  roles: string[];
  tenantId: number;
  tenants: Array<{
    id: number;
    name: string;
    tenant_id: number;
  }>;
};

type MockPortalStats = {
  meCalls: number;
  meTenantHeaders: Array<null | string>;
  userListTenantHeaders: Array<null | string>;
};

function jsonHeaders() {
  return {
    'access-control-allow-origin': '*',
    'content-type': 'application/json',
  };
}

async function mockPortalApi(
  page: Page,
  options: MockPortalOptions,
): Promise<MockPortalStats> {
  const stats: MockPortalStats = {
    meCalls: 0,
    meTenantHeaders: [],
    userListTenantHeaders: [],
  };

  await page.route(`${sseOrigin}/**`, async (route) => {
    await route.fulfill({
      body: '',
      headers: {
        'access-control-allow-origin': '*',
        'content-type': 'text/event-stream',
      },
      status: 200,
    });
  });

  await page.route(`${apiOrigin}/**`, async (route) => {
    const request = route.request();
    const url = new URL(request.url());

    if (request.method() === 'OPTIONS') {
      await route.fulfill({
        body: '',
        headers: {
          'access-control-allow-headers': '*',
          'access-control-allow-methods': 'GET,POST,PUT,DELETE,OPTIONS',
          'access-control-allow-origin': 'http://127.0.0.1:4173',
        },
        status: 204,
      });
      return;
    }

    if (url.pathname === '/admin/v1/login') {
      await route.fulfill({
        body: JSON.stringify({
          access_token: 'access-token-demo',
          expires_in: 900,
          refresh_expires_in: 86_400,
          refresh_token: 'refresh-token-demo',
        }),
        headers: jsonHeaders(),
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/me') {
      stats.meCalls += 1;
      stats.meTenantHeaders.push(request.headers()['x-tenant-id'] ?? null);

      await route.fulfill({
        body: JSON.stringify({
          avatar: '',
          description: '',
          homePath: '/analytics',
          id: 1,
          nickname: 'Demo',
          realname: 'Demo Admin',
          roles: options.roles,
          tenantId: options.tenantId,
          token: 'access-token-demo',
          username: 'demo-admin',
        }),
        headers: jsonHeaders(),
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/me/tenants') {
      await route.fulfill({
        body: JSON.stringify({
          items: options.tenants,
          total: options.tenants.length,
        }),
        headers: jsonHeaders(),
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/tenants' && request.method() === 'GET') {
      await route.fulfill({
        body: JSON.stringify({
          items: options.tenants,
          total: options.tenants.length,
        }),
        headers: jsonHeaders(),
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/perm-codes') {
      await route.fulfill({
        body: JSON.stringify({
          codes: options.permissionCodes,
        }),
        headers: jsonHeaders(),
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/users') {
      stats.userListTenantHeaders.push(request.headers()['x-tenant-id'] ?? null);
      await route.fulfill({
        body: JSON.stringify({
          items: [],
          total: 0,
        }),
        headers: jsonHeaders(),
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/logout') {
      await route.fulfill({
        body: '{}',
        headers: jsonHeaders(),
        status: 200,
      });
      return;
    }

    // Keep unrelated API calls deterministic in e2e.
    await route.fulfill({
      body: '{}',
      headers: jsonHeaders(),
      status: 200,
    });
  });

  return stats;
}

async function loginFromUI(page: Page) {
  await page.goto('/auth/login', { waitUntil: 'networkidle' });
  await page.locator('[data-testid="login-username"]').fill('demo-admin');
  await page.locator('[data-testid="login-password"]').fill('secret');
  await page.locator('[data-testid="login-submit"]').click();
  await expect(page).toHaveURL(/analytics/);
}

async function openTenantSwitcher(page: Page) {
  const trigger = page.getByText(/Tenant \d+|Select Tenant|Platform|平台/).first();
  await expect(trigger).toBeVisible();
  await trigger.click();
}

test.describe('tenant context routing and switching', () => {
  test('platform admin without tenant is redirected to tenant required page', async ({
    page,
  }) => {
    const stats = await mockPortalApi(page, {
      permissionCodes: ['system:access:backend', 'sys:platform_admin'],
      roles: ['sys:platform_admin'],
      tenantId: 0,
      tenants: [],
    });

    await loginFromUI(page);
    await page.goto('/#/opm/users', { waitUntil: 'networkidle' });

    await expect(page).toHaveURL(/tenant\/required/);
    await expect.poll(() => stats.meCalls).toBeGreaterThan(0);
    expect(stats.meTenantHeaders.every((header) => header === null)).toBe(true);
  });

  test('tenant switch updates active tenant context without forcing relogin', async ({
    page,
  }) => {
    const stats = await mockPortalApi(page, {
      permissionCodes: ['system:access:backend', 'sys:tenant_manager'],
      roles: ['sys:tenant_manager'],
      tenantId: 1001,
      tenants: [
        { id: 1001, name: 'Tenant 1001', tenant_id: 1001 },
        { id: 1002, name: 'Tenant 1002', tenant_id: 1002 },
      ],
    });

    await loginFromUI(page);

    await openTenantSwitcher(page);
    await page.getByRole('menuitem', { name: 'Tenant 1002' }).click();
    await expect(page.getByText('Tenant 1002').first()).toBeVisible();

    await page.goto('/#/opm/users', { waitUntil: 'networkidle' });
    await expect(page).not.toHaveURL(/auth\/login/);
    await expect.poll(() => stats.userListTenantHeaders.length).toBeGreaterThan(0);
    expect(stats.userListTenantHeaders.at(-1)).toBe('1002');
    expect(stats.meTenantHeaders.every((header) => header === null)).toBe(true);

    const callCountBeforeReload = stats.userListTenantHeaders.length;
    await page.reload({ waitUntil: 'networkidle' });
    await page.goto('/#/opm/users', { waitUntil: 'networkidle' });
    await expect.poll(() => stats.userListTenantHeaders.length).toBeGreaterThan(
      callCountBeforeReload,
    );
    expect(stats.userListTenantHeaders.at(-1)).toBe('1002');
  });

  test('platform admin can switch back to platform context', async ({ page }) => {
    await mockPortalApi(page, {
      permissionCodes: ['system:access:backend', 'sys:platform_admin'],
      roles: ['sys:platform_admin'],
      tenantId: 1001,
      tenants: [
        { id: 1001, name: 'Tenant 1001', tenant_id: 1001 },
        { id: 1002, name: 'Tenant 1002', tenant_id: 1002 },
      ],
    });

    await loginFromUI(page);
    await openTenantSwitcher(page);
    await page.getByRole('menuitem', { name: /Platform|平台/ }).click();
    await expect(page.getByText(/Platform|平台/).first()).toBeVisible();

    await page.goto('/#/opm/users', { waitUntil: 'networkidle' });
    await expect(page).toHaveURL(/tenant\/required/);
  });

  test('platform admin defaults to platform context after login', async ({
    page,
  }) => {
    await mockPortalApi(page, {
      permissionCodes: ['system:access:backend', 'sys:platform_admin'],
      roles: ['sys:platform_admin'],
      tenantId: 1001,
      tenants: [
        { id: 1001, name: 'Tenant 1001', tenant_id: 1001 },
        { id: 1002, name: 'Tenant 1002', tenant_id: 1002 },
      ],
    });

    await loginFromUI(page);
    await expect(page.getByText(/Platform|平台/).first()).toBeVisible();
  });
});
