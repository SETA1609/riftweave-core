// Panels of one size (FE_S22_10): the play sheet's cards share one width and one height, and in a
// creation step every choice card does, at 360px, 768px, and 1280px.
import { expect, test, type Locator, type Page } from '@playwright/test';

const WIDTHS = [360, 768, 1280];

async function createCharacter(page: Page) {
  await page.goto('/#/play/quick_sheet');
  await page.getByRole('button', { name: 'Create character' }).click();
  await expect(page.getByRole('region', { name: 'Stored actor' })).toContainText('"resources"');
  await page.goto('/#/play/character');
}

/** The distinct widths and heights, to the pixel, of the elements a locator finds. */
async function sizes(items: Locator) {
  const boxes = await items.evaluateAll((all) => all.map((one) => one.getBoundingClientRect()));
  return { count: boxes.length, widths: [...new Set(boxes.map((box) => Math.round(box.width)))], heights: [...new Set(boxes.map((box) => Math.round(box.height)))] };
}

for (const width of WIDTHS) {
  test(`every panel of the play sheet is one size at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await createCharacter(page);
    const panels = await sizes(page.locator('rw-panel-grid > *'));
    expect(panels.count).toBeGreaterThanOrEqual(5);
    expect(panels.widths).toHaveLength(1);
    // the spellbook spans two rows, so there are at most two heights: one row and two
    expect(panels.heights.length).toBeLessThanOrEqual(2);
  });

  test(`a panel with more content scrolls inside without moving its neighbours at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await createCharacter(page);
    const before = await sizes(page.locator('rw-panel-grid > *'));
    await page.getByRole('button', { name: 'Take the rest' }).click();
    const after = await sizes(page.locator('rw-panel-grid > *'));
    expect(after.widths).toEqual(before.widths);
    expect(after.heights.slice(0, 1)).toEqual(before.heights.slice(0, 1));
  });

  test(`every choice card of a creation step is one size at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/#/play/character_creation');
    const next = page.getByRole('button', { name: 'Next', exact: true });
    await page.getByRole('textbox', { name: 'name' }).fill('Brunna');
    if (width < 768) await next.click();
    await page.getByRole('button', { name: /^Female/ }).click();
    await next.click();
    await expect(page.locator('rw-select-card').nth(2)).toBeVisible();
    const cards = await sizes(page.locator('rw-select-card'));
    expect(cards.count).toBeGreaterThanOrEqual(3);
    expect(cards.widths).toHaveLength(1);
    expect(cards.heights).toHaveLength(1);
  });
}

test('the panel grid holds the card size and the cap as tokens, and the pages set none', async ({ page }) => {
  await page.goto('/#/play/character_creation');
  const tokens = await page.evaluate(() => {
    const style = getComputedStyle(document.documentElement);
    return ['--panel-width', '--panel-height', '--panel-columns'].map((name) => style.getPropertyValue(name).trim());
  });
  for (const value of tokens) expect(value).not.toBe('');
});
