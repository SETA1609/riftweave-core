// See play.md.
import { inject } from '@angular/core';
import { Router, type CanActivateFn, type UrlTree } from '@angular/router';
import { Characters } from './characters';
import { Play } from './play';
import { Saves } from './saves';

export const profileGuard: CanActivateFn = async (_route, state): Promise<boolean | UrlTree> => {
  const characters = inject(Characters);
  const saves = inject(Saves);
  const play = inject(Play);
  const router = inject(Router);
  await characters.load().catch(() => undefined);
  const profile = characters.current()?.character_id;
  const hasProfile = profile !== undefined && characters.list().some((saved) => saved.character.id === profile);
  const chosen = saves.chosen();
  if (hasProfile || (chosen !== null && chosen.profile === profile)) {
    return true;
  }
  play.returnTo = state.url;
  return router.createUrlTree(['/play/pick_character']);
};
