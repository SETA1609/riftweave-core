// See creation.md.
import { Service, inject, signal } from '@angular/core';
import { API, type CatalogInput } from '../api';
import { OPERATION, STEP, type Check, type Draft } from './flow';

export const COLLECTION = { Races: 'races', Backgrounds: 'backgrounds', Skills: 'skills', Features: 'features' } as const;
export const PERK_TYPE = 'perk';
const AT_ONCE = 8;

export type Row = { ref: string; label: string; description?: string; type?: string };

@Service()
export class CreationOptions {
  private readonly api = inject(API);
  readonly rows = signal<ReadonlyMap<string, Row>>(new Map());

  async load(): Promise<void> {
    const listed = await Promise.all(
      Object.values(COLLECTION).map((collection) => this.api.catalog({ operation: 'list', collection } as CatalogInput)),
    );
    const all = listed.flatMap((answer) => answer.rows ?? []).map((entry) => [entry.ref, { ...(entry.row as unknown as Row), ref: entry.ref }] as const);
    this.rows.set(new Map(all));
  }

  perkRows(): Row[] {
    return [...this.rows().values()].filter((row) => row.type === PERK_TYPE);
  }

  /** The perks the core takes as this draft's starting perk. */
  async eligible(draft: Draft): Promise<Row[]> {
    const perks = this.perkRows();
    const found: Row[] = [];
    for (let at = 0; at < perks.length; at += AT_ONCE) {
      const batch = perks.slice(at, at + AT_ONCE);
      const checks = await Promise.all(
        batch.map(async (perk) => (await this.api.creation({ operation: OPERATION.Check, draft: { ...draft, perks: [perk.ref] } } as never)) as unknown as Check),
      );
      found.push(...batch.filter((_, index) => checks[index].steps.find((one) => one.step === STEP.Perks)?.messages.length === 0));
    }
    return found;
  }
}
