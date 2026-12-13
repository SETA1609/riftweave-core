// The monster page (FE_S08_21): see monster-page.md.
import { Component, computed, effect, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { Title } from '@angular/platform-browser';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { faSkull } from '@fortawesome/free-solid-svg-icons';
import { API, type MonsterSheetResult } from '../api';
import { AppContext } from '../context';
import { I18n } from '../i18n';
import { Saves } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { Card } from '../ui/card';
import { EntityCard, type EntityNumber } from '../ui/entity-card';
import { RecordView } from '../ui/record';
import { SelectField, type Option } from '../ui/select-field';
import { BESTIARY, CATALOG, GM_VIEWER, MONSTERS, SHOWS, TABLE_VIEWER, refOf, sheetInput, type Entry, type MonsterRow } from './bestiary';
import entityDe from '../../locales/entity/de.json';
import entityEn from '../../locales/entity/en.json';
import entityEs from '../../locales/entity/es.json';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const MONSTER_PARAM = 'monster';
/** What the page shows of a monster row beyond its sheet, in this order. */
export const ROW_PARTS = ['attacks', 'reactions', 'loot'] as const;

@Component({
  imports: [Card, EntityCard, RecordView, RouterLink, SelectField, TranslatePipe],
  selector: 'rw-monster-page',
  styleUrl: './monster-page.css',
  templateUrl: './monster-page.html',
})
export class MonsterPage {
  constructor() {
    const i18n = inject(I18n);
    i18n.register('entity', { en: entityEn, de: entityDe, es: entityEs });
    i18n.register('bestiary', { en, de, es });
    effect(() => void this.load(refOf(this.param()?.get(MONSTER_PARAM) ?? ''), this.viewer()));
  }

  private readonly api = inject(API);
  private readonly context = inject(AppContext);
  private readonly saves = inject(Saves);
  private readonly title = inject(Title);
  private readonly route = inject(ActivatedRoute);

  readonly param = toSignal(this.route.paramMap, { initialValue: this.route.snapshot.paramMap });
  readonly viewer = signal(GM_VIEWER);
  readonly viewerOptions: readonly Option[] = [{ value: GM_VIEWER, label: 'GM' }, { value: TABLE_VIEWER, label: TABLE_VIEWER }];
  readonly state = signal<'loading' | 'missing' | 'shown'>('loading');
  readonly entry = signal<Entry | null>(null);
  readonly row = signal<MonsterRow | null>(null);
  readonly sheet = signal<MonsterSheetResult | null>(null);
  readonly silhouette = faSkull;

  readonly name = computed(() => String(this.row()?.label ?? this.entry()?.label ?? ''));
  readonly full = computed(() => this.entry()?.shows === SHOWS.Full);
  readonly extra = computed(() => Object.fromEntries(ROW_PARTS.filter((part) => this.row()?.[part] !== undefined).map((part) => [part, this.row()?.[part]])));
  readonly numbers = computed<EntityNumber[] | null>(() => {
    const sheet = this.sheet() as Record<string, number> | null;
    return sheet ? (['hp', 'ap', 'initiative'] as const).map((key) => ({ label: `abbr.${key}`, value: sheet[key] })) : null;
  });

  /** The monster by the key in the URL, as the viewer sees it: its row and sheet when it shows in full, only its name otherwise. */
  private async load(ref: string, viewer: string): Promise<void> {
    this.state.set('loading');
    try {
      const got = await this.api.catalog({ operation: CATALOG.Get, collection: MONSTERS, ref });
      const found = got?.row?.row as MonsterRow | undefined;
      if (!found) return void this.state.set('missing');
      const viewed = await this.api.bestiary({
        operation: BESTIARY.View,
        knowledge: this.saves.current()?.session.bestiary?.knowledge ?? [],
        monsters: [ref],
        players_see_only_known: this.context.playersSeeOnlyKnown(),
        ...(viewer ? { player: viewer } : {}),
      });
      const entry = (viewed.entries ?? [])[0] as Entry | undefined;
      this.entry.set(entry ?? null);
      const full = entry?.shows === SHOWS.Full;
      this.row.set(full ? found : null);
      this.sheet.set(full ? await this.api.monsterSheet(sheetInput(found)) : null);
      this.title.setTitle(this.name() || String(found.label ?? ref));
      this.state.set('shown');
    } catch {
      this.state.set('missing');
    }
  }
}
