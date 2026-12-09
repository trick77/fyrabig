// Pension or capital: what the household enters and what the server works
// out of it (backend/internal/pension). Nothing is computed here.

// Statement is what one person's pension fund statement projects; a 0 is a
// field not entered yet.
export interface Statement {
  age: number;
  capital: number;
  pension: number;
}

export interface PensionInputs {
  me?: Statement;
  partner?: Statement;
  // The mix's part drawn as capital, in percent.
  share: number;
  // Assumed yearly return on drawn capital, in basis points (150 = 1.5 %).
  return: number;
}

export const DEFAULTS: PensionInputs = { share: 50, return: 0 };
export const NO_STATEMENT: Statement = { age: 0, capital: 0, pension: 0 };

export interface Variant {
  share: number;
  pension: number;
  capital: number;
  // The first age at which the capital no longer covers a full year of the
  // pension given up for it; 0 without capital or when it never runs out.
  lasts: number;
  forever: boolean;
}

export interface PersonResult {
  // The pension as a part of the savings, in basis points.
  rate: number;
  variants: Variant[];
}

export interface Total {
  share: number;
  pension: number;
  capital: number;
}

export interface Comparison {
  // The profile's revision it was worked out from.
  revision: number;
  me?: PersonResult;
  partner?: PersonResult;
  household?: Total[];
}

// The server's bounds (backend/internal/profile): typing errors, not law.
export const AGE = { min: 50, max: 75 };
export const MAX_AMOUNT = 100_000_000;
export const MAX_RETURN = 1000;
export const SHARE = { min: 5, max: 95, step: 5 };

// Grouping marks and spaces of any kind, as people copy amounts from paper.
const GROUPING = /[\s'’`´]/g;

// parseWhole reads a whole number within bounds; "" is 0 (not entered), null
// is not a number in range.
export function parseWhole(text: string, max: number, min = 0): number | null {
  const s = text.replace(GROUPING, "");
  if (s === "") return 0;
  if (!/^\d+$/.test(s)) return null;
  const n = Number(s);
  return n >= min && n <= max ? n : null;
}

// parseReturn reads a percentage with up to two decimals, comma or point,
// as basis points; "" is 0.
export function parseReturn(text: string): number | null {
  const s = text.replace(GROUPING, "").replace("%", "").replace(",", ".");
  if (s === "") return 0;
  if (!/^\d+(\.\d{1,2})?$/.test(s)) return null;
  const bp = Math.round(Number(s) * 100);
  return bp <= MAX_RETURN ? bp : null;
}

export const francs = (locale: string, n: number): string =>
  `CHF ${new Intl.NumberFormat(locale, { maximumFractionDigits: 0 }).format(n)}`;

export const whole = (locale: string, n: number): string =>
  n
    ? new Intl.NumberFormat(locale, { maximumFractionDigits: 0 }).format(n)
    : "";

// percent shows basis points with as many decimals as they need, at most two.
export const percent = (locale: string, bp: number, decimals = 2): string =>
  new Intl.NumberFormat(locale, {
    style: "percent",
    minimumFractionDigits: decimals,
    maximumFractionDigits: 2,
  }).format(bp / 10000);

export const returnText = (locale: string, bp: number): string =>
  new Intl.NumberFormat(locale, { maximumFractionDigits: 2 }).format(bp / 100);
