// The GM's hazards, loot, and trade (FE_S28_07, frontend/src/app/gm-world/gm-world.md): a hazard
// triggered with typed rolls, a table rolled and valued, and a bartered price, as the core returns them.
import { expect, test } from '@playwright/test';

for (const width of [1280, 375]) {
  test(`a hazard, a loot table, and a bartered price at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/#/play/gm_world');

    const hazards = page.getByRole('region', { name: 'Hazards' });
    await hazards.getByLabel('search').fill('dart');
    await hazards.getByRole('button', { name: 'Dart Trap' }).click();
    await hazards.getByRole('combobox', { name: 'operation' }).selectOption('trigger');
    await hazards.getByLabel('actor skill').fill('evasion');
    await hazards.getByLabel('skill value').fill('30');
    await hazards.getByLabel('d100').fill('50');
    await hazards.getByLabel('damage roll').fill('3');
    await hazards.getByRole('button', { name: 'Resolve it' }).click();
    await expect(hazards.locator('[data-answer]')).toContainText('core:effect/poison');

    const loot = page.getByRole('region', { name: 'Loot' });
    await loot.getByRole('button', { name: "Bandit's purse" }).click();
    await loot.getByLabel('rolls').fill('10');
    await loot.getByRole('button', { name: 'Resolve it' }).click();
    await expect(loot.getByRole('row', { name: /^value_cp/ }).getByRole('cell')).toHaveText('30');

    const trade = page.getByRole('region', { name: 'Trade' });
    await trade.getByLabel('quantity').fill('2');
    await trade.getByRole('combobox', { name: 'unit' }).selectOption('gold');
    await trade.getByLabel('barter skill').fill('60');
    await trade.getByLabel('barter d100').fill('20');
    await trade.getByRole('button', { name: 'Resolve it' }).click();
    await expect(trade.getByRole('row', { name: /^price_cp/ })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  });
}
