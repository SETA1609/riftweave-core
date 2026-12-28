// Templates on the play sheet (FE_S20_09): a template is taken on only after the person says they build
// outside the rules, the sheet's maximum HP changes by the template's number, and removing it changes it back.
import { expect, test, type Page } from '@playwright/test';

async function createCharacter(page: Page) {
  await page.goto('/#/play/quick_sheet');
  await page.getByRole('button', { name: 'Create character' }).click();
  await expect(page.getByRole('region', { name: 'Stored actor' })).toContainText('"resources"');
  await page.goto('/#/play/character');
}

const hp = (page: Page) => page.locator('[data-pool="hp"] .figures');

test('a template is taken on outside the rules, changes the sheet, and is removed again (FE_S20_09)', async ({ page }) => {
  await createCharacter(page);
  const panel = page.locator('rw-templates-panel');
  await expect(panel).toContainText('No templates held');
  await expect(hp(page)).toContainText(/\/ \d+/);
  const before = (await hp(page).textContent())!.split('/')[1].trim();
  expect(before).toMatch(/^\d+$/);

  await panel.locator('rw-select-field select').selectOption({ label: 'Revenant' });
  await expect(panel.locator('.preview')).toContainText('hardened hide');
  const take = panel.getByRole('button', { name: 'Take on' });
  await expect(take).toBeDisabled();
  await panel.getByLabel('Build outside the rules').check();
  await expect(take).toBeEnabled();
  await take.click();

  const item = panel.locator('li.held-template').filter({ hasText: 'Revenant' });
  await expect(item).toContainText('Outside the rules');
  await expect(item).toContainText('end +2');
  await expect(panel.getByLabel('Build outside the rules')).not.toBeChecked();
  await expect.poll(async () => Number((await hp(page).textContent())!.split('/')[1])).toBeGreaterThan(Number(before));

  await page.reload();
  await expect(panel.locator('li.held-template')).toHaveCount(1);

  await item.getByRole('button', { name: 'Remove' }).click();
  await expect(panel.locator('li.held-template')).toHaveCount(0);
  await expect.poll(async () => (await hp(page).textContent())!.split('/')[1].trim()).toBe(before);
});

test('the core refuses a second template of the same family and the page shows its words (FE_S20_09)', async ({ page }) => {
  await createCharacter(page);
  const panel = page.locator('rw-templates-panel');
  await panel.getByLabel('Build outside the rules').check();
  await panel.locator('rw-select-field select').selectOption({ label: 'Revenant' });
  await panel.getByRole('button', { name: 'Take on' }).click();
  await expect(panel.locator('li.held-template')).toHaveCount(1);

  await panel.getByLabel('Build outside the rules').check();
  await panel.locator('rw-select-field select').selectOption({ label: 'Lich' });
  await panel.getByRole('button', { name: 'Take on' }).click();
  await expect(page.getByText('the undeath family is held by')).toBeVisible();
  await expect(panel.locator('li.held-template')).toHaveCount(1);
});
