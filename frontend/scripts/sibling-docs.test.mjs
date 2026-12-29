// What explains behavior inside a function lives in the file's sibling Markdown file (docs/backend/frontend.md#conventions).
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { basename, dirname } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import ts from 'typescript';

const FRONTEND = dirname(dirname(fileURLToPath(import.meta.url)));
const SPEC = '.spec.ts';
const GENERATED = 'src/api/openapi.d.ts';
// A comment a tool reads stays where it is.
const DIRECTIVE = /@vite-ignore|@ts-|eslint-|webpackIgnore|prettier-ignore|^\/\/\/ </;

const listed = (pattern) => execFileSync('git', ['ls-files', '-z', pattern], { cwd: FRONTEND, encoding: 'utf8' }).split('\0').filter(Boolean);
const sources = listed('src/*.ts').filter((file) => !file.endsWith(SPEC) && file !== GENERATED);

function comments(file) {
  const text = readFileSync(`${FRONTEND}/${file}`, 'utf8');
  const source = ts.createSourceFile(file, text, ts.ScriptTarget.Latest, true);
  const found = new Map();
  const bodies = [];
  const add = (range) => found.set(range.pos, range);
  const visit = (node) => {
    if (node.kind >= ts.SyntaxKind.FirstJSDocNode && node.kind <= ts.SyntaxKind.LastJSDocNode) return;
    if (ts.isFunctionLike(node) && node.body) bodies.push(node.body);
    ts.getLeadingCommentRanges(text, node.pos)?.forEach(add);
    ts.getTrailingCommentRanges(text, node.end)?.forEach(add);
    node.getChildren(source).forEach(visit);
  };
  visit(source);
  return [...found.values()].map(({ pos, end }) => ({
    text: text.slice(pos, end),
    inFunction: bodies.some((body) => body.pos <= pos && end <= body.end),
  }));
}

const isDocstring = (comment) => comment.startsWith('/**');

test('a function body has no comment but docstrings and tool directives', () => {
  const wrong = sources.flatMap((file) => {
    const extra = comments(file).filter((c) => c.inFunction && !isDocstring(c.text) && !DIRECTIVE.test(c.text));
    return extra.length ? [`${file}: ${extra.length}`] : [];
  });
  assert.deepEqual(wrong, []);
});

test('a pointer line leads to a dated sibling file', () => {
  const wrong = sources.filter((file) => {
    if (!comments(file).some((c) => c.text === `// See ${basename(file, '.ts')}.md.`)) return false;
    const sibling = `${FRONTEND}/${file.slice(0, -3)}.md`;
    return !existsSync(sibling) || !/^Modified: \d{4}-\d{2}-\d{2}$/m.test(readFileSync(sibling, 'utf8'));
  });
  assert.deepEqual(wrong, []);
});
