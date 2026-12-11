// The skill resolution screen rolls through rw-roll-target (FE_S22_04): the target is the core's, and the
// roll, the margin, and the tag shown are what the core answers for the same roll.
import { expect, test } from '@playwright/test';

const API = 'http://127.0.0.1:8080/v1/commands/resolution';
const TAGS: Record<string, string> = { crit: 'CRIT', fumble: 'FUMBLE' };

async function core(request: import('@playwright/test').APIRequestContext, value: number, roll: number) {
  const answer = await request.post(API, { data: { actor: { skills: { lockpick: value }, attributes: { lck: 5 } }, skill: 'lockpick', modifiers: [], roll } });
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
