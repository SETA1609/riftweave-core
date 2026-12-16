// The character list in the browser (FE_S07_04): a player imports a character file, exports it for
// the GM, takes the GM's higher revision back, and sees a lower or a diverged one in the page.
import { readFile } from 'node:fs/promises';
import { expect, test, type Page } from '@playwright/test';

const fixture = '../ruleset/tests/fixtures/files/character-synced.riftweave.json';

/** A saved character's card, by its name. */
function character(page: Page, name: RegExp) {
  return page.locator('rw-entity-card').filter({ hasText: name });
}

async function importText(page: Page, name: string, text: string): Promise<void> {
  await page.locator('.drop input[type=file]').setInputFiles({ name, mimeType: 'application/json', buffer: Buffer.from(text) });
}

/** The fixture with its sync fields changed. */
async function edited(change: Record<string, unknown>): Promise<string> {
  const file = JSON.parse(await readFile(fixture, 'utf8'));
  Object.assign(file.character, change);
  return JSON.stringify(file, null, 2) + '\n';
}

test('the character list imports, exports, and follows the sync rule (FE_S07_04)', async ({ page }) => {
  await page.goto('/#/');
  await page.getByRole('navigation', { name: 'Riftweave' }).getByRole('link', { name: 'Characters' }).click();
  await expect(page.getByRole('region', { name: 'Characters' })).toBeVisible();

  await page.locator('.drop input[type=file]').setInputFiles(fixture);
  const row = character(page, /Mira Vell/);
  await expect(row).toContainText('revision 3');

  const downloading = page.waitForEvent('download');
  await row.getByRole('button', { name: 'Export' }).click();
  const file = await downloading;
  expect(file.suggestedFilename()).toBe('mira-vell-5f0c7a52.riftweave.json');
  expect(await readFile(await file.path(), 'utf8')).toBe(await readFile(fixture, 'utf8'));

  await importText(page, 'from-the-gm.riftweave.json', await edited({ revision: 4, changed_by: 'gm' }));
  await expect(character(page, /Mira Vell/)).toContainText('revision 4');

  await importText(page, 'old.riftweave.json', await edited({ revision: 2 }));
  await expect(page.getByText('revision 2 is older than the saved revision 4; nothing changed')).toBeVisible();

  await importText(page, 'other.riftweave.json', await edited({ revision: 4, name: 'Mira the Bold' }));
  await expect(page.getByText('both sides changed revision 4; keep the saved or the incoming one')).toBeVisible();
  await page.getByRole('button', { name: 'Keep the incoming one' }).click();
  await expect(character(page, /Mira the Bold/)).toBeVisible();
});

