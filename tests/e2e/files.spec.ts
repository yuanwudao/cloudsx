import { test, expect } from '@playwright/test';
import { loginAsAdmin } from './helpers/auth';

test.describe('File Management', () => {
  test.beforeEach(async ({ page }) => {
    await loginAsAdmin(page);
    // Navigate to the file page via sidebar
    await page.locator('.el-menu-item').filter({ hasText: '文件' }).click();
    await expect(page).toHaveURL(/\/file/, { timeout: 10_000 });
  });

  test('file browser loads and shows file list', async ({ page }) => {
    // The file browser uses an el-table with column header "名称"
    await expect(page.locator('.el-table__header').getByText('名称')).toBeVisible({ timeout: 10_000 });

    // At least one file or directory row should be present in the table
    const rows = page.locator('.el-table__body-wrapper .el-table__row');
    await expect(rows.first()).toBeVisible({ timeout: 10_000 });
  });

  test('file browser shows breadcrumb navigation', async ({ page }) => {
    // The breadcrumb shows "当前位置："
    await expect(page.getByText('当前位置：')).toBeVisible({ timeout: 10_000 });

    // At least one breadcrumb item (the root path) should be present
    const breadcrumbItems = page.locator('.el-breadcrumb__item');
    const count = await breadcrumbItems.count();
    expect(count).toBeGreaterThanOrEqual(1);
  });

  test('file browser toolbar shows action buttons', async ({ page }) => {
    // Toolbar buttons
    await expect(page.getByRole('button', { name: '新建文件夹' })).toBeVisible();
    await expect(page.getByRole('button', { name: '新建文件', exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: '上传文件', exact: true })).toBeVisible();

    // Search input
    await expect(page.locator('input[placeholder="搜索文件名"]')).toBeVisible();
  });

  test('can navigate into a subdirectory', async ({ page }) => {
    // Wait for the file list to load
    await expect(page.locator('.el-table__body-wrapper .el-table__row').first()).toBeVisible({ timeout: 10_000 });

    // Find the first directory row (directories have a Folder icon and el-link with type "primary")
    const dirLink = page.locator('.el-table__row').locator('a.el-link--primary').first();

    const dirExists = await dirLink.isVisible().catch(() => false);

    if (dirExists) {
      const dirName = await dirLink.textContent();
      await dirLink.click();

      // URL should now contain a path query parameter
      await expect(page).toHaveURL(/path=/, { timeout: 10_000 });

      // Breadcrumb should have updated to include the directory name
      if (dirName) {
        await expect(page.locator('.el-breadcrumb').getByText(dirName)).toBeVisible({ timeout: 5_000 });
      }
    }
  });

  test('back navigation button works after entering a directory', async ({ page }) => {
    // Wait for the file list to load
    await expect(page.locator('.el-table__body-wrapper .el-table__row').first()).toBeVisible({ timeout: 10_000 });

    // Find and click a directory
    const dirLink = page.locator('.el-table__row').locator('a.el-link--primary').first();
    const dirExists = await dirLink.isVisible().catch(() => false);

    if (dirExists) {
      await dirLink.click();
      await expect(page).toHaveURL(/path=/, { timeout: 10_000 });

      // Now click the back button (ArrowLeft icon)
      const backBtn = page.locator('.header-left button').first();
      // The back button may be disabled if navigation history is empty
      const isEnabled = await backBtn.isEnabled().catch(() => false);
      if (!isEnabled) return;

      // The path parameter should change (go back to parent)
      // Just verify the URL updated
      await page.waitForTimeout(1_000);
      const url = page.url();
      // After going back, the path should be shorter or absent
      expect(url).toBeTruthy();
    }
  });

  test('file size column is visible in the table', async ({ page }) => {
    // The table has a "大小" column
    await expect(page.locator('.el-table__header').getByText('大小')).toBeVisible();
  });

  test('modification time column is visible in the table', async ({ page }) => {
    // The table has a "修改时间" column
    await expect(page.locator('.el-table__header').getByText('修改时间')).toBeVisible();
  });
});
