// See combat-support.md.
import { Component, computed, effect, inject, signal } from '@angular/core';
import { AppContext } from '../context';
import { I18n } from '../i18n';
import { TranslatePipe } from '../translate-pipe';
import { OverwatchBlock } from './overwatch-block';
import { PhaseBlock } from '../modules/wuxing/phase-block';
import { WUXING_MODULE, loadWuxingWords } from '../modules/wuxing/load-words';
import { ShareBlock } from './share-block';
import { StanceBlock } from './stance-block';
import { SummonsBlock } from './summons-block';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

export const BLOCK = { Stance: 'stance', Overwatch: 'overwatch', Summons: 'command_summons', Share: 'share', Wuxing: 'wuxing' } as const;

/** A tab: its key, the locale key of its name (the wuxing one is the module's), and the module it belongs to when it is not core. */
const BLOCKS: readonly { key: string; label: string; module?: string }[] = [
  { key: BLOCK.Stance, label: 'combat_support.stance' }, { key: BLOCK.Overwatch, label: 'combat_support.overwatch' },
  { key: BLOCK.Summons, label: 'combat_support.command_summons' }, { key: BLOCK.Share, label: 'combat_support.share' },
  { key: BLOCK.Wuxing, label: 'wuxing.cycle', module: WUXING_MODULE },
];

@Component({
  imports: [OverwatchBlock, PhaseBlock, ShareBlock, StanceBlock, SummonsBlock, TranslatePipe],
  selector: 'rw-combat-support',
  styleUrl: './combat-support.css',
  templateUrl: './combat-support.html',
})
export class CombatSupport {
  private readonly context = inject(AppContext);
  readonly block = BLOCK;
  readonly picked = signal<string>(BLOCK.Stance);
  readonly blocks = computed(() => BLOCKS.filter((one) => !one.module || this.context.modules().includes(one.module)));
  readonly shown = computed(() => (this.blocks().some((one) => one.key === this.picked()) ? this.picked() : BLOCK.Stance));

  constructor() {
    const i18n = inject(I18n);
    i18n.register('combat_support', { en, de, es });
    // The tab's label is a wuxing word: fetched only once the module is on.
    effect(() => {
      if (this.context.modules().includes(WUXING_MODULE)) void loadWuxingWords(i18n);
    });
  }
}
