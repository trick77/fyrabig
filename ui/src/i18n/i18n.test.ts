import { afterEach, describe, expect, it, vi } from "vitest";
import { clean, parseDate } from "../entry/Inputs";
import { de } from "./de";
import { en } from "./en";
import { fr } from "./fr";
import {
  browserLanguage,
  initialLanguage,
  isLanguage,
  locale,
  setLanguage,
} from "./index";
import { it as italian } from "./it";

afterEach(() => vi.unstubAllGlobals());

const browser = (...languages: string[]) =>
  vi.stubGlobal("navigator", { languages, language: languages[0] });

// Every text of a catalog, with its path.
function texts(node: unknown, path = ""): [string, string][] {
  if (typeof node === "string") return [[path, node]];
  return Object.entries(node as object).flatMap(([k, v]) =>
    texts(v, path ? `${path}.${k}` : k),
  );
}

describe("languages", () => {
  it("takes the first of the browser's the app speaks", () => {
    browser("fr-CH", "de");
    expect(browserLanguage()).toBe("fr");
    browser("rm", "it-CH");
    expect(browserLanguage()).toBe("it");
    browser("pt-BR");
    expect(browserLanguage()).toBe("de");
  });

  it("prefers the choice made in this browser", () => {
    browser("en-GB");
    expect(initialLanguage()).toBe("en");
    setLanguage("it");
    expect(initialLanguage()).toBe("it");
    expect(document.documentElement.lang).toBe("it-CH");
    localStorage.setItem("ui-language", "xx");
    expect(initialLanguage()).toBe("en");
  });

  it("knows its own", () => {
    expect(isLanguage("fr")).toBe(true);
    expect(isLanguage("rm")).toBe(false);
    expect(isLanguage(undefined)).toBe(false);
    expect(locale("en")).toBe("en-CH");
    expect(locale("rm")).toBe("de-CH");
  });
});

describe("catalogs", () => {
  const source = texts(de);

  it.each([
    ["fr", fr],
    ["it", italian],
    ["en", en],
  ])("%s says everything German says, with the same placeholders", (_, c) => {
    const other = new Map(texts(c));
    for (const [path, text] of source) {
      const translated = other.get(path);
      expect(translated, path).toBeTruthy();
      const holes = (s: string) => (s.match(/\{\{\w+\}\}/g) ?? []).sort();
      expect(holes(translated!), path).toEqual(holes(text));
    }
  });

  it("writes German the Swiss way", () => {
    for (const [path, text] of source) expect(text, path).not.toContain("ß");
  });
});

describe("clean", () => {
  it("turns what a paste brings along into plain spaces", () => {
    expect(clean("  Eva ")).toBe("Eva");
    expect(clean("Jan\tMeier")).toBe("Jan Meier");
    expect(clean("Jan\r\n Meier\u0000")).toBe("Jan Meier");
    expect(clean(" \t ")).toBe("");
  });
});

describe("parseDate", () => {
  it("reads a real day in the years the form takes", () => {
    expect(parseDate("12", "03", "1968")).toBe("1968-03-12");
    expect(parseDate("1", "7", "1970")).toBe("1970-07-01");
    expect(parseDate("29", "02", "1968")).toBe("1968-02-29");
  });

  it("refuses everything else", () => {
    expect(parseDate("29", "02", "1969")).toBeNull();
    expect(parseDate("31", "04", "1968")).toBeNull();
    expect(parseDate("12", "13", "1968")).toBeNull();
    expect(parseDate("12", "03", "1929")).toBeNull();
    expect(parseDate("12", "03", "2011")).toBeNull();
    expect(parseDate("", "", "")).toBeNull();
    expect(parseDate("12", "03", "68")).toBeNull();
  });
});
