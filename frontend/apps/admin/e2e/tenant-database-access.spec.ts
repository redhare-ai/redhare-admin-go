import type { Page } from '@playwright/test';

import { expect, test } from '@playwright/test';

const apiOrigin = 'http://localhost:7788';
const sseOrigin = 'http://localhost:7789';

type MockPortalOptions = {
  permissionCodes: string[];
  roles: string[];
  tenantId: number;
};

type MockPortalStats = {
  tenantDatabaseListCalls: number;
  tenantDatabaseListTenantHeader: null | string;
};

async function mockPortalApi(
  page: Page,
  options: MockPortalOptions,
): Promise<MockPortalStats> {
  const stats: MockPortalStats = {
    tenantDatabaseListCalls: 0,
    tenantDatabaseListTenantHeader: null,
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
        headers: {
          'access-control-allow-origin': '*',
          'content-type': 'application/json',
        },
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/me') {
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
        headers: {
          'access-control-allow-origin': '*',
          'content-type': 'application/json',
        },
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/me/tenants') {
      await route.fulfill({
        body: JSON.stringify({
          items:
            options.tenantId > 0
              ? [
                  {
                    id: options.tenantId,
                    name: `Tenant ${options.tenantId}`,
                    tenant_id: options.tenantId,
                  },
                ]
              : [],
          total: options.tenantId > 0 ? 1 : 0,
        }),
        headers: {
          'access-control-allow-origin': '*',
          'content-type': 'application/json',
        },
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/perm-codes') {
      await route.fulfill({
        body: JSON.stringify({
          codes: options.permissionCodes,
        }),
        headers: {
          'access-control-allow-origin': '*',
          'content-type': 'application/json',
        },
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/tenants/databases') {
      stats.tenantDatabaseListCalls += 1;
      stats.tenantDatabaseListTenantHeader =
        request.headers()['x-tenant-id'] ?? null;
      await route.fulfill({
        body: JSON.stringify({
          items: [
            {
              dsn: 'host=db.example.com dbname=tenant_1001',
              tenant_id: 1001,
              updated_at: '2026-03-01T00:00:00Z',
              updated_by: 1,
            },
          ],
          total: 1,
        }),
        headers: {
          'access-control-allow-origin': '*',
          'content-type': 'application/json',
        },
        status: 200,
      });
      return;
    }

    if (url.pathname === '/admin/v1/logout') {
      await route.fulfill({
        body: '{}',
        headers: {
          'access-control-allow-origin': '*',
          'content-type': 'application/json',
        },
        status: 200,
      });
      return;
    }

    await route.continue();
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

test.describe('tenant database route access', () => {
  test('redirects non-platform user away from /tenant/databases', async ({
    page,
  }) => {
    const stats = await mockPortalApi(page, {
      permissionCodes: ['system:access:backend'],
      roles: ['tenant:manager'],
      tenantId: 1001,
    });

    await loginFromUI(page);

    await page.goto('/#/tenant/databases', { waitUntil: 'networkidle' });

    await expect(page).toHaveURL(/analytics/);
    expect(stats.tenantDatabaseListCalls).toBe(0);
  });

  test('allows platform admin to access /tenant/databases and load mappings', async ({
    page,
  }) => {
    const stats = await mockPortalApi(page, {
      permissionCodes: ['system:access:backend', 'sys:platform_admin'],
      roles: ['sys:platform_admin'],
      tenantId: 0,
    });

    await loginFromUI(page);

    await page.goto('/#/tenant/databases', { waitUntil: 'networkidle' });

    await expect(page).toHaveURL(/tenant\/databases/);
    await expect.poll(() => stats.tenantDatabaseListCalls).toBeGreaterThan(0);
    expect(stats.tenantDatabaseListTenantHeader).toBeNull();
  });
});
