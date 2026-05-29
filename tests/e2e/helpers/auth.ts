import { Page, expect } from '@playwright/test';

/** Default admin credentials – override via env vars for non-default setups. */
const ADMIN_USERNAME = process.env.CLOUDSX_ADMIN_USER || 'admin';
const ADMIN_PASSWORD = process.env.CLOUDSX_ADMIN_PASS || 'admin123';

/**
 * Navigate to the login page and authenticate with the given credentials.
 *
 * CloudSX login posts to /api/user/account with { username, password }.
 * On success the server returns a JWT token that the frontend stores in a
 * cookie named "Authorization". The Vue router then navigates to "/".
 */
export async function login(
  page: Page,
  username: string,
  password: string,
): Promise<void> {
  await page.goto('/login');

  // Wait for the login form to render (Element Plus el-input)
  const usernameInput = page.locator('.el-form-item').filter({ hasText: '' }).locator('input').first();
  const passwordInput = page.locator('input[type="password"]');

  // Fallback: use placeholder text the actual template uses
  const userField = page.locator('input[placeholder="用户名"]');
  const passField = page.locator('input[placeholder="登录密码"]');

  await userField.fill(username);
  await passField.fill(password);

  // Click the login button (button text is "登录")
  await page.getByRole('button', { name: '登录' }).click();
}

/**
 * Log in as the default admin user and wait until the dashboard loads.
 * Returns the page reference so callers can chain further assertions.
 */
export async function loginAsAdmin(page: Page): Promise<void> {
  await login(page, ADMIN_USERNAME, ADMIN_PASSWORD);

  // Wait for redirect to the dashboard (the Layout view renders)
  await page.waitForURL((url) => {
    const path = url.pathname.replace(/\/+$/, '');
    return path === '' || path === '/';
  }, { timeout: 15_000 });

  // Ensure the layout shell has rendered (sidebar menu)
  await expect(page.locator('.el-menu')).toBeVisible({ timeout: 10_000 });
}

/**
 * Log out via the header logout icon.
 */
export async function logout(page: Page): Promise<void> {
  // The logout icon has title="退出登录"
  const logoutBtn = page.locator('.logout[title="退出登录"]');
  await logoutBtn.click();

  // Should redirect back to /login
  await page.waitForURL('**/login', { timeout: 10_000 });
}
