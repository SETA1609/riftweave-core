// Helpers the specs share. Elements are found by label and role, so a restyle does not break a spec.
import { expect, type Locator, type Page } from '@playwright/test';

/**
 * The value of one named entry of a record: a number shows as a stat tile (rw-stat-tile), the rest as
 * a row of a table (rw-key-value-list), as rw-record prints them (FE_S25_09).
 */
export function entry(scope: Locator, key: string): Locator {
  const label = new RegExp(`^${key}$`);
  const tile = scope.locator('rw-stat-tile').filter({ has: scope.page().locator('.label', { hasText: label }) }).locator('.value');
  const row = scope.getByRole('row', { name: new RegExp(`^${key}\\b`) }).getByRole('cell');
  return tile.or(row);
}

/** The same, in the region of a card. */
export function inCard(page: Page, card: string, key: string): Locator {
  return entry(page.getByRole('region', { name: card }), key);
}

/**
 * A character made through the creation flow and played (FE_S25_05), at 1280px wide where the rail
 * groups the steps, then the size the page had.
 */
export async function createCharacter(page: Page): Promise<void> {
  const size = page.viewportSize();
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/#/play/character_creation');
  const next = page.getByRole('button', { name: 'Next', exact: true });
  await page.getByRole('textbox', { name: 'name' }).fill('Brunna');
  await page.getByRole('button', { name: /^Female/ }).click();
  await next.click();
  await page.getByRole('button', { name: /^Hill Dwarf/ }).click();
  await page.getByRole('button', { name: /^Scout/ }).click();
  await next.click();
  await page.getByRole('button', { name: /^Small Frame/ }).click();
  for (const [ability, count] of [['str', 2], ['per', 1], ['end', 2], ['agi', 3], ['lck', 2]] as const) {
    for (let spent = 0; spent < count; spent++) await page.getByRole('button', { name: `${ability} +`, exact: true }).click();
  }
  for (const skill of ['Survival', 'Stealth', 'Bows']) await page.getByRole('button', { name: new RegExp(`^${skill}`) }).click();
  await next.click();
  await next.click();
  await page.getByRole('button', { name: 'Finish', exact: true }).click();
  await page.getByRole('button', { name: 'Play as this character' }).click();
  await expect(page.locator('[data-pool="hp"] .figures')).toContainText(/\d+ \/ \d+/);
  if (size) await page.setViewportSize(size);
}

/** A character imported and picked, for a play page that needs one (FE_S25_18). */
export async function pickCharacter(page: Page): Promise<void> {
  await page.goto('/#/characters');
  await page.locator('.drop input[type=file]').setInputFiles('../ruleset/tests/fixtures/files/character-synced.riftweave.json');
  await expect(page.locator('rw-entity-card')).toHaveCount(1);
  await page.goto('/#/play/pick_character');
  await page.getByRole('button', { name: 'Play as Mira Vell' }).click();
  await expect(page).toHaveURL(/#\/play\/character$/);
}

export { expect };
