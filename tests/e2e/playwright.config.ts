import { defineConfig } from '@playwright/test';

/**
 * CloudSX E2E test configuration.
 *
 * The app may be served behind a configurable web prefix (e.g. /panel/).
 * Set CLOUDSX_BASE_URL to include the prefix, for example:
 *   CLOUDSX_BASE_URL=http://localhost:5106/panel/
 *
 * Default admin credentials come from env vars; see helpers/auth.ts.
 */
export default defineConfig({
  testDir: '.',
  testMatch: '*.spec.ts',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: 1,
  reporter: [
    ['list'],
    ['html', { open: 'never' }],
  ],

  use: {
    baseURL: process.env.CLOUDSX_BASE_URL || 'http://localhost:5106',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
    actionTimeout: 15_000,
  },

  timeout: 30_000,
  expect: {
    timeout: 10_000,
  },

  projects: [
    {
      name: 'chromium',
      use: {
        browserName: 'chromium',
        viewport: { width: 1440, height: 900 },
      },
    },
  ],
});
