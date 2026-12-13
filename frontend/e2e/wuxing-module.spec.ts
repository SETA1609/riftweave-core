// The wuxing module's words and screen parts load only when the module is on (FE_S22_11,
// frontend/src/app/modules/wuxing): with it off no phase word, column, filter, or block shows and no
// script holding the phase block is fetched; with it on they show, follow a language switch, and need
// no reload.
import { expect, test, type Page } from '@playwright/test';

const PHASE_BLOCK = 'wuxing.actor_phase'; // a word only the block's own template holds

/** Collects the text of every script the page fetches, so a test can ask whether the phase block was among them. */
function watchScripts(page: Page) {
  const bodies: Promise<string>[] = [];
  page.on('response', (response) => {
    if (response.url().endsWith('.js')) bodies.push(response.text().catch(() => ''));
  });
  return async () => (await Promise.all(bodies)).some((text) => text.includes(PHASE_BLOCK));
}

async function setModule(page: Page, on: boolean) {
  await page.goto('/#/modules');
  const box = page.getByRole('checkbox', { name: /wuxing/ });
  await (on ? box.check() : box.uncheck());
}

for (const width of [1280, 375]) {
  test(`with wuxing off no phase word, column, filter, or block shows and no phase script loads at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const loaded = watchScripts(page);
    await page.goto('/#/play/bestiary');
    await expect(page.locator('tbody tr[data-monster]').first()).toBeVisible();
    await expect(page.getByLabel('phase', { exact: true })).toHaveCount(0);
    await expect(page.getByRole('columnheader', { name: 'phase', exact: true })).toHaveCount(0);
    await page.goto('/#/play/combat_support');
    await expect(page.getByRole('button', { name: 'Phase cycle' })).toHaveCount(0);
    // The item lookup (FE_S22_13): no phase column or filter, and an opened item lists no phase.
    await page.goto('/#/play/items');
    await expect(page.locator('rw-data-table tbody tr').first()).toBeVisible();
    await expect(page.getByRole('columnheader', { name: /phase/i })).toHaveCount(0);
    await expect(page.locator('[data-filter="phase"]')).toHaveCount(0);
    await page.locator('select[data-filter="kind"]').selectOption({ label: 'Materials' });
    await page.locator('rw-data-table tbody tr').first().click();
    await expect(page.locator('[data-entry] h3')).toBeVisible();
    await expect(page.locator('[data-entry] dt').filter({ hasText: /^phase$/ })).toHaveCount(0);
    expect(await loaded()).toBe(false);
  });

  test(`with wuxing on the phase filter, column, and block show, follow the language, and need no reload at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await setModule(page, true);
    await page.goto('/#/play/bestiary');
    await expect(page.getByLabel('phase', { exact: true })).toBeVisible();
    await expect(page.getByRole('columnheader', { name: 'phase', exact: true })).toBeVisible();
    await page.goto('/#/play/items');
    await expect(page.getByRole('columnheader', { name: 'phase', exact: true })).toBeVisible();
    await page.goto('/#/play/bestiary');
    await page.getByRole('button', { name: 'Language' }).click();
    await page.getByRole('menuitemradio', { name: 'Español' }).click();
    await expect(page.getByRole('columnheader', { name: 'fase', exact: true })).toBeVisible();
    await page.getByRole('button', { name: 'Idioma' }).click();
    await page.getByRole('menuitemradio', { name: 'English' }).click();

    // Turning the module off takes the parts away with no reload.
    await setModule(page, false);
    await page.goto('/#/play/bestiary');
    await expect(page.getByLabel('phase', { exact: true })).toHaveCount(0);
  });
}

test('the phase block is fetched only once the module is on', async ({ page }) => {
  const loaded = watchScripts(page);
  await page.goto('/#/play/combat_support');
  await expect(page.getByRole('button', { name: 'Stance', exact: true })).toBeVisible();
  expect(await loaded()).toBe(false);
  await setModule(page, true);
  await page.goto('/#/play/combat_support');
  await page.getByRole('button', { name: 'Phase cycle' }).click();
  await expect(page.getByRole('region', { name: 'Phase cycle' })).toBeVisible();
  expect(await loaded()).toBe(true);
});
