// See phase-badge.md.
import type { I18n } from '../../i18n';

/** The module's id (`manifest.json`). */
export const WUXING_MODULE = 'wuxing';

/** The words, fetched as their own chunk: a page that shows a wuxing label while the module is on calls this and never imports `words`. */
export async function loadWuxingWords(i18n: I18n): Promise<void> {
  i18n.registerLate('wuxing', (await import('./words')).default);
}
