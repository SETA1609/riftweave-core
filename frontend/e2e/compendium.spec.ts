// The compendium offline (FE_S08_11): with the WebAssembly core and no network, filter the weapons
// by skill, open one, and walk a perk's prerequisite to that perk.
import { expect, test } from '@playwright/test';

test('the compendium works offline: weapons filter by skill, a row opens, and a prerequisite links to its perk (FE_S08_11)', async ({ page, context }, testInfo) => {
  test.skip(testInfo.project.name !== 'chromium-wasm', 'offline needs the core in the browser');
  await page.goto('/#/play');
  await expect(page.getByRole('link', { name: 'Compendium' })).toBeVisible();
  await context.setOffline(true);

  await page.getByRole('link', { name: 'Compendium' }).click();
  await expect(page.getByRole('tab', { name: /Weapons/ })).toHaveAttribute('aria-selected', 'true');
  await page.locator('[data-filter="weapon.skill"]').selectOption({ label: 'bows' });
  const rows = page.locator('rw-data-table tbody tr');
  await expect(rows.first()).toContainText('bows');
  for (const text of await rows.allTextContents()) expect(text).toContain('bows');
  await rows.first().click();
  await expect(page.locator('[data-entry] h3')).toBeVisible();
  expect(page.url()).toContain('collection=weapons');

  await page.getByRole('tab', { name: /Perks and traits/ }).click();
  await page.locator('[data-filter="text"]').fill('Hooking Blows');
  await page.locator('rw-data-table tbody tr').first().click();
  await page.locator('[data-entry] a[data-ref="core:feature/low_sweep"]').click();
  await expect(page.locator('[data-entry] h3')).toContainText('Low Sweep');
});
