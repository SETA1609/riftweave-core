// The play sheet (FE_S28_02, frontend/src/app/play-sheet/play-sheet.md): a saved character rests and
// uses an item, the pools are the core's, a reload resumes them, and the saved session replays.
import { expect, test, type Page } from '@playwright/test';

const REPLAY = 'http://127.0.0.1:8080/v1/sessions/replay';

async function createCharacter(page: Page) {
  await page.goto('/#/play/character_creation');
  await page.getByRole('button', { name: 'Create character' }).click();
  await expect(page.getByRole('region', { name: 'Stored actor' })).toContainText('"resources"');
  await page.goto('/#/play/character');
}

/** The session of the one save in this browser. */
function savedSession(page: Page) {
  return page.evaluate(
    () =>
      new Promise<{ log: { command: string }[] }>((resolve, reject) => {
        const open = indexedDB.open('riftweave');
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
          const all = open.result.transaction('saves').objectStore('saves').getAll();
          all.onsuccess = () => resolve(all.result[0].session);
          all.onerror = () => reject(all.error);
        };
      }),
  );
}

for (const width of [1280, 375]) {
  test(`a saved character rests and uses an item at ${width}px, and the session replays`, async ({ page, request }) => {
    await page.setViewportSize({ width, height: 800 });
    await createCharacter(page);
    const hp = page.locator('[data-pool="hp"]');
    await expect(hp).toContainText(/(\d+) \/ \1/);

    await page.getByRole('combobox', { name: 'item' }).selectOption('potion_minor_healing');
    await page.getByRole('button', { name: 'Use', exact: true }).click();
    await expect(page.getByRole('region', { name: 'Result' })).toContainText('refused');

    await page.getByRole('combobox', { name: 'occasion' }).selectOption('long_rest');
    await page.getByRole('button', { name: 'Take the rest' }).click();
    await expect.poll(async () => (await savedSession(page)).log.map((step) => step.command)).toEqual(['consume', 'rest']);
    await expect(page.getByRole('button', { name: 'Take the rest' })).toBeEnabled();
    const shown = await hp.textContent();

    await page.reload();
    await expect(hp).toHaveText(shown!);
    const session = await savedSession(page);
    expect(session.log.map((step) => step.command)).toEqual(['consume', 'rest']);
    const replayed = await (await request.post(REPLAY, { data: { session } })).json();
    expect(replayed.matches).toBe(true);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  });
}

test('a condition is applied, its card opens to print, and it is removed; the session replays', async ({ page, request }) => {
  await createCharacter(page);
  await page.getByRole('region', { name: 'Conditions' }).getByRole('combobox', { name: 'effect' }).selectOption('core:effect/blind');
  await page.getByRole('button', { name: 'Apply' }).click();
  const held = page.locator('[data-condition="blinded"]');
  await expect(held).toBeVisible();
  await expect(page.getByRole('region', { name: 'Result' })).toContainText('blinded');
  const popup = page.waitForEvent('popup');
  await held.getByRole('button', { name: 'Print card' }).click();
  await expect((await popup).locator('body')).toContainText('Blinded');
  await held.getByRole('button', { name: 'Remove' }).click();
  await expect(held).toHaveCount(0);
  await expect.poll(async () => (await savedSession(page)).log.map((step) => step.command)).toEqual(['conditions', 'conditions']);
  const replayed = await (await request.post(REPLAY, { data: { session: await savedSession(page) } })).json();
  expect(replayed.matches).toBe(true);
});

test('a spell is learned and cast with a typed roll, an effect researched; the session replays', async ({ page, request }) => {
  await createCharacter(page);
  const book = page.getByRole('region', { name: 'Spellbook' });
  const result = page.getByRole('region', { name: 'Result' });
  await book.getByRole('combobox', { name: 'spell to learn' }).selectOption('fire_bolt');
  await book.getByRole('button', { name: 'Learn' }).click();
  await expect(book.getByRole('button', { name: 'Cast' })).toBeVisible();
  const mana = page.locator('[data-pool="mp"] .pool-value');
  const before = await mana.textContent();
  await book.getByLabel('d100').fill('5');
  await book.getByRole('button', { name: 'Cast' }).click();
  await expect(result).toContainText('cast');
  await expect(mana).not.toHaveText(before!);
  await book.getByRole('combobox', { name: 'effect' }).selectOption('core:effect/damage_frost');
  await book.getByRole('button', { name: 'Research' }).click();
  await expect(result).toContainText('outcome');
  await expect.poll(async () => (await savedSession(page)).log.map((step) => step.command)).toEqual(['spellcraft', 'casting', 'spellcraft']);
  const replayed = await (await request.post(REPLAY, { data: { session: await savedSession(page) } })).json();
  expect(replayed.matches).toBe(true);
});

test('with no game the page points to character creation', async ({ page }) => {
  await page.goto('/#/play/character');
  await expect(page.getByRole('main').getByRole('link', { name: 'Character creation' })).toBeVisible();
});
