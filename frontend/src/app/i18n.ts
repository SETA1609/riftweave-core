// See i18n.md.
import { DOCUMENT, Service, computed, effect, inject, signal } from '@angular/core';
import { type RouterStateSnapshot, TitleStrategy } from '@angular/router';
import i18next from 'i18next';
import abbrDe from '../../../backend/contract/locales/abbr/de.json';
import abbrEn from '../../../backend/contract/locales/abbr/en.json';
import abbrEs from '../../../backend/contract/locales/abbr/es.json';
import agentDe from '../locales/agent/de.json';
import agentEn from '../locales/agent/en.json';
import agentEs from '../locales/agent/es.json';
import appDe from '../../../backend/contract/locales/app/de.json';
import appEn from '../../../backend/contract/locales/app/en.json';
import appEs from '../../../backend/contract/locales/app/es.json';
import colorDe from '../../../backend/contract/locales/color/de.json';
import colorEn from '../../../backend/contract/locales/color/en.json';
import colorEs from '../../../backend/contract/locales/color/es.json';
import countDe from '../../../backend/contract/locales/count/de.json';
import countEn from '../../../backend/contract/locales/count/en.json';
import countEs from '../../../backend/contract/locales/count/es.json';
import languageDe from '../../../backend/contract/locales/language/de.json';
import languageEn from '../../../backend/contract/locales/language/en.json';
import languageEs from '../../../backend/contract/locales/language/es.json';
import menuDe from '../../../backend/contract/locales/menu/de.json';
import menuEn from '../../../backend/contract/locales/menu/en.json';
import menuEs from '../../../backend/contract/locales/menu/es.json';
import modulesDe from '../../../backend/contract/locales/modules/de.json';
import modulesEn from '../../../backend/contract/locales/modules/en.json';
import modulesEs from '../../../backend/contract/locales/modules/es.json';
import navDe from '../../../backend/contract/locales/nav/de.json';
import navEn from '../../../backend/contract/locales/nav/en.json';
import navEs from '../../../backend/contract/locales/nav/es.json';
import networkDe from '../../../backend/contract/locales/network/de.json';
import networkEn from '../../../backend/contract/locales/network/en.json';
import networkEs from '../../../backend/contract/locales/network/es.json';
import screenDe from '../../../backend/contract/locales/screen/de.json';
import screenEn from '../../../backend/contract/locales/screen/en.json';
import screenEs from '../../../backend/contract/locales/screen/es.json';
import settingsDe from '../../../backend/contract/locales/settings/de.json';
import settingsEn from '../../../backend/contract/locales/settings/en.json';
import settingsEs from '../../../backend/contract/locales/settings/es.json';
import themeDe from '../../../backend/contract/locales/theme/de.json';
import themeEn from '../../../backend/contract/locales/theme/en.json';
import themeEs from '../../../backend/contract/locales/theme/es.json';
import { AppContext, FALLBACK_LANGUAGE, offeredLanguage } from './context';

/** An area's words in every offered language. */
export type Bundles = Readonly<Record<'en' | 'de' | 'es', object>>;

/** The shared areas, which several screens read; a page's own area is registered by the page. */
const SHARED: Readonly<Record<string, Bundles>> = {
  abbr: { en: abbrEn, de: abbrDe, es: abbrEs },
  app: { en: appEn, de: appDe, es: appEs },
  color: { en: colorEn, de: colorDe, es: colorEs },
  count: { en: countEn, de: countDe, es: countEs },
  language: { en: languageEn, de: languageDe, es: languageEs },
  menu: { en: menuEn, de: menuDe, es: menuEs },
  modules: { en: modulesEn, de: modulesDe, es: modulesEs },
  nav: { en: navEn, de: navDe, es: navEs },
  network: { en: networkEn, de: networkDe, es: networkEs },
  screen: { en: screenEn, de: screenDe, es: screenEs },
  settings: { en: settingsEn, de: settingsDe, es: settingsEs },
  theme: { en: themeEn, de: themeDe, es: themeEs },
};
export const SHARED_AREAS: readonly string[] = Object.keys(SHARED);

/** The confirmation panel's words, bundled at start so the shell can show them (FE_S01_24). */
const BUNDLED: Readonly<Record<string, Bundles>> = {
  agent: { en: agentEn, de: agentDe, es: agentEs },
};
const LOADED: Readonly<Record<string, Bundles>> = { ...SHARED, ...BUNDLED };

/** i18next's resources for one language: every loaded area under its name. */
function translation(language: keyof Bundles) {
  return { translation: Object.fromEntries(Object.keys(LOADED).map((area) => [area, LOADED[area][language]])) };
}

const RESOURCES = { en: translation('en'), de: translation('de'), es: translation('es') };
/** The one namespace: an area is a top-level key in it, so a template's key does not change. */
const NAMESPACE = 'translation';

export type Values = Readonly<Record<string, string | number>>;
/** Something a screen says: a locale key and its values, translated where it shows, so it follows the language. */
export type Said = { readonly key: string; readonly values?: Values };

@Service()
export class I18n {
  private readonly context = inject(AppContext);
  private readonly document = inject(DOCUMENT);
  private readonly instance = i18next.createInstance();
  readonly language = computed(() => offeredLanguage(this.context.locale()) ?? FALLBACK_LANGUAGE);

  constructor() {
    void this.instance.init({ resources: RESOURCES, lng: this.language(), fallbackLng: FALLBACK_LANGUAGE, initAsync: false, interpolation: { escapeValue: false } });
    effect(() => {
      const language = this.language();
      void this.instance.changeLanguage(language);
      this.document.documentElement.lang = language;
    });
  }

  private readonly registered = new Set<string>();
  /** Counts the areas added after the first render (`registerLate`); `translate` reads it, so a template re-renders when words arrive. */
  private readonly late = signal(0);

  /** Add a page's own area, once, before its template first renders. */
  register(area: string, bundles: Bundles): void {
    if (this.registered.has(area)) return;
    this.registered.add(area);
    for (const [language, words] of Object.entries(bundles)) this.instance.addResourceBundle(language, NAMESPACE, { [area]: words }, true, true);
  }

  /** An area that arrives after its template renders (a module's words, fetched when it is turned on): adds it, then tells the templates. */
  registerLate(area: string, bundles: Bundles): void {
    this.register(area, bundles);
    this.late.update((count) => count + 1);
  }

  /** A name from a locale key, or `fallback` when the language has none (a module's own condition). */
  translateOr(key: string, fallback: string): string {
    return this.instance.exists(key, { lng: this.language() }) ? this.translate(key) : fallback;
  }

  translate(key: string, values: Values = {}): string {
    this.late();
    return this.instance.t(key, { ...values, lng: this.language() }) as string;
  }
}

@Service()
export class TranslatedTitle extends TitleStrategy {
  private readonly i18n = inject(I18n);
  private readonly document = inject(DOCUMENT);
  private key = '';

  constructor() {
    super();
    effect(() => {
      this.i18n.language();
      if (this.key) this.document.title = this.i18n.translate(this.key);
    });
  }

  override updateTitle(snapshot: RouterStateSnapshot): void {
    this.key = this.buildTitle(snapshot) ?? '';
    if (this.key) this.document.title = this.i18n.translate(this.key);
  }
}
