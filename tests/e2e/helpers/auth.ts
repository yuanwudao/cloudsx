import { createHmac } from 'crypto';
import { Page, expect } from '@playwright/test';

/** Default admin credentials – override via env vars for non-default setups. */
const ADMIN_USERNAME = process.env.CLOUDSX_ADMIN_USER || 'admin';
const ADMIN_PASSWORD = process.env.CLOUDSX_ADMIN_PASS || 'admin123';

const JWT_SECRET = process.env.CLOUDSX_JWT_SECRET || 'e2e-test-jwt-secret-key-32byte!';

/**
 * Generate a valid JWT token directly, bypassing the login API entirely.
 * This avoids rate limiting issues during E2E tests.
 */
function generateToken(userId: number): string {
  const header = Buffer.from(JSON.stringify({ alg: 'HS256', typ: 'JWT' })).toString('base64url');
  const exp = Math.floor(Date.now() / 1000) + 12 * 60 * 60; // 12h
  const payload = Buffer.from(JSON.stringify({
    user_id: userId,
    iss: 'cloudsx',
    exp,
  })).toString('base64url');
  const signature = createHmac('sha256', JWT_SECRET)
    .update(`${header}.${payload}`)
    .digest('base64url');
  return `${header}.${payload}.${signature}`;
}

/**
 * Navigate to the login page and authenticate with the given credentials.
 * Used by auth tests that specifically test the login UI flow.
 */
export async function login(
  page: Page,
  username: string,
  password: string,
): Promise<void> {
  await page.goto('login');

  const userField = page.locator('input[placeholder="用户名"]');
  const passField = page.locator('input[placeholder="登录密码"]');

  await userField.fill(username);
  await passField.fill(password);

  await page.getByRole('button', { name: '登录' }).click();
}

/**
 * Log in as the default admin user and navigate to the dashboard.
 * Generates a JWT token directly — no API call needed.
 */
export async function loginAsAdmin(page: Page): Promise<void> {
  const token = generateToken(1);

  await page.context().addCookies([{
    name: 'Authorization',
    value: `Bearer ${token}`,
    domain: 'localhost',
    path: '/',
  }]);

  await page.goto('');

  // Ensure the layout shell has rendered (sidebar menu)
  await expect(page.locator('.el-menu')).toBeVisible({ timeout: 10_000 });

  // Wait for the page to stabilize after initial data loading
  await page.waitForTimeout(500);
}

/**
 * Log out via the header logout icon.
 */
export async function logout(page: Page): Promise<void> {
  const logoutBtn = page.locator('.logout[title="退出登录"]');
  await logoutBtn.click();

  await page.waitForURL('**/login', { timeout: 10_000 });
}
