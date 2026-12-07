// See conditions-panel.md.
import { Pipe, type PipeTransform, inject } from '@angular/core';
import { I18n } from '../i18n';

/** A condition's name in the language, as the name of the state ("Poison"), not its key; a key with no entry shows as it is. */
@Pipe({ name: 'conditionName', pure: false })
export class ConditionNamePipe implements PipeTransform {
  private readonly i18n = inject(I18n);

  transform(key: string): string {
    return this.i18n.translateOr(`play_sheet.condition.${key}`, key);
  }
}
