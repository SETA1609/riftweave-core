// See gm-world.md.
import { Component, signal } from '@angular/core';
import { Block, plain } from '../combat-support/support';
import data from '../../../../ruleset/data/economy/core.json';
import { SelectField } from '../ui/select-field';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from '../ui/alert';
import { Card } from '../ui/card';
import { KeyValueList } from '../ui/key-value-list';
import { NumberField } from '../ui/number-field';

export const TRADE = { Trade: 'trade', Convert: 'convert' } as const;
export const SIDE = { Buy: 'buy', Sell: 'sell' } as const;

@Component({
  imports: [Alert, Card, KeyValueList, NumberField, SelectField, TranslatePipe],
  selector: 'rw-trade-block',
  styleUrl: './gm-world.css',
  templateUrl: './trade-block.html',
})
export class TradeBlock extends Block {
  readonly command = 'economy';
  readonly operations = plain(Object.values(TRADE));
  readonly sides = plain(Object.values(SIDE));
  readonly units = plain(data.currency.denominations.map((row) => row.unit));
  readonly merchants = data.merchants.map((row) => ({ value: row.key, label: row.label }));
  readonly operation = signal<string>(TRADE.Trade);
  readonly side = signal<string>(SIDE.Buy);
  readonly merchant = signal(data.merchants[0].key);
  readonly quantity = signal(1);
  readonly unit = signal(data.currency.base);
  readonly barter = signal(0);
  readonly roll = signal(50);

  request(): Record<string, unknown> {
    const cost = { quantity: this.quantity(), unit: this.unit() };
    if (this.operation() === TRADE.Convert) return { operation: TRADE.Convert, cost };
    return {
      operation: TRADE.Trade,
      side: this.side(),
      merchant: this.merchant(),
      item_cost: cost,
      ...(this.barter() > 0 ? { barter: { skill_value: this.barter(), roll: this.roll() } } : {}),
    };
  }
}
