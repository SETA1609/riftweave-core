// The play sheet (FE_S28_02, frontend/src/app/play-sheet/play-sheet.md): a saved character rests and
// uses an item, the pools are the core's, a reload resumes them, and the saved session replays.
import { expect, test, type Page } from '@playwright/test';

const REPLAY = 'http://127.0.0.1:8080/v1/sessions/replay';

async function createCharacter(page: Page) {
  await page.goto('/#/play/quick_sheet');
  await page.getByRole('button', { name: 'Create character' }).click();
  await expect(page.getByRole('region', { name: 'Stored actor' })).toContainText('"resources"');
  await page.goto('/#/play/character');
}

/** Lowers the saved character's pool, as a fight would, and reloads the page on it. */
async function wound(page: Page, pool: string, to: number) {
  await page.evaluate(
    ([name, value]) =>
      new Promise<void>((resolve, reject) => {
        const open = indexedDB.open('riftweave');
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
          const store = open.result.transaction('saves', 'readwrite').objectStore('saves');
          const all = store.getAll();
          all.onsuccess = () => {
            const save = all.result[0];
            save.session.actor.resources[name as string] = value;
            store.put(save).onsuccess = () => resolve();
          };
        };
      }),
    [pool, to] as const,
  );
  await page.reload();
}

/** The session of the one save in this browser. */
function savedSession(page: Page) {
  return page.evaluate(
    () =>
      new Promise<{ log: { command: string; input: { events?: unknown[] } }[] }>((resolve, reject) => {
        const open = indexedDB.open('riftweave');
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
          const transaction = open.result.transaction(['saves', 'steps']);
          const saves = transaction.objectStore('saves').getAll();
          const steps = transaction.objectStore('steps').getAll();
          transaction.oncomplete = () => {
            const save = saves.result[0];
            const log = steps.result.filter((step) => step.save_id === save.id).map((step) => step.entry);
            resolve({ ...save.session, log });
          };
          transaction.onerror = () => reject(transaction.error);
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

test('a spell is learned on the spellbook page and cast from the sheet\'s list; the session replays (FE_S28_11)', async ({ page, request }) => {
  await createCharacter(page);
  const sheetBook = page.getByRole('region', { name: 'Spellbook' });
  await expect(sheetBook.getByRole('button', { name: 'Learn' })).toHaveCount(0);
  await expect(sheetBook.getByRole('button', { name: 'Research' })).toHaveCount(0);
  await expect(sheetBook.getByLabel('d100')).toHaveCount(1);
  await sheetBook.getByRole('link', { name: 'Open the spellbook' }).click();
  await expect(page).toHaveURL(/#\/play\/spellbook$/);

  const learn = page.getByRole('region', { name: 'Learn' });
  await learn.getByRole('combobox', { name: 'spell to learn' }).selectOption('fire_bolt');
  await learn.getByRole('button', { name: 'Learn' }).click();
  await expect(page.getByRole('region', { name: 'Spellbook' }).locator('[data-spell="fire_bolt"]')).toBeVisible();

  const research = page.getByRole('region', { name: 'Research' });
  await research.getByRole('combobox', { name: 'effect' }).selectOption('core:effect/damage_frost');
  await research.getByRole('button', { name: 'Research' }).click();
  await expect(page.getByRole('region', { name: 'Result' })).toContainText('outcome');

  const craft = page.getByRole('region', { name: 'Craft a spell' });
  await craft.getByRole('combobox', { name: 'effect pool' }).selectOption('core:effect/damage_fire');
  await craft.getByRole('button', { name: 'Add effect' }).click();
  await expect(craft.getByLabel('effect 1')).toHaveValue('core:effect/damage_fire');
  await craft.getByLabel('magnitude').fill('8');
  await craft.getByRole('button', { name: 'Check the spell' }).click();
  await expect(page.getByRole('region', { name: 'Cost' }).locator('rw-record')).toContainText('mana');

  await page.goto('/#/play/character');
  const mana = page.locator('[data-pool="mp"] .figures');
  const before = await mana.textContent();
  const row = page.getByRole('region', { name: 'Spellbook' }).locator('[data-spell="fire_bolt"]');
  await expect(row.locator('[data-mana]')).toContainText('MP');
  await page.getByRole('region', { name: 'Spellbook' }).getByLabel('d100').fill('5');
  await row.getByRole('button', { name: 'Cast' }).click();
  await expect(page.getByRole('region', { name: 'Result' })).toContainText('cast');
  await expect(mana).not.toHaveText(before!);
  await expect.poll(async () => (await savedSession(page)).log.map((step) => step.command)).toEqual(['spellcraft', 'spellcraft', 'spellcraft', 'casting']);
  const replayed = await (await request.post(REPLAY, { data: { session: await savedSession(page) } })).json();
  expect(replayed.matches).toBe(true);
});

test('with no game the page points to character creation', async ({ page }) => {
  await page.goto('/#/play/character');
  await expect(page.getByRole('main').getByRole('link', { name: 'Character creation' })).toBeVisible();
});

for (const width of [1280, 375]) {
  test(`a turn passes with no item, and the sheet says what it changed at ${width}px (FE_S28_09)`, async ({ page, request }) => {
    await page.setViewportSize({ width, height: 800 });
    await createCharacter(page);
    const changes = page.getByRole('region', { name: 'Changes' });
    await expect(changes).toBeHidden();

    await page.getByRole('button', { name: 'Pass turn' }).click();
    await expect(changes).toContainText('Nothing changed');
    await page.getByLabel('turns to pass', { exact: true }).fill('3');
    await page.getByRole('button', { name: 'Pass turn' }).click();
    await expect.poll(async () => (await savedSession(page)).log.map((entry) => entry.command)).toEqual(['consume', 'consume']);
    expect((await savedSession(page)).log.map((entry) => entry.input.events)).toEqual([[{ turns: 1 }], [{ turns: 3 }]]);

    const replayed = await (await request.post(REPLAY, { data: { session: await savedSession(page) } })).json();
    expect(replayed.matches).toBe(true);
  });

  test(`a rest shows the pool it changed, and the bar shows the same number at ${width}px (FE_S28_09)`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await createCharacter(page);
    await wound(page, 'hp', 1);
    const hp = page.locator('[data-pool="hp"]');
    await expect(hp).toContainText(/^HP\s*1 \//);

    await page.getByRole('combobox', { name: 'occasion' }).selectOption('long_rest');
    await page.getByRole('button', { name: 'Take the rest' }).click();
    const line = page.getByRole('region', { name: 'Changes' }).locator('[data-change]').filter({ hasText: 'HP' });
    await expect(line).toContainText('HP from 1 to');
    const to = /to (\d+)/.exec((await line.textContent()) ?? '')![1];
    await expect(hp).toContainText(new RegExp(`${to} /`));
  });
}
