// The current character in the header (FE_S25_07): a character made in the flow is selected when the
// player plays as it, the header shows its name and level, and another is picked there.
import { expect, test, type Page } from '@playwright/test';

const fixture = '../ruleset/tests/fixtures/files/character-synced.riftweave.json';

const switcher = (page: Page) => page.getByRole('navigation', { name: 'Main' }).getByRole('combobox', { name: 'Character' });
const chosen = (page: Page) => switcher(page).locator('option:checked');

async function makeBrunna(page: Page, wide: boolean): Promise<void> {
  await page.goto('/#/play/character_creation');
  const next = page.getByRole('button', { name: 'Next', exact: true });
  await page.getByRole('textbox', { name: 'name' }).fill('Brunna');
  if (!wide) await next.click();
  await page.getByRole('button', { name: /^Female/ }).click();
  await next.click();
  await page.getByRole('button', { name: /^Hill Dwarf/ }).click();
  if (!wide) await next.click();
  await page.getByRole('button', { name: /^Scout/ }).click();
  await next.click();
  await page.getByRole('button', { name: /^Small Frame/ }).click();
  if (!wide) await next.click();
  for (const [ability, count] of [['str', 2], ['per', 1], ['end', 2], ['agi', 3], ['lck', 2]] as const)
    for (let spent = 0; spent < count; spent++) await page.getByRole('button', { name: `${ability} +`, exact: true }).click();
  if (!wide) await next.click();
  for (const skill of ['Survival', 'Stealth', 'Bows']) await page.getByRole('button', { name: new RegExp(`^${skill}`) }).click();
  await next.click();
  await expect(page.getByRole('heading', { name: 'Starting perk', exact: true })).toBeVisible();
  await next.click();
  await expect(page.getByRole('heading', { name: 'Review', exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Finish', exact: true }).click();
}

for (const width of [1280, 375]) {
  test(`a play page asks for a character and returns at ${width}px (FE_S25_18)`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/#/characters');
    await page.locator('.drop input[type=file]').setInputFiles(fixture);
    await expect(page.locator('rw-entity-card')).toHaveCount(1);
    await page.goto('/#/play/attack');
    await expect(page).toHaveURL(/#\/play\/pick_character$/);
    await page.getByRole('button', { name: 'Play as Mira Vell' }).click();
    await expect(page).toHaveURL(/#\/play\/attack$/);
    await expect(page.getByRole('main')).toContainText('Playing as Mira Vell');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  });

  test(`a made character plays on the attack form and the sheet at ${width}px (FE_S25_18)`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await makeBrunna(page, width >= 768);
    await page.getByRole('button', { name: 'Play as this character' }).click();
    const main = page.getByRole('main');
    await expect(main).toContainText('Playing as Brunna');
    await expect(page.locator('[data-pool="hp"] .figures')).toContainText(/\d+ \/ \d+/);

    await page.goto('/#/play/attack');
    await expect(main).toContainText('Playing as Brunna');
    // Brunna's own luck, not the form's default.
    const luck = await page.evaluate(
      () =>
        new Promise<number>((resolve, reject) => {
          const open = indexedDB.open('riftweave-characters');
          open.onerror = () => reject(open.error);
          open.onsuccess = () => {
            const all = open.result.transaction('characters').objectStore('characters').getAll();
            all.onsuccess = () => resolve(all.result[0].data.attributes.lck);
          };
        }),
    );
    expect(luck).toBeGreaterThan(0);
    await expect(page.getByLabel('LCK')).toHaveValue(String(luck));

    // A reload resumes the same game, and New game starts one beside it.
    await page.reload();
    await expect(main).toContainText('Playing as Brunna');
    await page.getByRole('button', { name: 'New game' }).click();
    await page.goto('/#/play/saved_games');
    await expect(page.getByRole('main').getByText('Brunna', { exact: false })).toHaveCount(2);
  });
}

/** The one saved character's revision and conditions, as the roster stores them. */
const stored = (page: Page) =>
  page.evaluate(
    () =>
      new Promise<{ revision: number; conditions: number }>((resolve, reject) => {
        const open = indexedDB.open('riftweave-characters');
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
          const all = open.result.transaction('characters').objectStore('characters').getAll();
          all.onsuccess = () => resolve({ revision: all.result[0].character.revision, conditions: (all.result[0].data.conditions ?? []).length });
        };
      }),
  );

async function blind(page: Page): Promise<void> {
  await page.getByRole('region', { name: 'Conditions' }).getByRole('combobox', { name: 'effect' }).selectOption('core:effect/blind');
  await page.getByRole('button', { name: 'Apply' }).click();
  await expect(page.getByRole('region', { name: 'Conditions' }).getByRole('button', { name: 'Remove' })).toBeVisible();
}

for (const width of [1280, 375]) {
  test(`a game is saved to the character, and an older tab is refused at ${width}px (FE_S25_19)`, async ({ page, context }) => {
    await page.setViewportSize({ width, height: 900 });
    await makeBrunna(page, width >= 768);
    await page.getByRole('button', { name: 'Play as this character' }).click();
    await expect(page.getByRole('main')).toContainText('Playing as Brunna');

    const older = await context.newPage();
    await older.setViewportSize({ width, height: 900 });
    await older.goto('/#/play/character');
    await expect(older.getByRole('main')).toContainText('Playing as Brunna');

    await blind(page);
    expect(await stored(page)).toEqual({ revision: 1, conditions: 0 });
    await page.getByRole('button', { name: 'Save to character' }).click();
    await expect(page.getByRole('status')).toContainText('Saved to Brunna.');
    await page.reload();
    await expect(page.getByRole('main')).toContainText('Playing as Brunna');
    expect(await stored(page)).toEqual({ revision: 2, conditions: 1 });

    await blind(older);
    await older.getByRole('button', { name: 'Save to character' }).click();
    await expect(older.getByRole('status')).toContainText('Brunna was changed by the player');
    expect(await stored(older)).toEqual({ revision: 2, conditions: 1 });
    expect(await older.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  });
}

for (const width of [1280, 375]) {
  test(`the header shows the current character and switches it at ${width}px (FE_S25_07)`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await makeBrunna(page, width >= 768);
    await page.getByRole('button', { name: 'Play as this character' }).click();
    // Playing navigates when the game has started; leaving before then would be overridden.
    await expect(page).toHaveURL(/#\/play\/character$/);
    // A phone keeps the bar to one row, so the switcher is in the menu there.
    const menu = async () => {
      const burger = page.getByRole('button', { name: 'Menu' });
      if (width < 768 && (await burger.getAttribute('aria-expanded')) !== 'true') await burger.click();
    };
    await menu();
    await expect(chosen(page)).toHaveText('Brunna · level 1');

    await page.goto('/#/characters');
    await page.locator('.drop input[type=file]').setInputFiles(fixture);
    await expect(page.locator('rw-entity-card')).toHaveCount(2);
    await menu();
    await expect(switcher(page).locator('option')).toHaveCount(2);
    const mira = await switcher(page).locator('option', { hasText: 'Mira Vell' }).textContent();
    await switcher(page).selectOption({ label: mira!.trim() });
    // The roster marks the profile once it is stored.
    await expect(page.locator('rw-entity-card').filter({ hasText: 'Mira Vell' }).locator('.current-mark')).toHaveCount(1);
    await page.reload();
    await menu();
    await expect(chosen(page)).toContainText('Mira Vell · level');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  });
}
