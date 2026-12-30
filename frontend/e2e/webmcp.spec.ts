// The page tools (QA_S01_23, FE_S01_24): the app registers `search` and `execute` on
// document.modelContext. Plain Chromium has no WebMCP, so a stand-in is installed before the page
// loads and the spec calls the tools as an in-page agent would (docs/theory/webmcp.md).
import { expect, test, type Page } from '@playwright/test';
import { createCharacter } from './helpers';

interface Listed {
  name: string;
  inputSchema: { type?: string };
  annotations?: { readOnlyHint?: boolean; consequentialHint?: boolean };
}

type Answer = Record<string, any>;

declare global {
  interface Window {
    agent: {
      list(): Listed[];
      call(name: string, input: unknown): Promise<unknown>;
      /** Starts a call without waiting; `settled` says whether it has answered. */
      start(name: string, input: unknown): void;
      settled: boolean;
      answer: Promise<unknown>;
    };
  }
}

/** A `document.modelContext` that keeps each registered tool until its signal aborts. */
async function installModelContext(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const tools = new Map<string, any>();
    Object.defineProperty(document, 'modelContext', {
      value: {
        registerTool(tool: any, options?: { signal?: AbortSignal }) {
          tools.set(tool.name, tool);
          options?.signal?.addEventListener('abort', () => tools.delete(tool.name));
          return Promise.resolve();
        },
      },
    });
    const call = (name: string, input: unknown) => Promise.resolve(tools.get(name).execute(input, { signal: new AbortController().signal }));
    window.agent = {
      list: () => [...tools.values()].map(({ name, inputSchema, annotations }) => ({ name, inputSchema, annotations })),
      call,
      settled: false,
      answer: Promise.resolve(undefined),
      start(name, input) {
        this.settled = false;
        this.answer = call(name, input).finally(() => (this.settled = true));
      },
    };
  });
}

/** A tool may answer with the core's object or with that object as JSON text. */
const parsed = (answer: unknown): Answer => (typeof answer === 'string' ? JSON.parse(answer) : (answer as Answer));

const call = async (page: Page, name: string, input: unknown) => parsed(await page.evaluate(([n, i]) => window.agent.call(n as string, i), [name, input] as const));

async function openWithTools(page: Page, path = '/#/play'): Promise<void> {
  await installModelContext(page);
  await page.goto(path);
  await expect.poll(() => page.evaluate(() => window.agent.list().length)).toBe(2);
}

/** The actor of the one saved game in this browser. */
function savedActor(page: Page) {
  return page.evaluate(
    () =>
      new Promise<{ attributes: Record<string, number>; level: number }>((resolve, reject) => {
        const open = indexedDB.open('riftweave');
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
          const all = open.result.transaction('saves').objectStore('saves').getAll();
          all.onsuccess = () => resolve(all.result[0].session.actor);
          all.onerror = () => reject(all.error);
        };
      }),
  );
}

/** A plan that calls a function the registry marks as changing something (`mutates`). */
const MUTATING = { steps: [{ id: 'grant', call: 'dev', input: { operation: 'gold', session: {} } }] };

test('the page registers search and execute, with their hints', async ({ page }) => {
  await openWithTools(page);
  const tools = await page.evaluate(() => window.agent.list());
  expect(tools.map((tool) => tool.name).sort()).toEqual(['execute', 'search']);
  const byName = Object.fromEntries(tools.map((tool) => [tool.name, tool]));
  expect(byName['search'].annotations?.readOnlyHint).toBe(true);
  expect(byName['execute'].annotations?.consequentialHint).toBe(true);
  for (const tool of tools) expect(tool.inputSchema.type).toBe('object');
});

test('search finds a command and its input schema', async ({ page }) => {
  await openWithTools(page);
  const found = await call(page, 'search', { pattern: '^derived$' });
  expect(found['matches'].map((match: Answer) => match['name'])).toEqual(['derived']);
  expect(found['matches'][0]['input_schema'].type).toBe('object');
});

test('a plan of two read-only calls runs in one wave and answers what the sheet shows', async ({ page }) => {
  await installModelContext(page);
  await createCharacter(page);
  const { attributes, level } = await savedActor(page);
  const input = { actor: { attributes, level } };
  const result = await call(page, 'execute', {
    steps: [
      { id: 'first', call: 'derived', input },
      { id: 'second', call: 'derived', input },
    ],
    return: ['first'],
  });
  expect(result['waves']).toEqual([['first', 'second']]);
  const hp = result['returned']['first']['hp'];
  await expect(page.locator('[data-pool="hp"]')).toContainText(new RegExp(`/ ${hp}(?!\\d)`));
  await expect(page.getByRole('alertdialog')).toBeHidden();
});

test('a plan that changes something waits for the person, and Cancel runs nothing', async ({ page }) => {
  await openWithTools(page);
  await page.evaluate((plan) => window.agent.start('execute', plan), MUTATING);
  const dialog = page.getByRole('alertdialog', { name: 'Confirm agent action' });
  await expect(dialog).toContainText('grant');
  await expect(dialog).toContainText('dev');
  expect(await page.evaluate(() => window.agent.settled)).toBe(false);
  await dialog.getByRole('button', { name: 'Cancel' }).click();
  const answer = parsed(await page.evaluate(() => window.agent.answer));
  expect(typeof answer['error']).toBe('string');
  expect(answer['steps']).toBeUndefined();
  await expect(dialog).toBeHidden();
});

test('a plan that changes something runs once the person confirms', async ({ page }) => {
  await openWithTools(page);
  await page.evaluate((plan) => window.agent.start('execute', plan), MUTATING);
  const dialog = page.getByRole('alertdialog', { name: 'Confirm agent action' });
  await dialog.getByRole('button', { name: 'Run' }).click();
  const answer = parsed(await page.evaluate(() => window.agent.answer));
  // The page's core has no dev mode, so the step ran and was refused by the core.
  expect(answer['steps']['grant']['status']).toBe('failed');
  expect(answer['steps']['grant']['error']).toContain('dev mode is off');
  await expect(dialog).toBeHidden();
});

test('a bad plan or argument is answered with an error, not thrown', async ({ page }) => {
  await openWithTools(page);
  expect(typeof (await call(page, 'execute', { steps: 'nope' }))['error']).toBe('string');
  expect(typeof (await call(page, 'search', {}))['error']).toBe('string');
});

test('without a modelContext the app shows no difference', async ({ page }) => {
  const errors: string[] = [];
  page.on('pageerror', (error) => errors.push(error.message));
  await createCharacter(page);
  expect(await page.evaluate(() => 'modelContext' in document && !!(document as { modelContext?: unknown }).modelContext)).toBe(false);
  await expect(page.getByRole('alertdialog')).toHaveCount(0);
  expect(errors).toEqual([]);
});
