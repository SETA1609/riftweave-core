// See numbers.pipe.md.
import { Pipe, type PipeTransform } from '@angular/core';

type Record_ = Readonly<Record<string, unknown>>;

function pick(record: Record_, numbers: boolean): Record<string, unknown> {
  return Object.fromEntries(Object.entries(record).filter(([, value]) => (typeof value === 'number') === numbers));
}

@Pipe({ name: 'numbers' })
export class NumbersPipe implements PipeTransform {
  transform(record: Record_): Record<string, number> {
    return pick(record, true) as Record<string, number>;
  }
}

@Pipe({ name: 'notNumbers' })
export class NotNumbersPipe implements PipeTransform {
  transform(record: Record_): Record<string, unknown> {
    return pick(record, false);
  }
}
