// Stances and party support (FE_S28_06, frontend/src/app/combat-support/combat-support.md): each
// command is run from the page, and the phase block is there only with the wuxing module.
import { expect, test, type Page } from '@playwright/test';

async function run(page: Page, block: string) {
  await page.getByRole('button', { name: block, exact: true }).click();
  const card = page.getByRole('region', { name: block });
  if (block === 'Overwatch') await card.getByRole('button', { name: 'Add event' }).click();
  await card.getByRole('button', { name: 'Resolve it' }).click();
  return card.locator('[data-answer]');
}

for (const width of [1280, 375]) {
  test(`each support command answers, and the phase cycle needs its module, at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/#/play/combat_support');
    await expect(page.getByRole('button', { name: 'Phase cycle' })).toHaveCount(0);
    await expect(await run(page, 'Stance')).toContainText('fencers_measure');
    await expect(await run(page, 'Overwatch')).toContainText('shots');
    await expect(await run(page, 'Order summons')).toContainText('command:field_command');
    await expect(await run(page, 'Sharing')).toContainText('bonus');

    await page.goto('/#/modules');
    await page.getByRole('checkbox', { name: /wuxing/ }).check();
    await page.goto('/#/play/combat_support');
    await expect(await run(page, 'Phase cycle')).toContainText('multiplier');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  });
}
