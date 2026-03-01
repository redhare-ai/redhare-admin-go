import type { Page } from '@playwright/test';

import { expect, test } from '@playwright/test';

const host = '127.0.0.1';
const rememberKey = `REMEMBER_ME_USERNAME_${host}`;
const keepLoginKey = `KEEP_LOGIN_PREFERENCE_${host}`;
const apiOrigin = 'http://localhost:7788';
const sseOrigin = 'http://localhost:7789';

async function mockSuccessfulAuthApi(page: Page) {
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
          roles: ['super'],
          tenantId: 0,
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

    if (url.pathname === '/admin/v1/perm-codes') {
      await route.fulfill({
        body: JSON.stringify({
          codes: ['system:access:backend'],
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
}

async function getPersistedAccessStore(page: Page) {
  return await page.evaluate(() => {
    const storages = [
      { name: 'localStorage', storage: localStorage },
      { name: 'sessionStorage', storage: sessionStorage },
    ];

    for (const { name, storage } of storages) {
      for (let i = 0; i < storage.length; i += 1) {
        const key = storage.key(i);
        if (!key || !key.endsWith('core-access')) {
          continue;
        }

        return {
          key,
          storage: name,
          value: storage.getItem(key),
        };
      }
    }

    return null;
  });
}

async function resetAuthPreferences(page: Page) {
  await page.addInitScript(
    ([rememberStorageKey, keepLoginStorageKey]) => {
      localStorage.removeItem(rememberStorageKey);
      localStorage.removeItem(keepLoginStorageKey);
      sessionStorage.clear();
    },
    [rememberKey, keepLoginKey],
  );
}

test.describe('login page smoke', () => {
  test('shows keep login unchecked by default', async ({ page }) => {
    await resetAuthPreferences(page);

    await page.goto('/auth/login', { waitUntil: 'networkidle' });

    await expect(page.locator('[data-testid="login-username"]')).toBeVisible();
    await expect(
      page.locator('[data-testid="keep-login-checkbox"] [role="checkbox"]'),
    ).toHaveAttribute('data-state', 'unchecked');
  });

  test('restores remembered username and keep login preference', async ({
    page,
  }) => {
    await page.addInitScript(
      ([rememberStorageKey, keepLoginStorageKey]) => {
        localStorage.setItem(rememberStorageKey, 'demo-admin');
        localStorage.setItem(keepLoginStorageKey, '1');
      },
      [rememberKey, keepLoginKey],
    );

    await page.goto('/auth/login', { waitUntil: 'networkidle' });

    await expect(page.locator('[data-testid="login-username"]')).toHaveValue(
      'demo-admin',
    );
    await expect(
      page.locator(
        '[data-testid="remember-username-checkbox"] [role="checkbox"]',
      ),
    ).toHaveAttribute('data-state', 'checked');
    await expect(
      page.locator('[data-testid="keep-login-checkbox"] [role="checkbox"]'),
    ).toHaveAttribute('data-state', 'checked');
  });

  test('stores auth tokens in sessionStorage when keep login is unchecked', async ({
    page,
  }) => {
    await resetAuthPreferences(page);
    await mockSuccessfulAuthApi(page);

    await page.goto('/auth/login', { waitUntil: 'networkidle' });

    await page.locator('[data-testid="login-username"]').fill('demo-admin');
    await page.locator('[data-testid="login-password"]').fill('secret');
    await page.locator('[data-testid="login-submit"]').click();

    await page.waitForFunction(async () => {
      const storages = [localStorage, sessionStorage];
      return storages.some((storage) =>
        Array.from({ length: storage.length }).some((_, index) => {
          const key = storage.key(index);
          return key?.endsWith('core-access');
        }),
      );
    });

    const persistedStore = await getPersistedAccessStore(page);

    expect(persistedStore?.storage).toBe('sessionStorage');
    expect(persistedStore?.value).toContain('access-token-demo');
    expect(persistedStore?.value).toContain('refresh-token-demo');
  });

  test('stores auth tokens in localStorage when keep login is checked', async ({
    page,
  }) => {
    await resetAuthPreferences(page);
    await mockSuccessfulAuthApi(page);

    await page.goto('/auth/login', { waitUntil: 'networkidle' });

    await page
      .locator('[data-testid="keep-login-checkbox"] [role="checkbox"]')
      .click();
    await page.locator('[data-testid="login-username"]').fill('demo-admin');
    await page.locator('[data-testid="login-password"]').fill('secret');
    await page.locator('[data-testid="login-submit"]').click();

    await page.waitForFunction(async () => {
      const storages = [localStorage, sessionStorage];
      return storages.some((storage) =>
        Array.from({ length: storage.length }).some((_, index) => {
          const key = storage.key(index);
          return key?.endsWith('core-access');
        }),
      );
    });

    const persistedStore = await getPersistedAccessStore(page);

    expect(persistedStore?.storage).toBe('localStorage');
    expect(persistedStore?.value).toContain('access-token-demo');
    expect(persistedStore?.value).toContain('refresh-token-demo');
  });
});
