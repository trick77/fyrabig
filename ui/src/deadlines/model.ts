import type { Kind } from "../ahv/model";

// The codes the server lists (backend/internal/deadlines): the catalog holds
// a title, a text and the source for each.
export const DATED = [
  "ahv_earliest",
  "ahv_register",
  "ahv_apply",
  "ahv_start",
  "ahv_contributions",
  "ahv_reference",
  "ahv_defer",
  "ahv_call",
  "ahv_latest",
  "fund_earliest",
  "fund_latest",
  "3a_earliest",
  "3a_due",
  "3a_latest",
  "fz_earliest",
  "fz_due",
  "fz_latest",
] as const;
export const OPEN = [
  "ahv_forecast",
  "fund_capital",
  "fund_consent",
  "fz_consent",
] as const;
export type Code = (typeof DATED)[number] | (typeof OPEN)[number];

// What opens in its month rather than ends in it: once the month is over it
// is possible since then, not missed.
const OPENS: readonly string[] = [
  "ahv_earliest",
  "fund_earliest",
  "3a_earliest",
  "fz_earliest",
];
export const opens = (code: string): boolean => OPENS.includes(code);

// A code this version has a text for: a newer server may list more.
export const known = (code: string): code is Code =>
  (DATED as readonly string[]).includes(code) ||
  (OPEN as readonly string[]).includes(code);

export interface DatedEntry {
  code: string;
  // The month it falls in (YYYY-MM); until is there for a span of months.
  month: string;
  until?: string;
  past: boolean;
}

export interface PersonDeadlines {
  // The time the AHV dates follow, and whether drawing earlier or later is
  // worked out for the person at all.
  draw: Kind;
  flexible: boolean;
  dates: DatedEntry[];
  // What has no date here.
  open: string[];
}

export interface Deadlines {
  // The profile's revision it was read from.
  revision: number;
  // The month the server read it in.
  today: string;
  me?: PersonDeadlines;
  partner?: PersonDeadlines;
}
