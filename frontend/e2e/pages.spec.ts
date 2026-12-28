// The published site (APP-15, docs/backend/frontend.md#github-pages): the Pages build under its base
// path, with no server. It shows its rules version, plays with the core in the page, and after one
// visit works offline through the service worker.
import { expect, test } from '@playwright/test';

test('the Pages build plays with no server and shows its rules version', async ({ page }) => {
  await page.goto('./#/play/skill_resolution');
  await expect(page.locator('footer')).toHaveText(/^Rules \S+$/);
  await page.getByLabel('value', { exact: true }).fill('50');
  await page.getByRole('button', { name: 'Roll d100' }).click();
  await expect(page.locator('[data-tag]')).toHaveText(/^\S+/);
});

test('after one visit the Pages build works offline', async ({ page, context }) => {
  await page.goto('./#/play/skill_resolution');
  await expect(page.getByRole('button', { name: 'Roll d100' })).toBeVisible();
  // Wait until the service worker controls the page and has cached the app and the core.
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
    for (let attempt = 0; attempt < 100; attempt++) {
      const names = await caches.keys();
      const cached = await Promise.all(names.map(async (name) => (await (await caches.open(name)).keys()).map((key) => key.url)));
      if (cached.flat().some((url) => url.endsWith('riftweave.wasm'))) {
        return;
      }
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
    throw new Error('the core was never cached');
  });
  await context.setOffline(true);
  await page.reload();
  await page.getByLabel('value', { exact: true }).fill('50');
  await page.getByRole('button', { name: 'Roll d100' }).click();
  await expect(page.locator('[data-tag]')).toHaveText(/^\S+/);
  await context.setOffline(false);
});

test('the Pages build has no dev console (APP-48)', async ({ page }) => {
  await page.goto('./#/play/skill_resolution');
  await expect(page.getByRole('button', { name: 'Roll d100' })).toBeVisible();
  expect(await page.evaluate(() => 'rw' in globalThis)).toBe(false);
});

test('offline, the Pages build still draws its own fonts (FE_S22_02)', async ({ page, context }) => {
  await page.goto('./#/');
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
    for (let attempt = 0; attempt < 100; attempt++) {
      const names = await caches.keys();
      const cached = await Promise.all(names.map(async (name) => (await (await caches.open(name)).keys()).map((key) => key.url)));
      // The app and the core, and the five faces the build bundles: Space Grotesk 600 and 700, JetBrains Mono 400, 600, and 700.
      const urls = cached.flat();
      if (urls.some((url) => url.endsWith('riftweave.wasm')) && urls.filter((url) => url.endsWith('.woff2')).length >= 5) return;
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
    throw new Error('the fonts were never cached');
  });
  await context.setOffline(true);
  await page.reload();
  await expect(page.getByRole('heading', { name: 'Riftweave' })).toBeVisible();
  await page.waitForFunction(() => document.fonts.size >= 5);
  expect(await page.evaluate(async () => [...(await document.fonts.load('16px "JetBrains Mono"', 'A')), ...(await document.fonts.load('600 24px "Space Grotesk"', 'A'))].map((face) => face.status))).toEqual(['loaded', 'loaded']);
  await context.setOffline(false);
});
