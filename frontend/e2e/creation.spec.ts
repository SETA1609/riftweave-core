// Character creation step by step (FE_S25_05, frontend/src/app/creation/creation.md): the core's
// flow, no passing a step with a problem, a changed race, a draft that survives a reload, and the
// finished character in the list.
import { expect, test, type Page } from '@playwright/test';

const heading = (page: Page, name: string) => page.getByRole('heading', { name, exact: true });

async function points(page: Page, ability: string, count: number) {
  for (let spent = 0; spent < count; spent++) await page.getByRole('button', { name: `${ability} +`, exact: true }).click();
}

for (const width of [1280, 375]) {
  test(`a character is made step by step, kept across a reload, and saved to the list at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/#/play/character_creation');
    const next = page.getByRole('button', { name: 'Next', exact: true });
    const wide = width >= 768;

    await expect(next).toBeDisabled();
    await page.getByRole('textbox', { name: 'name' }).fill('Brunna');
    if (!wide) await next.click();
    await page.getByRole('button', { name: /^Female/ }).click();
    await next.click();

    await page.getByRole('button', { name: /^Human/ }).click();
    if (!wide) await next.click();
    await page.getByRole('button', { name: /^Scout/ }).click();
    await next.click();

    // Back to the race and change it (from 768px the rail groups it under Origin).
    await page.getByRole('navigation', { name: 'Steps' }).getByRole('button', { name: wide ? /Origin/ : /Race/ }).click();
    await page.getByRole('button', { name: /^Hill Dwarf/ }).click();
    await expect(page.getByRole('button', { name: /^Hill Dwarf/ })).toHaveAttribute('aria-pressed', 'true');
    await next.click();

    await expect(heading(page, 'Traits')).toBeVisible();
    await page.getByRole('button', { name: /^Small Frame/ }).click();
    if (!wide) await next.click();
    await expect(next).toBeDisabled();
    for (const [ability, count] of [['str', 2], ['per', 1], ['end', 2], ['agi', 3], ['lck', 2]] as const) await points(page, ability, count);
    await expect(page.locator('[data-points-left]')).toContainText('0');

    await page.reload();
    await expect(page.getByRole('button', { name: 'str +', exact: true })).toBeVisible();
    if (!wide) await next.click();
    for (const skill of ['Survival', 'Stealth', 'Bows']) await page.getByRole('button', { name: new RegExp(`^${skill}`) }).click();
    await next.click();
    await expect(heading(page, 'Starting perk')).toBeVisible();
    await next.click();

    await expect(heading(page, 'Review')).toBeVisible();
    await page.getByRole('button', { name: 'Finish', exact: true }).click();
    await expect(page.getByRole('button', { name: 'Play as this character' })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await page.goto('/#/characters');
    await expect(page.getByRole('main').getByText('Brunna').first()).toBeVisible();
  });
}
