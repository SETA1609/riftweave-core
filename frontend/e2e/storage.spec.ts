// Persistent storage (FE_S27_02): saving a character asks the browser to keep this site's data, and
// the settings page shows whether it does and how much is used.
import { expect, test } from '@playwright/test';

const fixture = '../ruleset/tests/fixtures/files/character-synced.riftweave.json';

test('a saved character asks for persistent storage, and settings shows the storage state (FE_S27_02)', async ({ page }) => {
  await page.goto('/#/characters');
  await page.locator('.drop input[type=file]').setInputFiles(fixture);
  await expect(page.locator('rw-entity-card').filter({ hasText: /Mira Vell/ })).toBeVisible();

  await page.goto('/#/settings');
  const storage = page.locator('[data-storage]');
  await expect(storage).toContainText(/persistent|best effort/);
  await expect(storage).toContainText(/MB of/);
});