test('"Open the page" goes to the character, the URL loads it by itself, and an unknown id is not found (FE_S08_21)', async ({ page }) => {
  const id = JSON.parse(await readFile(fixture, 'utf8')).character.id as string;
  await page.goto('/#/characters');
  await page.locator('.drop input[type=file]').setInputFiles(fixture);
  await character(page, /Mira Vell/).getByRole('link', { name: 'Open the page' }).click();
  await expect(page).toHaveURL(new RegExp(`#/characters/${id}$`));
  await expect(page.getByRole('heading', { name: 'Mira Vell', level: 2 })).toBeVisible();
  await expect(page.getByRole('region', { name: 'Sheet' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Play as' })).toBeVisible();

  await page.getByRole('link', { name: 'Back' }).click();
  await expect(page).toHaveURL(/#\/characters$/);

  await page.goto(`/#/characters/${id}`);
  await page.reload();
  await expect(page.getByRole('heading', { name: 'Mira Vell', level: 2 })).toBeVisible();

  await page.goto('/#/characters/00000000-0000-0000-0000-000000000000');
  await expect(page.getByText('Not found')).toBeVisible();
  await page.getByRole('link', { name: 'Back to the list' }).click();
  await expect(page).toHaveURL(/#\/characters$/);
});

/** The fixture as another character: its own id and name, a level, a race, and a background. */
async function asCharacter(id: string, name: string, level: number, race: string, background: string): Promise<string> {
  const file = JSON.parse(await readFile(fixture, 'utf8'));
  Object.assign(file.character, { id, name, revision: 1, changed_by: 'player' });
  Object.assign(file.data, { level, race, background });
  return JSON.stringify(file, null, 2) + '\n';
}

/** The names on the cards, in the order the page shows them; it waits until the page shows exactly these. */
async function shown(page: Page, names: string[]): Promise<void> {
  await expect(page.locator('rw-entity-card button.toggle')).toHaveText(names);
}

test('the roster: three characters, filtered by race and by name, sorted by level, one selected and then deleted (FE_S25_06)', async ({ page }) => {
  await page.goto('/#/characters');
  const people: [string, string, number, string, string][] = [
    ['11111111-1111-4111-8111-111111111111', 'Mira Vell', 3, 'core:race/elf', 'core:background/scholar'],
    ['22222222-2222-4222-8222-222222222222', 'Bran Ironhand', 7, 'core:race/dwarf', 'core:background/smith'],
    ['33333333-3333-4333-8333-333333333333', 'Kaelen', 5, 'core:race/elf', 'core:background/smith'],
  ];
  for (const [id, name, level, race, background] of people) {
    await importText(page, `${name}.riftweave.json`, await asCharacter(id, name, level, race, background));
  }

  await expect(page.locator('rw-entity-card')).toHaveCount(3);
  await expect(character(page, /Mira Vell/)).toContainText('Elf');
  await expect(character(page, /Bran Ironhand/)).toContainText('Dwarf');
  await expect(page.locator('.count')).toContainText('Showing 3 of 3');

  await page.getByLabel('Race').selectOption({ label: 'Elf' });
  await shown(page, ['Kaelen', 'Mira Vell']);
  await page.getByLabel('Race').selectOption({ label: 'Any' });
  await page.getByLabel('Name', { exact: true }).fill('bran');
  await shown(page, ['Bran Ironhand']);
  await page.getByLabel('Name', { exact: true }).fill('');

  await page.getByLabel('Sort by').selectOption({ label: 'Level' });
  await shown(page, ['Bran Ironhand', 'Kaelen', 'Mira Vell']);

  await character(page, /Kaelen/).getByRole('button', { name: 'Select as profile' }).click();
  await expect(character(page, /Kaelen/).locator('.current-mark')).toHaveText('Current character');
  await expect(page.locator('.current-mark')).toHaveCount(1);
  await page.reload();
  await expect(character(page, /Kaelen/).locator('.current-mark')).toBeVisible();

  await character(page, /Kaelen/).getByRole('button', { name: 'Delete', exact: true }).click();
  await expect(character(page, /Kaelen/)).toContainText('Delete Kaelen?');
  await expect(page.locator('rw-entity-card')).toHaveCount(3);
  await character(page, /Kaelen/).getByRole('button', { name: 'Yes, delete' }).click();
  await expect(page.locator('rw-entity-card')).toHaveCount(2);
  await expect(page.locator('.current-mark')).toHaveCount(0);
  await page.reload();
  await expect(page.locator('rw-entity-card')).toHaveCount(2);
  await expect(page.locator('.current-mark')).toHaveCount(0);
});

test('with no saved character the roster offers the creation flow (FE_S25_06)', async ({ page }) => {
  await page.goto('/#/characters');
  await expect(page.locator('rw-entity-card')).toHaveCount(0);
  await page.getByRole('link', { name: 'New character' }).click();
  await expect(page).toHaveURL(/#\/play\/character_creation$/);
});

// A character file whose sync block is wrong is refused with words that name the field, before
// anything is stored (FE_S07_10, review finding R-001): the list stays as it was, and the page does
// not blame the browser's storage.
test('a character file with a bad sync block is refused, naming the field (FE_S07_10)', async ({ page }) => {
  await page.goto('/#/');
  await page.getByRole('navigation', { name: 'Riftweave' }).getByRole('link', { name: 'Characters' }).click();
  await page.locator('.drop input[type=file]').setInputFiles(fixture);
  await expect(character(page, /Mira Vell/)).toContainText('revision 3');
  const cards = page.locator('rw-entity-card');
  await expect(cards).toHaveCount(1);
  const storageBanner = page.getByText(/does not keep data for Riftweave here/);

  const bad: Array<[string, (file: { character: Record<string, unknown> }) => void, string]> = [
    ['no-id.riftweave.json', (file) => { delete file.character['id']; }, 'id "" is not a lowercase UUID'],
    ['text-revision.riftweave.json', (file) => { file.character['revision'] = 'three'; }, 'revision "three" is not a whole number'],
    ['big-portrait.riftweave.json', (file) => { file.character['portrait'] = { media_type: 'image/webp', data: 'A'.repeat(349600) }; }, 'portrait.data is 262200 bytes, over the 262144 a portrait may be'],
  ];
  for (const [name, change, words] of bad) {
    const file = JSON.parse(await readFile(fixture, 'utf8'));
    change(file);
    await importText(page, name, JSON.stringify(file, null, 2) + '\n');
    await expect(page.getByText(words, { exact: false })).toBeVisible();
    await expect(cards).toHaveCount(1);
    await expect(character(page, /Mira Vell/)).toContainText('revision 3');
    await expect(storageBanner).toHaveCount(0);
  }

  await importText(page, 'good.riftweave.json', await edited({ revision: 4 }));
  await expect(character(page, /Mira Vell/)).toContainText('revision 4');
});
