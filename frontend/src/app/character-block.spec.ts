// The character block of a file, checked before anything is stored (FE_S07_10): the rules and the
// words are the Go CLI's (backend/cmd/riftweave/files, CheckCharacter).
import { describe, expect, it } from 'vitest';
import synced from '../../../ruleset/tests/fixtures/files/character-synced.riftweave.json';
import { CHARACTER_PROBLEM, MAX_PORTRAIT_BYTES, MODULE_PROBLEM, PORTRAIT_MEDIA_TYPES, checkCharacter, checkModules } from './character-block';

const block = (change: Record<string, unknown> = {}): Record<string, unknown> => ({ ...structuredClone(synced.character), ...change });
const without = (field: string): Record<string, unknown> => {
  const copy = block();
  delete copy[field];
  return copy;
};
/** Standard base64 of `bytes` zero-bytes. A run of A rounded up to a quantum decodes two bytes
 * long when the count mod 3 is 1, so the padding is written out. */
const base64 = (bytes: number): string => {
  const head = 'A'.repeat(Math.floor(bytes / 3) * 4);
  switch (bytes % 3) {
    case 0:
      return head;
    case 1:
      return `${head}AA==`;
    default:
      return `${head}AAA=`;
  }
};
const png = (data: string) => ({ media_type: 'image/png', data });

describe('the character block', () => {
  it('passes the fixture the Go tests import', () => {
    expect(checkCharacter(synced.character)).toBeNull();
  });

  it('passes a portrait of an allowed type within the cap', () => {
    for (const type of PORTRAIT_MEDIA_TYPES) expect(checkCharacter(block({ portrait: { media_type: type, data: base64(1024) } }))).toBeNull();
    expect(checkCharacter(block({ portrait: png(base64(MAX_PORTRAIT_BYTES)) }))).toBeNull();
  });

  it.each([
    ['a missing id', without('id'), 'id "" is not a lowercase UUID'],
    ['an id that is not a UUID', block({ id: 'mira' }), 'id "mira" is not a lowercase UUID'],
    ['an upper-case id', block({ id: synced.character.id.toUpperCase() }), `id "${synced.character.id.toUpperCase()}" is not a lowercase UUID`],
    ['a name that is not a string', block({ name: 7 }), 'name 7 is not a string'],
    ['an empty name', block({ name: '' }), 'name is empty'],
    ['a text revision', block({ revision: 'three' }), 'revision "three" is not a whole number'],
    ['a fractional revision', block({ revision: 1.5 }), 'revision 1.5 is not a whole number'],
    ['a revision under 1', block({ revision: 0 }), 'revision 0 is under 1'],
    ['an author nobody is', block({ changed_by: 'npc' }), 'changed_by "npc" is not gm or player'],
    ['a time that is not a time', block({ changed_at: 'yesterday' }), 'changed_at "yesterday" is not an RFC 3339 time'],
    ['a missing time', without('changed_at'), 'changed_at "" is not an RFC 3339 time'],
    ['a portrait of a type it may not be', block({ portrait: { media_type: 'image/gif', data: base64(10) } }), 'portrait.media_type "image/gif" is not one of image/webp, image/png, image/jpeg'],
    ['a portrait that is not base64', block({ portrait: png('not base64!') }), 'portrait.data is not standard base64'],
    ['an empty portrait', block({ portrait: png('') }), 'portrait.data is not standard base64'],
    ['an oversized portrait', block({ portrait: png(base64(MAX_PORTRAIT_BYTES + 3)) }), `portrait.data is ${MAX_PORTRAIT_BYTES + 3} bytes, over the ${MAX_PORTRAIT_BYTES} a portrait may be`],
  ])('refuses %s, naming the field', (_, value, problem) => {
    expect(checkCharacter(value)).toBe(CHARACTER_PROBLEM + problem);
  });

  it('refuses a block that is not an object', () => {
    for (const value of [null, 'mira', 3, [], undefined]) expect(checkCharacter(value)).toBe(CHARACTER_PROBLEM + 'the character is not an object');
  });

  it('names every field at fault, in the order of the contract, joined by a semicolon', () => {
    expect(checkCharacter(block({ id: 'x', revision: 0, changed_by: 'npc' }))).toBe(
      CHARACTER_PROBLEM + 'id "x" is not a lowercase UUID; revision 0 is under 1; changed_by "npc" is not gm or player',
    );
  });
});

describe('the module entries', () => {
  it('passes the fixtures and an empty list', () => {
    expect(checkModules([])).toBeNull();
    expect(checkModules([{ id: 'wuxing', version: '1.0.0' }, { id: 'example-module', version: '0.1.0' }])).toBeNull();
  });

  it.each([
    ['a list that is not a list', {}, 'modules is not a list'],
    ['an entry that is not an object', ['wuxing'], 'modules[0] is not an object'],
    ['an id that is not lowercase', [{ id: 'Wuxing', version: '1' }], 'modules[0].id "Wuxing" does not match ^[a-z0-9][a-z0-9_-]*$'],
    ['a missing id', [{ version: '1' }], 'modules[0].id "" does not match ^[a-z0-9][a-z0-9_-]*$'],
    ['a version that is not a string', [{ id: 'wuxing', version: 1 }], 'modules[0].version 1 is not a string'],
  ])('refuses %s, naming the entry and the field', (_, value, problem) => {
    expect(checkModules(value)).toBe(MODULE_PROBLEM + problem);
  });

  it('names every entry at fault', () => {
    expect(checkModules([{ id: 'ok', version: '1' }, { id: 'No', version: 2 }])).toBe(
      MODULE_PROBLEM + 'modules[1].id "No" does not match ^[a-z0-9][a-z0-9_-]*$; modules[1].version 2 is not a string',
    );
  });
});
