// See record.md.
import { Component, input } from '@angular/core';
import { KeyValueList } from './key-value-list';
import { NotNumbersPipe, NumbersPipe } from './numbers.pipe';
import { StatGrid } from './stat-grid';

@Component({ imports: [KeyValueList, NotNumbersPipe, NumbersPipe, StatGrid], selector: 'rw-record', templateUrl: './record.html' })
export class RecordView {
  readonly entries = input.required<Readonly<Record<string, unknown>>>();

  /** Whether the record has an entry that is not a number. */
  hasRest(record: Readonly<Record<string, unknown>>): boolean {
    return Object.values(record).some((value) => typeof value !== 'number');
  }

  hasNumbers(record: Readonly<Record<string, unknown>>): boolean {
    return Object.values(record).some((value) => typeof value === 'number');
  }
}
