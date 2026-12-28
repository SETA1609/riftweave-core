// The app layout (docs/backend/app-layout.md): the home page, the tools page, and every route,
// with the menus built from backend/contract/menu.json and the pending entries disabled.
import { expect, test, type APIRequestContext, type Page } from '@playwright/test';
import { pickCharacter } from './helpers';

const menu = (page: Page, name: string) => page.getByRole('navigation', { name });

test('the app opens on the home page, and Start opens the tools', async ({ page }) => {
  await pickCharacter(page);
  await page.goto('/#/');
  const home = menu(page, 'Riftweave');
  for (const label of ['Start', 'Characters', 'Settings', 'Modules', 'Network']) {
    await expect(home.getByRole('link', { name: label, exact: true })).toBeVisible();
  }
  await expect(home.getByText('Quit')).toHaveCount(0);

  await home.getByRole('link', { name: 'Start' }).click();
  const tools = menu(page, 'Start');
  await expect(tools.getByRole('link', { name: 'Spell creation', exact: true })).toBeVisible();
  await expect(tools.getByRole('link', { name: 'Bestiary', exact: true })).toBeVisible();
  await expect(tools.getByRole('link', { name: 'Compendium', exact: true })).toBeVisible();
  await tools.getByRole('link', { name: 'GM tools' }).click();
  const gm = menu(page, 'GM tools');
  await expect(gm.getByRole('link', { name: 'Encounter tracker', exact: true })).toBeVisible();
  await gm.getByRole('link', { name: 'Resolve an attack' }).click();
  await expect(page.getByRole('button', { name: 'Resolve' })).toBeVisible();
  await page.goBack();
  await back(page).click();
  await expect(menu(page, 'Start')).toBeVisible();
  await back(page).click();
  await expect(menu(page, 'Riftweave')).toBeVisible();
  await expect(back(page)).toHaveCount(0);
});

/** The screen header's Back (FE_S08_12). */
const back = (page: Page) => page.getByRole('link', { name: 'Back', exact: true });

test('every screen shows its title and Back, which goes to its parent menu, also when opened by its URL (FE_S08_12)', async ({ page }) => {
  const screens: [string, string, string, string][] = [
    ['/play', 'Start', '/', 'Riftweave'],
    ['/characters', 'Characters', '/', 'Riftweave'],
    ['/settings', 'Settings', '/', 'Riftweave'],
    ['/modules', 'Modules', '/', 'Riftweave'],
    ['/network', 'Network', '/', 'Riftweave'],
    ['/import', 'Import', '/', 'Riftweave'],
    ['/play/gm_tools', 'GM tools', '/play', 'Start'],
    ['/play/character_creation', 'Character creation', '/play', 'Start'],
    ['/play/skill_resolution', 'Skill resolution', '/play', 'Start'],
    ['/play/spell_creation', 'Spell creation', '/play', 'Start'],
    ['/play/saved_games', 'Saved games', '/play', 'Start'],
    ['/play/attack', 'Resolve an attack', '/play/gm_tools', 'GM tools'],
    ['/play/playthrough', 'Playthrough', '/play/gm_tools', 'GM tools'],
  ];
  await pickCharacter(page);
  for (const [path, title, parent, parentMenu] of screens) {
    await page.goto(`/#${path}`);
    await expect(page.locator('rw-screen-header').getByRole('heading', { level: 2 }), path).toHaveText(title);
    await back(page).click();
    await expect(page, path).toHaveURL(new RegExp(`#${parent.replace(/\//g, '\\/')}$`));
    await expect(menu(page, parentMenu), path).toBeVisible();
  }
});

