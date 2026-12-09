import i18n from "i18next";
import { initReactI18next } from "react-i18next";

import { de } from "./de";
import { en } from "./en";
import { fr } from "./fr";
import { it } from "./it";

export const LANGUAGES = ["de", "fr", "it", "en"] as const;
export type Language = (typeof LANGUAGES)[number];

// The last choice, so a reload does not flash another language before the
// profile is back. The profile holds the same choice for other browsers.
const STORAGE_KEY = "ui-language";

export function isLanguage(v: unknown): v is Language {
  return LANGUAGES.includes(v as Language);
}

// browserLanguage is the first of the browser's languages the app speaks
// ("fr-CH" is fr), German when none is.
export function browserLanguage(): Language {
  const wanted =
    typeof navigator === "undefined"
      ? []
      : (navigator.languages ?? [navigator.language]);
  for (const tag of wanted) {
    const base = tag.toLowerCase().split("-")[0];
    if (isLanguage(base)) return base;
  }
  return "de";
}

export function initialLanguage(): Language {
  let stored: string | null = null;
  try {
    stored = localStorage.getItem(STORAGE_KEY);
  } catch {
    // No storage (private mode): the browser's language decides.
  }
  return isLanguage(stored) ? stored : browserLanguage();
}

// setLanguage switches the UI and remembers the choice in this browser.
// Storing it in the profile is the caller's.
export function setLanguage(language: Language): void {
  void i18n.changeLanguage(language);
  try {
    localStorage.setItem(STORAGE_KEY, language);
  } catch {
    // The language still applies to this page.
  }
  document.documentElement.lang = locale(language);
}

// locale is the Swiss variant of a language, for dates and numbers.
export function locale(language: string): string {
  return `${isLanguage(language) ? language : "de"}-CH`;
}

const start = initialLanguage();
void i18n.use(initReactI18next).init({
  resources: {
    de: { translation: de },
    fr: { translation: fr },
    it: { translation: it },
    en: { translation: en },
  },
  lng: start,
  fallbackLng: "de",
  // React escapes what it renders.
  interpolation: { escapeValue: false },
});
document.documentElement.lang = locale(start);

export default i18n;
