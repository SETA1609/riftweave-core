// See gm-world.md.
import { Component, inject, signal } from '@angular/core';
import { API, type CatalogInput } from '../api';
import { Block, listed } from '../combat-support/support';
import data from '../../../../ruleset/data/loot/core.json';
import { TextField } from '../ui/text-field';
import { Roster, type Entry } from './roster';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { NumberField } from '../ui/number-field';

export const MONSTERS = 'monsters';
export const MONSTER_PREFIX = 'core:monster/';

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, Roster, TextField, TranslatePipe],
  selector: 'rw-loot-block',
  styleUrl: './gm-world.css',
  templateUrl: './loot-block.html',
})
export class LootBlock extends Block {
  private readonly catalog = inject(API);
  readonly command = 'loot';
  readonly rows = signal<readonly Entry[]>(data.tables.map((row) => ({ key: row.key, label: row.label })));
  readonly picked = signal(data.tables[0].key);
  readonly rolls = signal('50');
  readonly luck = signal(0);
  readonly ready: Promise<void> = this.listMonsters();

  private async listMonsters(): Promise<void> {
    try {
      const answer = await this.catalog.catalog({ operation: 'list', collection: MONSTERS } as CatalogInput);
      const monsters = (answer.rows ?? []).map((row) => ({ key: row.ref, label: (row.row as { label?: string }).label ?? row.ref }));
      this.rows.update((tables) => [...tables, ...monsters]);
    } catch (failure) {
      this.answer.error.set(String(failure));
    }
  }

  request(): Record<string, unknown> {
    const source = this.picked().startsWith(MONSTER_PREFIX) ? { monster: this.picked() } : { table: this.picked() };
    return { ...source, rolls: listed(this.rolls()).map(Number), actor: { attributes: { lck: this.luck() } } };
  }
}
