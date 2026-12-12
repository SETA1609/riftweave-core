// The action menu panel (FE_S08_16): on a character's turn in the encounter tracker it lists what the
// action_menu command lists, and an attack takes its AP off and leaves the full attack disabled.
import { createCharacter, expect } from './helpers';
import { test } from '@playwright/test';

const API = 'http://127.0.0.1:8080/v1/commands/action_menu';

test('a turn: the menu, an attack, then the menu again with less AP and the full attack disabled', async ({ page, request }) => {
  await createCharacter(page);
  await page.waitForURL(/play\/character$/);
  await page.goto('/#/play/encounter_tracker');
  await expect(page.getByRole('region', { name: 'Combatants' })).toBeVisible();
  await page.getByRole('button', { name: 'Add character' }).click();
  await page.getByLabel('name', { exact: true }).fill('Dummy');
  await page.getByLabel('initiative', { exact: true }).fill('0');
  await page.getByLabel('AGI', { exact: true }).fill('0');
  await page.getByRole('button', { name: 'Add at the table' }).click();
  await page.getByRole('button', { name: 'Start the fight' }).click();

  const menu = page.getByRole('region', { name: 'Action menu' });
  await expect(menu).toBeVisible();
  const left = menu.locator('[data-ap-left]');
  const before = Number((await left.textContent())!.split('/')[0]);

  // The panel lists what the command lists for the same actor, hands, and AP.
  const go = await (await request.post(API, { data: { actor: { attributes: {} }, loadout: { main: 'one_handed', off: 'empty' }, ap: before, turn_start: true } })).json();
  const attack = go.entries.find((entry: { key: string }) => entry.key === 'attack');
  await expect(menu.locator('[data-entry="attack"]')).toContainText(`${attack.ap} AP`);

  await menu.locator('[data-entry="attack"]').click();
  await expect(left).toHaveText(`${before - attack.ap} / ${before} AP`);
  const full = menu.locator('[data-entry="full_attack"]');
  await expect(full).toBeDisabled();
  await expect(full).toContainText('Not enough AP');
});
