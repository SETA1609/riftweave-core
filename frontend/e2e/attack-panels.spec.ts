// The attack panels (FE_S28_05, frontend/src/app/attack-panels/attack-panels.md): a full attack with
// a roll per strike, recovered rounds, and an action list over its budget.
import { expect, test } from '@playwright/test';

for (const width of [1280, 375]) {
  test(`a full attack, recovered arrows, and an over-budget turn at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/#/play/attack');
    const sequence = page.getByRole('region', { name: 'Attack sequence' });
    await sequence.getByRole('combobox', { name: 'action' }).selectOption('full_attack');
    // Two light weapons: one weapon and no perk would make a full attack a single strike.
    await sequence.getByRole('combobox', { name: 'off hand' }).selectOption('light_weapon');
    for (let strike = 1; strike < 4; strike++) await sequence.getByRole('button', { name: 'Add a strike roll' }).click();
    for (let strike = 1; strike <= 4; strike++) await sequence.getByLabel(`strike d100 ${strike}`).fill(String(20 + strike));
    await sequence.getByRole('button', { name: 'Run the sequence' }).click();
    await expect(sequence.locator('[data-strike]').nth(1)).toBeVisible();
    await expect(sequence.locator('[data-spent]')).toContainText('6');

    const ammunition = page.getByRole('region', { name: 'Ammunition' });
    await ammunition.getByLabel('fired arrow').fill('7');
    await ammunition.getByRole('button', { name: 'Recover ammunition' }).click();
    await expect(ammunition.getByRole('row', { name: /^arrow/ }).getByRole('cell')).toHaveText('3');

    const budget = page.getByRole('region', { name: 'AP budget' });
    for (let turn = 0; turn < 3; turn++) await budget.getByRole('button', { name: 'Add action' }).click();
    await budget.getByRole('button', { name: 'Price the actions' }).click();
    await expect(budget.getByRole('row', { name: /^cost/ }).getByRole('cell')).toHaveText('9');
    await expect(budget.getByRole('row', { name: /^pool/ }).getByRole('cell')).toHaveText('3');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  });
}
