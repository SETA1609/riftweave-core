// The app's one door to the core (docs/backend/frontend.md#the-client): over HTTP when an API base
// URL is built in, else through the core compiled to WebAssembly in the page. Both follow the
// contract, so every type still comes from the server's OpenAPI document (src/api/openapi.d.ts,
// `npm run generate`); nothing here is a rule.
import { InjectionToken, inject } from '@angular/core';
import createClient from 'openapi-fetch';
import type { components, paths } from '../api/openapi';
import { ENVIRONMENT } from './environment';
import { AppContext } from './context';
import { pageSource, startCore, type Core } from './wasm';

type Json<T> = T extends { content: { 'application/json': infer Body } } ? Body : never;
type Post<Path extends keyof paths> = paths[Path] extends { post: infer Operation } ? Operation : never;
type Input<Path extends keyof paths> = Post<Path> extends { requestBody?: infer Body } ? Json<NonNullable<Body>> : never;
type Output<Path extends keyof paths> = Post<Path> extends { responses: { 200: infer Ok } } ? Json<Ok> : never;

export type StoredActor = components['schemas']['stored_actor'];
export type Session = components['schemas']['session'];
export type Attributes = components['schemas']['attributes'];
export type PrintInput = Input<'/v1/commands/print'>;
export type DerivedInput = Input<'/v1/commands/derived'>['actor'];
export type CombatInput = Input<'/v1/commands/combat'>;
export type CombatResult = Output<'/v1/commands/combat'>;
export type SessionStep = components['schemas']['session_step'];
export type ResolutionInput = Input<'/v1/commands/resolution'>;
export type ResolutionResult = Output<'/v1/commands/resolution'>;
export type AttackSequenceInput = Input<'/v1/commands/attack_sequence'>;
export type AttackSequenceResult = Output<'/v1/commands/attack_sequence'>;
export type AmmunitionInput = Input<'/v1/commands/ammunition'>;
export type ActionsInput = Input<'/v1/commands/actions'>;
export type EncounterInput = Input<'/v1/commands/encounter'>;
export type EncounterResult = Output<'/v1/commands/encounter'>;
export type ActionMenuInput = Input<'/v1/commands/action_menu'>;
export type ActionMenuResult = Output<'/v1/commands/action_menu'>;
export type AuthorInput = Input<'/v1/commands/author'>;
export type AuthorResult = Output<'/v1/commands/author'>;
export type CatalogInput = Input<'/v1/commands/catalog'>;
export type CatalogResult = Output<'/v1/commands/catalog'>;
export type BestiaryInput = Input<'/v1/commands/bestiary'>;
export type BestiaryResult = Output<'/v1/commands/bestiary'>;
export type MonsterSheetInput = Input<'/v1/commands/monster_sheet'>;
export type MonsterSheetResult = Output<'/v1/commands/monster_sheet'>;
export type KnowledgeMark = components['schemas']['knowledge_mark'];

/** One POST of the API: its path and body in, its result out, or an Error with the refusal. */
export interface Transport {
  post(path: string, body: unknown): Promise<unknown>;
  /** Resolves once the transport can answer: at once over HTTP, after start-up in WebAssembly. */
  ready: Promise<void>;
}

/** The HTTP API at `baseUrl`: the server in a test, '' (the dev proxy) in the app. */
export function httpTransport(baseUrl: string): Transport {
  const client = createClient<paths>({ baseUrl });
  return {
    ready: Promise.resolve(),
    async post(path, body) {
      // openapi-fetch types each path; the generic wrapper only forwards the body and unwraps the result.
      const { data, error } = await (client.POST as (path: string, init: { body: unknown }) => Promise<{ data?: unknown; error?: unknown }>)(path, { body });
      if (error !== undefined) {
        throw new Error((error as { error?: string }).error ?? JSON.stringify(error));
      }
      return data;
    },
  };
}

/** The session endpoints, as the server maps them onto the session command's operation. */
const sessionOperations: Record<string, string> = { '/v1/sessions': 'start', '/v1/sessions/step': 'step', '/v1/sessions/replay': 'replay' };

