import { test, expect } from '@playwright/test';
import { login, loginAsAdmin, logout } from './helpers/auth';

test.describe('Authentication', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/login');
  });

  test('login page loads with username and password form', async ({ page }) => {
    // Page title should contain "管理员登录"
    await expect(page.locator('.title')).toHaveText('管理员登录');

    // Username input with placeholder "用户名"
    const usernameInput = page.locator('input[placeholder="用户名"]');
    await expect(usernameInput).toBeVisible();

    // Password input with placeholder "登录密码"
    const passwordInput = page.locator('input[placeholder="登录密码"]');
    await expect(passwordInput).toBeVisible();

    // Login button
    const loginButton = page.getByRole('button', { name: '登录' });
    await expect(loginButton).toBeVisible();
  });

  test('empty username shows validation error', async ({ page }) => {
    // Fill only password, then blur username to trigger validation
    await page.locator('input[placeholder="登录密码"]').fill('somepassword');

    // Click password field then click outside to trigger blur on username
    await page.locator('input[placeholder="用户名"]').click();
    await page.locator('input[placeholder="登录密码"]').click();

    // The Element Plus validation message "请输入用户名" should appear
    await expect(page.getByText('请输入用户名')).toBeVisible({ timeout: 5_000 });
  });

  test('empty password shows validation error', async ({ page }) => {
    // Fill username, then blur password to trigger validation
    await page.locator('input[placeholder="用户名"]').fill('admin');

    // Click username field then click outside to trigger blur on password
    await page.locator('input[placeholder="登录密码"]').click();
    await page.locator('input[placeholder="用户名"]').click();

    // The Element Plus validation message "请输入登录密码" should appear
    await expect(page.getByText('请输入登录密码')).toBeVisible({ timeout: 5_000 });
  });

  test('correct credentials redirect to dashboard', async ({ page }) => {
    const username = process.env.CLOUDSX_ADMIN_USER || 'admin';
    const password = process.env.CLOUDSX_ADMIN_PASS || 'admin123';

    await login(page, username, password);

    // Should redirect away from /login to the dashboard
    await page.waitForURL((url) => {
      const path = url.pathname.replace(/\/+$/, '');
      return path === '' || path === '/';
    }, { timeout: 15_000 });

    // Dashboard should have the "概览" (Overview) card header
    await expect(page.getByText('概览')).toBeVisible({ timeout: 10_000 });
  });

  test('wrong credentials show error message', async ({ page }) => {
    await login(page, 'wronguser', 'wrongpass');

    // The API returns an error that ElMessage displays
    // Wait for an error message to appear
    await expect(page.locator('.el-message--error')).toBeVisible({ timeout: 10_000 });
  });

  test('logout returns to login page', async ({ page }) => {
    await loginAsAdmin(page);

    await logout(page);

    // Should be back on login page
    await expect(page.locator('.title')).toHaveText('管理员登录', { timeout: 10_000 });
  });
});
