// The expandable entity card (FE_S08_20, docs/backend/frontend.md): a saved character or a monster in
// its list opens in place to its portrait and stats, one card at a time. A picked image becomes a
// character's portrait, scaled to 256×256 WebP, and survives a reload, an export, and an import.
// A monster's card shows only what the bestiary's view reveals.
import { readFile } from 'node:fs/promises';
import { expect, test, type Page } from '@playwright/test';

const fixture = '../ruleset/tests/fixtures/files/character-synced.riftweave.json';
/** A 2×2 red PNG: any image the browser decodes. */
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAIAAAACCAIAAAD91JpzAAAAEElEQVR4nGP4z8AARAwQCgAf7gP9i18U1AAAAABJRU5ErkJggg==', 'base64');

/** The card of a character or a monster, by its name. */
function card(page: Page, name: string) {
  return page.locator('rw-entity-card').filter({ has: page.getByRole('button', { name, exact: true }) });
}

async function openCharacters(page: Page): Promise<void> {
  await page.goto('/#/');
  await page.getByRole('navigation', { name: 'Riftweave' }).getByRole('link', { name: 'Characters' }).click();
  await expect(page.getByRole('region', { name: 'Characters' })).toBeVisible();
}

test('a saved character opens in place with its stats, and one card is open at a time', async ({ page }) => {
  await openCharacters(page);
  await page.locator('.drop input[type=file]').setInputFiles(fixture);
  const mira = card(page, 'Mira Vell');
  await expect(mira).toContainText('revision 3');
  await mira.getByRole('button', { name: 'Duplicate' }).click();
  const copy = card(page, 'Mira Vell (copy)');
  await expect(copy).toBeVisible();

  // Closed: the name, the level, and the key numbers from the core.
  const toggle = mira.getByRole('button', { name: 'Mira Vell', exact: true });
  await expect(toggle).toHaveAttribute('aria-expanded', 'false');
  await expect(mira.locator('.numbers')).toContainText('HP');
  await expect(mira.locator('.numbers')).toContainText('AP');

  await toggle.click();
  await expect(toggle).toHaveAttribute('aria-expanded', 'true');
  await expect(mira.getByRole('heading', { name: 'Attributes' })).toBeVisible();
  await expect(mira.getByRole('heading', { name: 'Skills' })).toBeVisible();
  await expect(mira.locator('.pools')).toContainText('MP');

  // Opening the copy, with the keyboard, closes the first.
  await copy.getByRole('button', { name: 'Mira Vell (copy)', exact: true }).focus();
  await page.keyboard.press('Enter');
  await expect(copy.getByRole('button', { name: 'Mira Vell (copy)', exact: true })).toHaveAttribute('aria-expanded', 'true');
  await expect(toggle).toHaveAttribute('aria-expanded', 'false');
  await expect(mira.getByRole('heading', { name: 'Attributes' })).toHaveCount(0);
});

test('a picked image becomes the portrait and survives a reload, an export, and an import', async ({ page }) => {
  await openCharacters(page);
  await page.locator('.drop input[type=file]').setInputFiles(fixture);
  const mira = card(page, 'Mira Vell');
  await mira.getByRole('button', { name: 'Mira Vell', exact: true }).click();
  await mira.getByLabel('Set a portrait').setInputFiles({ name: 'mira.png', mimeType: 'image/png', buffer: png });
  await expect(mira).toContainText('revision 4');
  await expect(mira.locator('img.thumb')).toHaveAttribute('src', /^data:image\/webp;base64,/);

  await page.reload();
  await expect(card(page, 'Mira Vell').locator('img.thumb')).toHaveAttribute('src', /^data:image\/webp;base64,/);

  const downloading = page.waitForEvent('download');
  await card(page, 'Mira Vell').getByRole('button', { name: 'Export' }).click();
  const exported = await readFile(await (await downloading).path(), 'utf8');
  const file = JSON.parse(exported);
  expect(file.character.revision).toBe(4);
  expect(file.character.portrait.media_type).toBe('image/webp');
  const image = await page.evaluate(async (data) => {
    const bitmap = await createImageBitmap(await (await fetch(`data:image/webp;base64,${data}`)).blob());
    return [bitmap.width, bitmap.height];
  }, file.character.portrait.data);
  expect(image).toEqual([256, 256]);

  await card(page, 'Mira Vell').getByRole('button', { name: 'Delete' }).click();
  await expect(card(page, 'Mira Vell')).toHaveCount(0);
  await page.locator('.drop input[type=file]').setInputFiles({ name: 'mira.riftweave.json', mimeType: 'application/json', buffer: Buffer.from(exported) });
  await expect(card(page, 'Mira Vell').locator('img.thumb')).toHaveAttribute('src', /^data:image\/webp;base64,/);
});

test('a monster card in the bestiary shows only what the player view reveals', async ({ page }) => {
  await page.goto('/#/play/bestiary');
  const skeleton = card(page, 'Skeleton');
  await page.locator('tbody tr[data-monster]').filter({ hasText: 'Skeleton' }).getByRole('button', { name: 'Skeleton', exact: true }).click();
  await expect(skeleton.getByRole('button', { name: 'Skeleton', exact: true })).toHaveAttribute('aria-expanded', 'true');
  await expect(skeleton.locator('.numbers')).toContainText('HP');
  await expect(skeleton.getByRole('heading', { name: 'Attributes' })).toBeVisible();
  await expect(skeleton.locator('.thumb svg')).toBeVisible();

  // Marked seen, on a player's view with the box on: the name and size only, no numbers.
  await page.locator('tbody tr[data-monster]').filter({ hasText: 'Skeleton' }).getByRole('button', { name: 'Mark seen: Skeleton' }).click();
  await page.getByLabel('view as').selectOption('table');
  await page.getByLabel('Players see only the monsters they know').check();
  await page.locator('tbody tr[data-monster]').filter({ hasText: 'Skeleton' }).getByRole('button', { name: 'Skeleton', exact: true }).click();
  await expect(skeleton.getByRole('button', { name: 'Skeleton', exact: true })).toHaveAttribute('aria-expanded', 'true');
  await expect(skeleton.locator('.numbers')).toHaveCount(0);
  await expect(skeleton.getByRole('heading', { name: 'Attributes' })).toHaveCount(0);
});
