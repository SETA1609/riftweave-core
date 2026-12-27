// See profile-switcher.md.
import { Component, PendingTasks, computed, inject } from '@angular/core';
import { Characters } from '../characters';
import { I18n } from '../i18n';
import { TranslatePipe } from '../translate-pipe';
import { type Option } from './select-field';

@Component({
  imports: [TranslatePipe],
  selector: 'rw-profile-switcher',
  styleUrl: './profile-switcher.css',
  templateUrl: './profile-switcher.html',
})
export class ProfileSwitcher {
  readonly characters = inject(Characters);
  private readonly i18n = inject(I18n);
  private readonly pending = inject(PendingTasks);

  readonly options = computed<Option[]>(() => {
    this.i18n.language();
    const entries = this.characters.list().map((saved): Option => ({ value: saved.character.id, label: this.i18n.translate('nav.character_option', { name: saved.character.name, level: saved.data.level }) }));
    return this.characters.current() === undefined ? [{ value: '', label: this.i18n.translate('nav.pick_character') }, ...entries] : entries;
  });

  readonly value = computed(() => this.characters.current()?.character_id ?? '');

  constructor() {
    void this.track(() => this.characters.load()).catch(() => undefined);
  }

  pick(event: Event): void {
    const id = (event.target as HTMLSelectElement).value;
    if (id === '') return;
    void this.track(() => this.characters.select(id)).catch(() => undefined);
  }

  private track(work: () => Promise<void>): Promise<void> {
    const done = this.pending.add();
    return work().finally(done);
  }
}
