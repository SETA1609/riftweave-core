// See i18n.md.
import { DOCUMENT, Service, computed, effect, inject, signal } from '@angular/core';
import { type RouterStateSnapshot, TitleStrategy } from '@angular/router';
import i18next from 'i18next';
import abbrDe from '../locales/abbr/de.json';
import abbrEn from '../locales/abbr/en.json';
import abbrEs from '../locales/abbr/es.json';
import appDe from '../locales/app/de.json';
import appEn from '../locales/app/en.json';
import appEs from '../locales/app/es.json';
import colorDe from '../locales/color/de.json';
import colorEn from '../locales/color/en.json';
import colorEs from '../locales/color/es.json';
import languageDe from '../locales/language/de.json';
import languageEn from '../locales/language/en.json';
import languageEs from '../locales/language/es.json';
import menuDe from '../locales/menu/de.json';
import menuEn from '../locales/menu/en.json';
import menuEs from '../locales/menu/es.json';
import modulesDe from '../locales/modules/de.json';
import modulesEn from '../locales/modules/en.json';
import modulesEs from '../locales/modules/es.json';
import navDe from '../locales/nav/de.json';
import navEn from '../locales/nav/en.json';
import navEs from '../locales/nav/es.json';
import networkDe from '../locales/network/de.json';
import networkEn from '../locales/network/en.json';
import networkEs from '../locales/network/es.json';
import screenDe from '../locales/screen/de.json';
import screenEn from '../locales/screen/en.json';
import screenEs from '../locales/screen/es.json';
import settingsDe from '../locales/settings/de.json';
import settingsEn from '../locales/settings/en.json';
import settingsEs from '../locales/settings/es.json';
import themeDe from '../locales/theme/de.json';
import themeEn from '../locales/theme/en.json';
import themeEs from '../locales/theme/es.json';
import { AppContext, FALLBACK_LANGUAGE, offeredLanguage } from './context';

/** An area's words in every offered language. */
export type Bundles = Readonly<Record<'en' | 'de' | 'es', object>>;

/** The shared areas, which several screens read; a page's own area is registered by the page. */
const SHARED: Readonly<Record<string, Bundles>> = {
  abbr: { en: abbrEn, de: abbrDe, es: abbrEs },
  app: { en: appEn, de: appDe, es: appEs },
  color: { en: colorEn, de: colorDe, es: colorEs },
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

/** i18next's resources for one language: every shared area under its name. */
function translation(language: keyof Bundles) {
  return { translation: Object.fromEntries(SHARED_AREAS.map((area) => [area, SHARED[area][language]])) };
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
