import { fileURLToPath } from 'node:url';

import { defineConfig, devices } from '@playwright/test';

const appDir = fileURLToPath(new URL('apps/admin', import.meta.url));
const port = 4173;

export default defineConfig({
  fullyParallel: false,
  outputDir: 'test-results/playwright',
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
  reporter: 'line',
  retries: process.env.CI ? 2 : 0,
  testDir: './apps/admin/e2e',
  timeout: 30_000,
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    trace: 'retain-on-failure',
  },
  webServer: {
    command: `pnpm exec vite --mode development --host 127.0.0.1 --port ${port}`,
    cwd: appDir,
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
    url: `http://127.0.0.1:${port}/auth/login`,
  },
});
