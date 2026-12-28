// The append-only save log (FE_S27_03): a game's steps are one record each in IndexedDB, a version 1
// database upgrades with its saves still opening, and a backup file is the same JSON as before.
import { expect, test, type Page } from '@playwright/test';

/** What the `steps` store holds, by key, read in the page. */
async function stepKeys(page: Page): Promise<unknown[]> {
  return page.evaluate(
    () =>
      new Promise<unknown[]>((resolve, reject) => {
        const open = indexedDB.open('riftweave');
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
          const request = open.result.transaction('steps', 'readonly').objectStore('steps').getAllKeys();
          request.onsuccess = () => {
            open.result.close();
            resolve(request.result);
          };
        };
      }),
  );
}

async function download(page: Page): Promise<string> {
  const pending = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Download backup' }).click();
  const chunks: Buffer[] = [];
  for await (const chunk of await (await pending).createReadStream()) chunks.push(chunk as Buffer);
  return Buffer.concat(chunks).toString('utf8');
}

const SESSION = {
  rules_version: '1.0.0',
  ruleset: { modules: [] },
  start: { xp: 0 },
  log: [
    { command: 'rest', input: { n: 0 } },
    { command: 'rest', input: { n: 1 } },
  ],
  actor: { xp: 20 },
};

test('a game keeps its steps as one record each, and the database is at version 2 (FE_S27_03)', async ({ page }) => {
  await page.goto('/#/play/quick_sheet');
  await page.getByRole('button', { name: 'Create character' }).click();
  await expect(page.getByRole('region', { name: 'Stored actor' })).toBeVisible();
  await page.goto('/#/play/saved_games');
  await expect(page.getByRole('row', { name: /steps\)/ })).toBeVisible();
  const version = await page.evaluate(
    () =>
      new Promise<number>((resolve) => {
        const open = indexedDB.open('riftweave');
        open.onsuccess = () => {
          const v = open.result.version;
          open.result.close();
          resolve(v);
        };
      }),
  );
  expect(version).toBe(2);
  const keys = await stepKeys(page);
  const text = await page.getByRole('row', { name: /steps\)/ }).first().innerText();
  const shown = Number(text.match(/\((\d+) steps\)/)?.[1]);
  expect(keys).toHaveLength(shown);
});

test('a version 1 database upgrades, its save lists with its step count, and its backup is what version 1 gave (FE_S27_03)', async ({ page }) => {
  await page.goto('/#/play/saved_games');
  // The app renders once it has read the saves, so dropping the database cannot race its open.
  await expect(page.locator('input[type=file]')).toBeAttached();
  await page.evaluate(
    (session) =>
      new Promise<void>((resolve, reject) => {
        const drop = indexedDB.deleteDatabase('riftweave');
        drop.onerror = () => reject(drop.error);
        drop.onsuccess = () => {
          const open = indexedDB.open('riftweave', 1);
          open.onupgradeneeded = () => open.result.createObjectStore('saves', { keyPath: 'id' });
          open.onsuccess = () => {
            const transaction = open.result.transaction('saves', 'readwrite');
            transaction.objectStore('saves').put({ id: 'old-1', name: 'Old game', rules_version: '1.0.0', last_played: '2026-11-01T10:00:00.000Z', last_backup: null, session });
            transaction.oncomplete = () => {
              open.result.close();
              resolve();
            };
          };
        };
      }),
    SESSION,
  );
  await page.reload();
  await expect(page.getByRole('row', { name: /^Old game \(2 steps\)/ })).toBeVisible();
  expect(await stepKeys(page)).toEqual([['old-1', 0], ['old-1', 1]]);
  expect(await download(page)).toBe(`${JSON.stringify(SESSION, null, 2)}\n`);
});

test('leaving a playthrough, then resuming another save, leaves that save unchanged (FE_S27_06)', async ({ page }) => {
  // The other save has no steps, so any step the playthrough writes into it shows.
  await page.goto('/#/play/quick_sheet');
  await page.getByRole('button', { name: 'Create character' }).click();
  await expect(page.getByRole('region', { name: 'Stored actor' })).toBeVisible();
  const mine = await page.evaluate(
    () =>
      new Promise<string>((resolve) => {
        const open = indexedDB.open('riftweave');
        open.onsuccess = () => {
          const request = open.result.transaction('saves', 'readonly').objectStore('saves').getAllKeys();
          request.onsuccess = () => {
            open.result.close();
            resolve(String(request.result[0]));
          };
        };
      }),
  );
  expect(await stepKeys(page)).toHaveLength(0);

  // Each step takes a while, so the run is still going when the person resumes the other save.
  await page.route('**/v1/sessions/step', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 250));
    await route.continue();
  });
  await page.goto('/#/play/playthrough');
  await page.getByRole('button', { name: 'Run the playthrough' }).click();
  await page.waitForTimeout(600);
  await page.goto('/#/play/saved_games');
  const rows = page.getByRole('row', { name: /steps\)/ });
  await expect(rows).toHaveCount(2);
  await rows.filter({ hasNotText: 'Playthrough' }).getByRole('button', { name: 'Resume' }).click();
  await page.waitForTimeout(2500);

  const after = (await stepKeys(page)) as [string, number][];
  expect(after.filter(([id]) => id === mine)).toHaveLength(0);
});

test('Delete asks first: Cancel keeps the save, Yes removes it (FE_S08_44)', async ({ page }) => {
  await page.goto('/#/play/quick_sheet');
  await page.getByRole('button', { name: 'Create character' }).click();
  await expect(page.getByRole('region', { name: 'Stored actor' })).toBeVisible();
  await page.goto('/#/play/saved_games');
  const row = page.getByRole('row', { name: /steps\)/ });
  await expect(row).toBeVisible();

  await row.getByRole('button', { name: 'Delete' }).click();
  await expect(row).toContainText(/Delete .+ and its \d+ steps\?/);
  await row.getByRole('button', { name: 'Cancel' }).click();
  await expect(row).toBeVisible();
  await expect(row.getByRole('button', { name: 'Yes, delete' })).toHaveCount(0);

  await row.getByRole('button', { name: 'Delete' }).click();
  await row.getByRole('button', { name: 'Yes, delete' }).click();
  await expect(page.getByRole('row', { name: /steps\)/ })).toHaveCount(0);
});
