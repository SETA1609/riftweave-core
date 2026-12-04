// See gm-world.md.
import { Component, inject } from '@angular/core';
import { I18n } from '../i18n';
import { HazardBlock } from './hazard-block';
import { LootBlock } from './loot-block';
import { TradeBlock } from './trade-block';
import de from './locales/de.json';
import en from './locales/en.json';
import es from './locales/es.json';

@Component({
  imports: [HazardBlock, LootBlock, TradeBlock],
  selector: 'rw-gm-world',
  styleUrl: './gm-world.css',
  templateUrl: './gm-world.html',
})
export class GmWorld {
  constructor() {
    inject(I18n).register('gm_world', { en, de, es });
  }
}
