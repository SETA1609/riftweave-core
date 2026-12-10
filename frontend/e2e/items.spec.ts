// The item lookup (FE_S08_04), over the real core on both transports: every item kind in one table,
// filtered by kind and by a price range in copper, and a row that opens with its resolved fields.
import { expect, test } from '@playwright/test';

test('the item lookup lists every item kind, filters by kind and price, and opens a row (FE_S08_04)', async ({ page }) => {
  await page.goto('/#/play');
  await page.getByRole('link', { name: 'Items', exact: true }).click();
  await expect(page).toHaveURL(/#\/play\/items/);

  const rows = page.locator('rw-data-table tbody tr');
  await expect(rows.first()).toBeVisible();
  const kinds = page.locator('select[data-filter="kind"] option');
  for (const kind of ['Weapons', 'Armor', 'Accessories', 'Materials', 'Crafted items']) await expect(kinds.filter({ hasText: kind })).toHaveCount(1);

  await page.locator('select[data-filter="kind"]').selectOption({ label: 'Armor' });
  await expect(rows.first()).toContainText('Armor');
  for (const text of await rows.allTextContents()) expect(text).toContain('Armor');

  await page.locator('input[data-filter-min="price_copper"]').fill('1000');
  await page.locator('input[data-filter-max="price_copper"]').fill('5000');
  // The price column found by its heading: the phase column before it shows only with wuxing on (FE_S22_13).
  const headings = (await page.locator('rw-data-table thead tr:first-child th').allTextContents()).map((text) => text.trim());
  const prices = await rows.locator(`td:nth-child(${headings.findIndex((heading) => heading.startsWith('Price')) + 1})`).allTextContents();
  expect(prices.length).toBeGreaterThan(0);
  for (const price of prices) {
    expect(Number(price)).toBeGreaterThanOrEqual(1000);
    expect(Number(price)).toBeLessThanOrEqual(5000);
  }

  const label = (await rows.first().locator('td').first().textContent())!.trim();
  await rows.first().click();
  await expect(page.locator('[data-entry] h3')).toContainText(label);
  expect(decodeURIComponent(page.url())).toMatch(/entry=core:armor\//);
  await expect(page.locator('[data-entry]')).toContainText('price_copper');
});
