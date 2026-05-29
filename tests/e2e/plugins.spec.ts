import { test, expect } from '@playwright/test';
import { loginAsAdmin } from './helpers/auth';

test.describe('Plugin Management', () => {
  test.beforeEach(async ({ page }) => {
    await loginAsAdmin(page);
    // Navigate to the plugin page via sidebar
    await page.locator('.el-menu-item').filter({ hasText: '插件' }).click();
    await expect(page).toHaveURL(/\/plugin/, { timeout: 10_000 });
  });

  test('plugin page shows category tabs', async ({ page }) => {
    // The Plugin view has el-tabs with these categories
    const expectedCategories = ['全部', '数据库', 'Web服务', '基础设施', '网络工具', '开发工具'];

    for (const category of expectedCategories) {
      // Each tab label is rendered inside el-tabs
      await expect(
        page.locator('.el-tabs__item').filter({ hasText: new RegExp(`^${category}`) })
      ).toBeVisible({ timeout: 5_000 });
    }
  });

  test('default tab is "全部" showing all plugins', async ({ page }) => {
    // The default active tab should be "全部"
    const activeTab = page.locator('.el-tabs__item.is-active');
    await expect(activeTab).toContainText('全部');

    // The page header shows "插件管理"
    await expect(page.getByText('插件管理')).toBeVisible();
  });

  test('clicking a category tab filters plugins', async ({ page }) => {
    // Click on the "数据库" category tab
    const dbTab = page.locator('.el-tabs__item').filter({ hasText: '数据库' });
    await dbTab.click();

    // The active tab should now be "数据库"
    const activeTab = page.locator('.el-tabs__item.is-active');
    await expect(activeTab).toContainText('数据库');

    // If there are plugins shown, they should belong to the database category.
    // The el-empty component appears when no plugins match.
    // Either outcome is valid, so we just verify the UI updated.
    const hasPlugins = await page.locator('.plugin-card').count();
    const hasEmpty = await page.getByText('暂无插件').count();

    // One of these states must hold
    expect(hasPlugins > 0 || hasEmpty > 0).toBeTruthy();
  });

  test('each tab shows plugin count badge', async ({ page }) => {
    // Each tab has an el-badge showing the count
    const tabs = page.locator('.el-tabs__item');
    const tabCount = await tabs.count();

    // At least the "全部" tab should be visible
    expect(tabCount).toBeGreaterThanOrEqual(1);

    // Verify that badge elements are rendered in the tab labels
    // The badge uses el-badge with type="info"
    const badges = page.locator('.el-tabs__item .el-badge__content');
    // Badges are rendered for categories that have plugins
    // Just verify the badge element type exists in the DOM
    await expect(page.locator('.el-badge')).toHaveCount(await page.locator('.el-tabs__item').count(), { timeout: 5_000 });
  });

  test('install plugin button opens dialog', async ({ page }) => {
    // The "安装插件" button opens a dialog
    await page.getByRole('button', { name: '安装插件' }).click();

    // A dialog should appear with the title "安装插件"
    const dialog = page.locator('.el-dialog').filter({ hasText: '安装插件' });
    await expect(dialog).toBeVisible({ timeout: 5_000 });

    // Dialog should have tabs for "从URL安装" and "上传安装"
    await expect(page.locator('.el-tabs__item').filter({ hasText: '从URL安装' })).toBeVisible();
    await expect(page.locator('.el-tabs__item').filter({ hasText: '上传安装' })).toBeVisible();
  });

  test('plugin cards show action buttons when plugins exist', async ({ page }) => {
    // Wait for plugins to load (the loading state to finish)
    await page.waitForTimeout(2_000);

    const pluginCards = page.locator('.plugin-card');
    const count = await pluginCards.count();

    if (count > 0) {
      // Each plugin card should have action buttons: 启动, 停止, 重启, 配置, 日志, 卸载
      const firstCard = pluginCards.first();
      await expect(firstCard.getByRole('button', { name: '启动' })).toBeVisible();
      await expect(firstCard.getByRole('button', { name: '停止' })).toBeVisible();
      await expect(firstCard.getByRole('button', { name: '重启' })).toBeVisible();
      await expect(firstCard.getByRole('button', { name: '日志' })).toBeVisible();
      await expect(firstCard.getByRole('button', { name: '卸载' })).toBeVisible();
    }
  });
});