test('Esc goes back one menu, but not from a field (FE_S08_12)', async ({ page }) => {
  await page.goto('/#/play/skill_resolution');
  await page.getByLabel('value', { exact: true }).focus();
  await page.keyboard.press('Escape');
  await expect(page).toHaveURL(/#\/play\/skill_resolution$/);
  await page.getByLabel('value', { exact: true }).blur();
  await page.keyboard.press('Escape');
  await expect(menu(page, 'Start')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(menu(page, 'Riftweave')).toBeVisible();
});

test('character creation asks before leaving with changes no character was made from (FE_S08_12)', async ({ page }) => {
  await page.goto('/#/play/quick_sheet');
  await page.getByLabel('str', { exact: true }).fill('8');
  page.once('dialog', (dialog) => dialog.dismiss());
  await back(page).click();
  await expect(page).toHaveURL(/#\/play\/quick_sheet$/);
  page.once('dialog', (dialog) => dialog.accept());
  await back(page).click();
  await expect(menu(page, 'Start')).toBeVisible();
});

test('every tool route renders', async ({ page }) => {
  const screens: [string, string][] = [
    ['character_creation', 'Discard draft'], ['quick_sheet', 'Compute stats'], ['skill_resolution', 'Roll d100'], ['saved_games', 'Open file'],
    ['attack', 'Resolve'], ['playthrough', 'Run the playthrough'], ['spell_creation', 'Load'],
  ];
  await pickCharacter(page);
  for (const [route, button] of screens) {
    await page.goto(`/#/play/${route}`);
    await expect(page.getByText(button, { exact: true }).first(), route).toBeVisible();
  }
});

test('skill resolution resolves a check through rw-roll-target (FE_S22_04)', async ({ page }) => {
  await page.goto('/#/play/skill_resolution');
  await page.getByLabel('value', { exact: true }).fill('50');
  await page.getByLabel('physical roll').fill('33');
  await page.getByRole('button', { name: 'Use this roll' }).click();
  await expect(page.locator('[data-target]')).toHaveText('≤ 50%');
  await expect(page.locator('[data-margin]')).toContainText('17');
  await expect(page.locator('[data-tag]')).toHaveText('PASS');
});

test('roll d100 rolls for the check and sends it as its input (QA_S23_04)', async ({ page }) => {
  await page.goto('/#/play/skill_resolution');
  await page.getByLabel('value', { exact: true }).fill('50');
  await page.getByRole('button', { name: 'Roll d100' }).click();
  const rolled = Number((await page.locator('[data-roll]').textContent())!.match(/\d+/)![0]);
  expect(rolled).toBeGreaterThanOrEqual(1);
  expect(rolled).toBeLessThanOrEqual(100);
  await expect(page.locator('[data-target]')).toHaveText('≤ 50%');
});

test('settings, modules, and network are kept in the settings file', async ({ page }) => {
  await page.goto('/#/settings');
  await page.getByLabel('Players see only the monsters they know').check();
  const download = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Export settings' }).click();
  expect((await download).suggestedFilename()).toBe('riftweave-settings.json');

  await page.goto('/#/modules');
  await expect(page.getByLabel('core (always loaded)')).toBeDisabled();
  await page.getByLabel('factions').check();
  await page.reload();
  await expect(page.getByLabel('factions')).toBeChecked();

  await page.goto('/#/network');
  await expect(page.getByLabel('Room (APP-17)')).toBeDisabled();
  await page.getByRole('textbox', { name: 'Server URL' }).fill('http://127.0.0.1:8080');
  await page.getByRole('button', { name: 'Use this server' }).click();
  await expect(page.getByText('Commands now go to the server.')).toBeVisible();
  await page.getByLabel('Offline: the core in the page').check();
  await expect(page.getByText('Offline: the core in the page.')).toBeVisible();
});

// The skill resolution screen rolls through rw-roll-target (FE_S22_04): the target is the core's, and the
// roll, the margin, and the tag shown are what the core answers for the same roll.
const RESOLUTION_API = 'http://127.0.0.1:8080/v1/commands/resolution';
const TAGS: Record<string, string> = { crit: 'CRIT', fumble: 'FUMBLE' };

async function core(request: APIRequestContext, value: number, roll: number) {
  const answer = await request.post(RESOLUTION_API, { data: { actor: { skills: { lockpick: value }, attributes: { lck: 5 } }, skill: 'lockpick', modifiers: [], roll } });
  return answer.json() as Promise<{ target: number; success: boolean; margin: number | null; tags: string[] }>;
}

const tagOf = (result: { success: boolean; tags: string[] }) => TAGS[result.tags.find((tag) => TAGS[tag]) ?? ''] ?? (result.success ? 'PASS' : 'FAIL');

test('the target is the core\'s, and a roll shows the roll, the margin, and the core\'s tag', async ({ page, request }) => {
  await page.goto('/#/play/skill_resolution');
  const expected = await core(request, 40, 50);
  await expect(page.locator('[data-target]')).toHaveText(`≤ ${expected.target}%`);
  await page.getByLabel('value', { exact: true }).fill('55');
  await expect(page.locator('[data-target]')).toHaveText('≤ 55%');

  await page.getByRole('button', { name: 'Roll d100' }).click();
  await expect(page.locator('[data-roll]')).toBeVisible();
  const rolled = Number((await page.locator('[data-roll]').textContent())!.match(/\d+/)![0]);
  const go = await core(request, 55, rolled);
  await expect(page.locator('[data-tag]')).toHaveText(tagOf(go));
  if (go.margin !== null) await expect(page.locator('[data-margin]')).toContainText(String(go.margin));
});

test('a physical roll is used as it is', async ({ page, request }) => {
  await page.goto('/#/play/skill_resolution');
  await page.getByLabel('physical roll').fill('100');
  await page.getByRole('button', { name: 'Use this roll' }).click();
  await expect(page.locator('[data-roll]')).toContainText('100');
  await expect(page.locator('[data-tag]')).toHaveText(tagOf(await core(request, 40, 100)));
});
