// The GM's hazards, loot, and trade screen (FE_S28_07): the roster's search, and the input each
// block sends.
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { API } from '../api';
import { HazardBlock } from './hazard-block';
import { LootBlock } from './loot-block';
import { matching } from './roster';
import { TradeBlock } from './trade-block';

describe("the GM's world blocks", () => {
  const sent: [string, unknown][] = [];

  beforeEach(() => {
    sent.length = 0;
    TestBed.configureTestingModule({ providers: [{ provide: API, useValue: {
      command: async (name: string, input: unknown) => (sent.push([name, input]), {}),
      catalog: async () => ({ rows: [{ ref: 'core:monster/zombie', row: { label: 'Zombie' } }] }),
    } }] });
  });

  const block = <T>(type: new () => T) => TestBed.createComponent(type).componentInstance;

  it('search the roster by label or key', () => {
    const rows = [{ key: 'pit_trap', label: 'Pit Trap' }, { key: 'thin_ice', label: 'Thin Ice' }];
    expect(matching(rows, 'ice').map((row) => row.key)).toEqual(['thin_ice']);
    expect(matching(rows, 'pit_').map((row) => row.key)).toEqual(['pit_trap']);
    expect(matching(rows, '')).toEqual(rows);
  });

  it('trigger the picked hazard with the typed rolls', async () => {
    const hazard = block(HazardBlock);
    hazard.picked.set('dart_trap');
    hazard.operation.set('trigger');
    hazard.skill.set('evasion');
    hazard.value.set(30);
    hazard.roll.set(50);
    hazard.damageRoll.set(3);
    await hazard.send();
    expect(sent).toEqual([['hazard', { hazard: 'dart_trap', operation: 'trigger', actor: { skills: { evasion: 30 }, attributes: { lck: 0 } }, roll: 50, damage_roll: 3 }]]);
  });

  it('roll a table, or a monster listed by the catalog', async () => {
    const loot = block(LootBlock);
    await loot.ready;
    expect(loot.rows().map((row) => row.key)).toContain('core:monster/zombie');
    loot.picked.set('bandit_purse');
    loot.rolls.set('10');
    await loot.send();
    loot.picked.set('core:monster/zombie');
    loot.rolls.set('95');
    await loot.send();
    expect(sent).toEqual([
      ['loot', { table: 'bandit_purse', rolls: [10], actor: { attributes: { lck: 0 } } }],
      ['loot', { monster: 'core:monster/zombie', rolls: [95], actor: { attributes: { lck: 0 } } }],
    ]);
  });

  it('price a bartered trade, and convert a cost', async () => {
    const trade = block(TradeBlock);
    trade.quantity.set(2);
    trade.unit.set('gold');
    trade.barter.set(60);
    trade.roll.set(20);
    await trade.send();
    trade.operation.set('convert');
    await trade.send();
    expect(sent).toEqual([
      ['economy', { operation: 'trade', side: 'buy', merchant: 'general_store', item_cost: { quantity: 2, unit: 'gold' }, barter: { skill_value: 60, roll: 20 } }],
      ['economy', { operation: 'convert', cost: { quantity: 2, unit: 'gold' } }],
    ]);
  });
});