/** The core in the page: each path becomes the command the server would run for it. */
export function wasmTransport(core: Promise<Core>): Transport {
  return {
    ready: core.then(() => undefined),
    async post(path, body) {
      const started = await core;
      const operation = sessionOperations[path];
      if (operation !== undefined) {
        return started.run('session', { ...(body as object), operation });
      }
      return started.run(path.replace(/^\/v1\/commands\//, ''), body);
    },
  };
}

/** The network setting (docs/backend/app-layout.md#settings-modules-and-network): `local` is the
 * build's own transport, the core in the page (or the API a dev build names); `server` sends every
 * command to the HTTP API at the URL. The choice is read on each call, so changing it switches at
 * once. */
export function switchableTransport(local: Transport, server: (url: string) => Transport, choose: () => { mode: string; url: string }): Transport {
  const servers = new Map<string, Transport>();
  return {
    ready: local.ready,
    post(path, body) {
      const { mode, url } = choose();
      if (mode !== 'server' || !url) return local.post(path, body);
      if (!servers.has(url)) servers.set(url, server(url));
      return servers.get(url)!.post(path, body);
    },
  };
}

/** The API over a transport, or over HTTP at a base URL. */
export function createApi(over: Transport | string) {
  const transport: Transport = typeof over === 'string' ? httpTransport(over) : over;

  async function post<Path extends keyof paths>(path: Path, body: Input<Path>): Promise<Output<Path>> {
    return (await transport.post(path, body)) as Output<Path>;
  }

  async function derived(actor: DerivedInput) {
    return post('/v1/commands/derived', { actor });
  }

  return {
    ready: transport.ready,
    derived,
    combat: (input: CombatInput) => post('/v1/commands/combat', input),
    attackSequence: (input: AttackSequenceInput) => post('/v1/commands/attack_sequence', input),
    ammunition: (input: AmmunitionInput) => post('/v1/commands/ammunition', input),
    actions: (input: ActionsInput) => post('/v1/commands/actions', input),
    resolution: (input: ResolutionInput) => post('/v1/commands/resolution', input),
    /** Start a fight's initiative order, or end the current turn (the encounter command, BE_S08_07). */
    encounter: (input: EncounterInput) => post('/v1/commands/encounter', input),
    /** What an actor can do on its turn and what each costs (the action_menu command, BE_S08_15). */
    actionMenu: (input: ActionMenuInput) => post('/v1/commands/action_menu', input),
    /** A printable page from the data (APP-11): its title and self-contained HTML. */
    print: (input: PrintInput) => post('/v1/commands/print', input),
    creation: (input: Input<'/v1/commands/creation'>) => post('/v1/commands/creation', input),

    /** A command whose screen builds its input from the contract's names; the core checks it. */
    command: async (name: string, input: Record<string, unknown>): Promise<Record<string, unknown>> => (await transport.post(`/v1/commands/${name}`, input)) as Record<string, unknown>,

    /** One skill off a sheet, written or at its start (progression's read_skill). */
    async readSkill(actor: StoredActor, key: string): Promise<number> {
      const { attributes, level, growth, skills } = actor;
      return (await post('/v1/commands/progression', { operation: 'read_skill', actor: { attributes, level, growth, skills }, read: key } as never) as { value: number }).value;
    },

    /** A new stored actor at level 1 from the core (stored_actor's new, BE_S23_03): its pools start full. */
    async newCharacter(attributes: Attributes, tags: string[] = []): Promise<StoredActor> {
      return (await post('/v1/commands/stored_actor', { new: { attributes, tags } })).actor;
    },

    /** Check a stored actor against the contract (the stored_actor command); it comes back unchanged. */
    checkActor: (actor: StoredActor) => post('/v1/commands/stored_actor', { actor }),
    /** Check spell drafts as the author command does (APP-10). */
    author: (input: AuthorInput) => post('/v1/commands/author', input),
    /** List, filter, and read the rows of a collection (the catalog command, BE_S08_10). */
    catalog: (input: CatalogInput) => post('/v1/commands/catalog', input),
    /** Mark what the players know of a monster, or view the bestiary as the GM or a player (BE_S08_05). */
    bestiary: (input: BestiaryInput) => post('/v1/commands/bestiary', input),
    /** A monster's derived stats and skills from its row (the monster_sheet command). */
    monsterSheet: (input: MonsterSheetInput) => post('/v1/commands/monster_sheet', input),

    startSession: async (start: StoredActor): Promise<Session> => (await post('/v1/sessions', { start })).session,
    step: (session: Session, step: SessionStep) => post('/v1/sessions/step', { session, step }),
    replay: (session: Session) => post('/v1/sessions/replay', { session }),
  };
}

export type Api = ReturnType<typeof createApi>;

/** The API the screens share: the build's transport (HTTP when the build names an API, else
 * WebAssembly), or the server the network setting names. */
export const API = new InjectionToken<Api>('riftweave API', {
  providedIn: 'root',
  factory: () => {
    const context = inject(AppContext);
    const base = inject(ENVIRONMENT).api;
    const local: Transport = typeof base === 'string' ? httpTransport(base) : wasmTransport(startCore(pageSource));
    return createApi(switchableTransport(local, httpTransport, () => ({ mode: context.networkMode(), url: context.serverUrl() })));
  },
});
