// The routes (docs/backend/app-layout.md): the menus of backend/contract/menu.json, each a menu grid,
// and one route per screen. A route's data sets the component's inputs; its title is a locale key
// (TranslatedTitle in i18n.ts), except the game's name.
import type { Routes } from '@angular/router';
import { Attack } from './attack';
import { Bestiary } from './bestiary/bestiary';
import { MonsterPage } from './bestiary/monster-page';
import { Compendium } from './compendium/compendium';
import { Encounter } from './encounter/encounter';
import { CharacterPage } from './character-page';
import { CharacterList } from './character-list';
import { Creation } from './creation/creation';
import { CombatSupport } from './combat-support/combat-support';
import { GmWorld } from './gm-world/gm-world';
import { Items } from './items/items';
import { FileImport } from './file-import';
import { PickCharacter } from './pick-character';
import { PlaySheet } from './play-sheet/play-sheet';
import { profileGuard } from './profile-guard';
import { SpellbookPage } from './play-sheet/spellbook-page';
import { Playthrough } from './playthrough';
import { Resolution } from './resolution';
import { SavedGames } from './saved-games';
import { SettingsScreens } from './settings-screens';
import { Sheet } from './sheet';
import { Spells } from './spells';
import { MenuGrid } from './ui/menu-grid';
import { unsavedWorkGuard } from './unsaved-work-guard';

export const routes: Routes = [
  { path: '', component: MenuGrid, data: { parent: 'main' }, title: 'Riftweave' },
  { path: 'characters', component: CharacterList, title: 'menu.characters' },
  { path: 'characters/:id', component: CharacterPage, title: 'menu.characters' },
  { path: 'settings', component: SettingsScreens, data: { section: 'settings' }, title: 'menu.settings' },
  { path: 'modules', component: SettingsScreens, data: { section: 'modules' }, title: 'menu.modules' },
  { path: 'network', component: SettingsScreens, data: { section: 'network' }, title: 'menu.network' },
  { path: 'import', component: FileImport, title: 'menu.import' },
  { path: 'play', component: MenuGrid, data: { parent: 'start' }, title: 'menu.start' },
  { path: 'play/gm_tools', component: MenuGrid, data: { parent: 'gm_tools' }, title: 'menu.gm_tools' },
  { path: 'play/character_creation', component: Creation, title: 'menu.character_creation' },
  { path: 'play/quick_sheet', component: Sheet, title: 'menu.quick_sheet', canDeactivate: [unsavedWorkGuard] },
  { path: 'play/character', component: PlaySheet, title: 'menu.character', canActivate: [profileGuard] },
  { path: 'play/pick_character', component: PickCharacter, title: 'menu.character' },
  { path: 'play/spellbook', component: SpellbookPage, title: 'menu.spellbook', canActivate: [profileGuard] },
  { path: 'play/skill_resolution', component: Resolution, title: 'menu.skill_resolution' },
  { path: 'play/spell_creation', component: Spells, title: 'menu.spell_creation' },
  { path: 'play/saved_games', component: SavedGames, title: 'menu.saved_games' },
  { path: 'play/attack', component: Attack, title: 'menu.attack', canActivate: [profileGuard] },
  { path: 'play/gm_world', component: GmWorld, title: 'menu.gm_world' },
  { path: 'play/combat_support', component: CombatSupport, title: 'menu.combat_support' },
  { path: 'play/bestiary', component: Bestiary, title: 'menu.bestiary' },
  { path: 'play/bestiary/:monster', component: MonsterPage, title: 'menu.bestiary' },
  { path: 'play/compendium', component: Compendium, title: 'menu.compendium' },
  { path: 'play/items', component: Items, title: 'menu.items' },
  { path: 'play/playthrough', component: Playthrough, title: 'menu.playthrough' },
  { path: 'play/encounter_tracker', component: Encounter, title: 'menu.encounter_tracker' },
  { path: '**', redirectTo: '' },
];
