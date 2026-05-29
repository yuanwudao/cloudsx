import { test, expect } from '@playwright/test';
import { loginAsAdmin } from './helpers/auth';

test.describe('Dashboard / Overview', () => {
  test.beforeEach(async ({ page }) => {
    await loginAsAdmin(page);
  });

  test('dashboard shows overview statistics', async ({ page }) => {
    // The Home view has a card with header "概览"
    await expect(page.getByText('概览').first()).toBeVisible();

    // Stat labels from the dashboard
    const statLabels = ['网站', 'FTP', '数据库', '计划任务', '已安装应用', '运行中容器'];
    for (const label of statLabels) {
      await expect(page.locator('.name').filter({ hasText: label })).toBeVisible({ timeout: 5_000 });
    }
  });

  test('dashboard shows system status card', async ({ page }) => {
    // The Home view has a card with header "状态"
    await expect(page.getByText('状态').first()).toBeVisible({ timeout: 10_000 });
  });

  test('dashboard shows system information', async ({ page }) => {
    // The right sidebar shows "系统信息" with fields like hostname, kernel, etc.
    await expect(page.getByText('系统信息')).toBeVisible({ timeout: 10_000 });

    // Check for at least one system info field
    await expect(page.getByText('主机名称')).toBeVisible();
    await expect(page.getByText('内核版本')).toBeVisible();
  });

  test('sidebar navigation menu items are clickable', async ({ page }) => {
    // The sidebar uses el-menu with el-menu-item elements
    // Each menu item has index set to its route path

    // Click the "监控" menu item
    await page.locator('.el-menu-item').filter({ hasText: '监控' }).click();
    await expect(page).toHaveURL(/\/monitor/, { timeout: 10_000 });
    await expect(page.getByText('CPU监控')).toBeVisible({ timeout: 10_000 });

    // Navigate to "文件"
    await page.locator('.el-menu-item').filter({ hasText: '文件' }).click();
    await expect(page).toHaveURL(/\/file/, { timeout: 10_000 });

    // Navigate back to overview via "概览"
    await page.locator('.el-menu-item').filter({ hasText: '概览' }).click();
    await expect(page).toHaveURL(/\/$/, { timeout: 10_000 });
  });

  test('sidebar collapse toggle works', async ({ page }) => {
    // The collapse/expand icon button
    const collapseBtn = page.locator('.side-button').first();
    await expect(collapseBtn).toBeVisible();

    // Click to collapse
    await collapseBtn.click();

    // When collapsed, the menu width should shrink
    const aside = page.locator('.side');
    await expect(aside).toHaveCSS('width', '64px');

    // Click the expand icon that appears when collapsed
    const expandBtn = page.locator('.side-button');
    await expandBtn.click();

    // Should expand back
    await expect(aside).toHaveCSS('width', '217px');
  });
});
