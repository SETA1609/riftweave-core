// See character-block.md.

/** The images a portrait may be (backend/cmd/riftweave/files, PortraitMediaTypes). */
export const PORTRAIT_MEDIA_TYPES = ['image/webp', 'image/png', 'image/jpeg'] as const;

/** The largest portrait, decoded: 256 KiB (backend/cmd/riftweave/files, MaxPortraitBytes). */
export const MAX_PORTRAIT_BYTES = 256 * 1024;

/** What every refusal of a character block starts with, as the CLI words it. */
export const CHARACTER_PROBLEM = "the character's sync fields do not match the contract: ";

/** What every refusal of a module entry starts with. */
export const MODULE_PROBLEM = 'the module entries do not match the contract: ';

/** Who may change a character (backend/cmd/riftweave/files, ChangedBy). */
const CHANGED_BY = ['gm', 'player'] as const;

/** A lowercase UUID, as the CLI's uuidPattern. */
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

/** A module id (backend/contract/file.json). */
const MODULE_ID = /^[a-z0-9][a-z0-9_-]*$/;

/** RFC 3339, the shape time.Parse(time.RFC3339) accepts on its fast path, comma or dot for the fraction. */
const RFC3339 = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:[.,](\d+))?(Z|[+-](\d{2}):(\d{2}))$/;

const DAYS_IN_MONTH = [0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31] as const;

const BASE64_BODY = /^[A-Za-z0-9+/]+$/;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** How a value is written into a refusal: strings quoted, numbers bare, a missing one the word undefined. */
function shown(value: unknown): string {
  switch (typeof value) {
    case 'string':
      return JSON.stringify(value);
    case 'number':
    case 'boolean':
    case 'bigint':
      return String(value);
    case 'undefined':
      return 'undefined';
    default: {
      const text = JSON.stringify(value);
      return text === undefined ? String(value) : text;
    }
  }
}

/** A string, or "" when the field was left out (Go's zero value). A present value of another type is the fault. */
function asString(value: unknown): { text: string } | { fault: string } {
  if (typeof value === 'string') return { text: value };
  if (value === undefined) return { text: '' };
  return { fault: `${shown(value)} is not a string` };
}

function daysInMonth(year: number, month: number): number {
  if (month === 2 && year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0)) return 29;
  return DAYS_IN_MONTH[month] ?? 0;
}

function isRfc3339(value: string): boolean {
  const match = RFC3339.exec(value);
  if (match === null) return false;
  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  const hour = Number(match[4]);
  const minute = Number(match[5]);
  const second = Number(match[6]);
  if (month < 1 || month > 12 || day < 1 || day > daysInMonth(year, month)) return false;
  if (hour > 23 || minute > 59 || second > 59) return false;
  if (match[8] === 'Z') return true;
  return Number(match[9]) <= 23 && Number(match[10]) <= 59;
}

/** The decoded length of standard base64, or null when it is empty or not that encoding. */
function decodedLength(data: string): number | null {
  if (data.length === 0 || data.length % 4 !== 0) return null;
  const pad = data.endsWith('==') ? 2 : data.endsWith('=') ? 1 : 0;
  const body = pad === 0 ? data : data.slice(0, -pad);
  if (!BASE64_BODY.test(body)) return null;
  return (data.length / 4) * 3 - pad;
}

function idProblem(value: unknown): string | null {
  const parsed = asString(value);
  if ('fault' in parsed) return `id ${parsed.fault}`;
  if (!UUID.test(parsed.text)) return `id ${JSON.stringify(parsed.text)} is not a lowercase UUID`;
  return null;
}

function nameProblem(value: unknown): string | null {
  const parsed = asString(value);
  if ('fault' in parsed) return `name ${parsed.fault}`;
  if (parsed.text === '') return 'name is empty';
  return null;
}

function revisionProblem(value: unknown): string | null {
  if (typeof value !== 'number' || !Number.isInteger(value)) return `revision ${shown(value)} is not a whole number`;
  if (value < 1) return `revision ${value} is under 1`;
  return null;
}

function changedByProblem(value: unknown): string | null {
  const parsed = asString(value);
  if ('fault' in parsed) return `changed_by ${parsed.fault}`;
  if (!(CHANGED_BY as readonly string[]).includes(parsed.text)) return `changed_by ${JSON.stringify(parsed.text)} is not gm or player`;
  return null;
}

function changedAtProblem(value: unknown): string | null {
  const parsed = asString(value);
  if ('fault' in parsed) return `changed_at ${parsed.fault}`;
  if (!isRfc3339(parsed.text)) return `changed_at ${JSON.stringify(parsed.text)} is not an RFC 3339 time`;
  return null;
}

function portraitProblems(value: unknown): string[] {
  if (value === undefined || value === null) return [];
  if (!isRecord(value)) return ['portrait is not an object'];
  const problems: string[] = [];
  const media = value['media_type'];
  const mediaText = typeof media === 'string' ? media : media === undefined ? '' : null;
  if (mediaText === null || !(PORTRAIT_MEDIA_TYPES as readonly string[]).includes(mediaText)) {
    const written = mediaText === null ? shown(media) : JSON.stringify(mediaText);
    problems.push(`portrait.media_type ${written} is not one of ${PORTRAIT_MEDIA_TYPES.join(', ')}`);
  }
  const data = value['data'];
  if (typeof data !== 'string') {
    problems.push('portrait.data is not standard base64');
  } else {
    const decoded = decodedLength(data);
    if (decoded === null) problems.push('portrait.data is not standard base64');
    else if (decoded > MAX_PORTRAIT_BYTES) problems.push(`portrait.data is ${decoded} bytes, over the ${MAX_PORTRAIT_BYTES} a portrait may be`);
  }
  return problems;
}

function sentence(prefix: string, problems: readonly string[]): string | null {
  return problems.length === 0 ? null : prefix + problems.join('; ');
}

/** Null when the file's `character` block is valid, else the one sentence that names every field at fault. */
export function checkCharacter(value: unknown): string | null {
  if (!isRecord(value)) return sentence(CHARACTER_PROBLEM, ['the character is not an object']);
  const problems = [
    idProblem(value['id']),
    nameProblem(value['name']),
    revisionProblem(value['revision']),
    changedByProblem(value['changed_by']),
    changedAtProblem(value['changed_at']),
    ...portraitProblems(value['portrait']),
  ].filter((problem): problem is string => problem !== null);
  return sentence(CHARACTER_PROBLEM, problems);
}

function moduleEntryProblems(entry: unknown, index: number): string[] {
  if (!isRecord(entry)) return [`modules[${index}] is not an object`];
  const problems: string[] = [];
  const id = entry['id'];
  const idText = typeof id === 'string' ? id : id === undefined ? '' : null;
  if (idText === null) problems.push(`modules[${index}].id ${shown(id)} is not a string`);
  else if (!MODULE_ID.test(idText)) problems.push(`modules[${index}].id ${JSON.stringify(idText)} does not match ${MODULE_ID.source}`);
  if (typeof entry['version'] !== 'string') problems.push(`modules[${index}].version ${shown(entry['version'])} is not a string`);
  return problems;
}

/** Null when the file's `modules` are valid, else the one sentence that names every entry's field at fault. */
export function checkModules(value: unknown): string | null {
  if (!Array.isArray(value)) return sentence(MODULE_PROBLEM, ['modules is not a list']);
  return sentence(MODULE_PROBLEM, value.flatMap(moduleEntryProblems));
}
