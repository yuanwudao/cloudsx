import { test, expect } from '@playwright/test';
import { loginAsAdmin } from './helpers/auth';

test.describe('Monitor Page', () => {
  test.beforeEach(async ({ page }) => {
    await loginAsAdmin(page);
    // Navigate to the monitor page via sidebar
    await page.locator('.el-menu-item').filter({ hasText: '监控' }).click();
    await expect(page).toHaveURL(/\/monitor/, { timeout: 10_000 });
  });

  test('monitor page loads with CPU monitoring section', async ({ page }) => {
    // The monitor page has section titles like "CPU监控"
    await expect(page.getByText('CPU监控', { exact: false })).toBeVisible({ timeout: 15_000 });
  });

  test('monitor page shows memory monitoring section', async ({ page }) => {
    await expect(page.getByText('内存监控')).toBeVisible({ timeout: 15_000 });
  });

  test('monitor page shows disk monitoring section', async ({ page }) => {
    await expect(page.getByText('磁盘监控')).toBeVisible({ timeout: 15_000 });
  });

  test('monitor page shows network monitoring section', async ({ page }) => {
    await expect(page.getByText('网络监控', { exact: false })).toBeVisible({ timeout: 15_000 });
  });

  test('monitor page shows system information descriptions', async ({ page }) => {
    // The el-descriptions component shows system info
    await expect(page.getByText('主机名')).toBeVisible({ timeout: 15_000 });
    await expect(page.getByText('系统')).toBeVisible();
    await expect(page.getByText('内核')).toBeVisible();
    await expect(page.getByText('架构')).toBeVisible();
  });

  test('monitor page renders ECharts charts', async ({ page }) => {
    // ECharts renders into div elements with a specific container
    // The charts are rendered by the ECharts component
    // Wait for data to load and charts to appear
    await page.waitForTimeout(3_000);

    // ECharts creates canvas elements inside the chart containers
    const charts = page.locator('canvas');
    const chartCount = await charts.count();
    // There should be multiple charts (CPU, memory, disk, network, etc.)
    expect(chartCount).toBeGreaterThan(0);
  });

  test('monitor page has query and auto-refresh controls', async ({ page }) => {
    // The header toolbar has a "查询" button
    await expect(page.getByRole('button', { name: '查询' })).toBeVisible();

    // Auto-refresh toggle button
    const refreshBtn = page.getByRole('button', { name: /自动刷新中|已暂停/ });
    await expect(refreshBtn).toBeVisible();

    // Export CSV button
    await expect(page.getByRole('button', { name: '导出CSV' })).toBeVisible();

    // Alert settings button
    await expect(page.getByRole('button', { name: '告警设置' })).toBeVisible();
  });

  test('alert settings dialog opens and closes', async ({ page }) => {
    await page.getByRole('button', { name: '告警设置' }).click();

    const dialog = page.locator('.el-dialog').filter({ hasText: '告警设置' });
    await expect(dialog).toBeVisible({ timeout: 5_000 });

    // Should show threshold configuration fields
    await expect(page.getByText('CPU 阈值 (%)')).toBeVisible();
    await expect(page.getByText('内存阈值 (%)')).toBeVisible();
    await expect(page.getByText('磁盘阈值 (%)')).toBeVisible();

    // Close the dialog
    await dialog.getByRole('button', { name: '取消' }).click();
    await expect(dialog).not.toBeVisible({ timeout: 3_000 });
  });

  test('top processes table is visible', async ({ page }) => {
    // The page shows a "Top进程" section with a table
    await expect(page.getByText('Top进程')).toBeVisible({ timeout: 15_000 });

    // The table has columns PID, 名称, CPU%, 内存%
    await expect(page.locator('.el-table__header').getByText('PID')).toBeVisible();
    await expect(page.locator('.el-table__header').getByText('名称')).toBeVisible();
  });
});
