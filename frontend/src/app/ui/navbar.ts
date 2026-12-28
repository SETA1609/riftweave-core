// See navbar.md.
import { Component, ElementRef, computed, inject, signal } from '@angular/core';
import { RouterLink, RouterLinkActive } from '@angular/router';
import { FaIconComponent } from '@fortawesome/angular-fontawesome';
import { faGithub } from '@fortawesome/free-brands-svg-icons';
import { type IconDefinition, faBars, faCircle, faCube, faDragon, faFileImport, faIdBadge, faPrint, faWandMagicSparkles, faXmark } from '@fortawesome/free-solid-svg-icons';
import { API } from '../api';
import { PRINT_STATE, pages, sheetPrint } from '../files';
import { Saves } from '../saves';
import { TranslatePipe } from '../translate-pipe';
import { Alert } from './alert';
import { LanguageSelect } from './language-select';
import { MENU, type MenuEntry, pathOf } from './menu-grid';
import { ProfileSwitcher } from './profile-switcher';
import { ThemeToggle } from './theme-toggle';

export const REPOSITORY_URL = 'https://github.com/SETA1609/riftweave-core';
export const NAV_MENU_ID = 'rw-navbar-menu';
export const MAIN_MENU = 'main';
export const IMPORT_ENTRY = 'import';
export const SHEET_ENTRY = 'character_creation';

const VIEW_ICONS: Readonly<Record<string, IconDefinition>> = {
  [SHEET_ENTRY]: faIdBadge,
  spell_creation: faWandMagicSparkles,
  bestiary: faDragon,
};

export type View = { readonly key: string; readonly path: string; readonly icon: IconDefinition; readonly line: string | null };

export function navViews(entries: readonly MenuEntry[]): View[] {
  return entries
    .filter((entry) => entry.nav && !entry.issue)
    .map((entry) => ({ key: entry.key, path: pathOf(entry.key), icon: VIEW_ICONS[entry.key] ?? faCircle, line: entry.key in VIEW_ICONS ? `nav.view_${entry.key}` : null }));
}

/** The rules this build ships (angular.json `define`). */
declare const RIFTWEAVE_RULES_VERSION: string;

@Component({
  imports: [Alert, FaIconComponent, LanguageSelect, ProfileSwitcher, RouterLink, RouterLinkActive, ThemeToggle, TranslatePipe],
  selector: 'rw-navbar',
  styleUrl: './navbar.css',
  templateUrl: './navbar.html',
  host: { '(document:click)': 'outside($event)', '(keydown.escape)': 'escape($event)' },
})
export class Navbar {
  private readonly element = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly saves = inject(Saves);
  private readonly api = inject(API);
  readonly github = faGithub;
  readonly bars = faBars;
  readonly cross = faXmark;
  readonly cube = faCube;
  readonly importIcon = faFileImport;
  readonly printIcon = faPrint;
  readonly repository = REPOSITORY_URL;
  readonly menuId = NAV_MENU_ID;
  readonly sheetEntry = SHEET_ENTRY;
  readonly rulesVersion = RIFTWEAVE_RULES_VERSION;
  readonly views = navViews(MENU);
  readonly others = MENU.filter((entry) => entry.parent === MAIN_MENU && !entry.issue && !entry.nav && entry.key !== IMPORT_ENTRY).map((entry) => ({ key: entry.key, path: pathOf(entry.key) }));
  readonly importPath = pathOf(IMPORT_ENTRY);
  readonly playing = computed(() => this.saves.current()?.name ?? null);
  readonly open = signal(false);
  readonly error = signal('');

  toggle(): void {
    this.open.update((open) => !open);
  }

  close(): void {
    this.open.set(false);
  }

  outside(event: Event): void {
    if (!this.element.nativeElement.contains(event.target as Node)) this.open.set(false);
  }

  escape(event: Event): void {
    if (!this.open()) return;
    this.open.set(false);
    event.stopPropagation();
  }

  async print(): Promise<void> {
    const current = this.saves.current();
    if (current === null) return;
    this.error.set('');
    try {
      pages.print((await this.api.print(sheetPrint(current.session.actor, PRINT_STATE.Current))).html);
    } catch (failure) {
      this.error.set(String(failure));
    }
  }
}
