// The AHV pension drawn earlier or later: what the household enters and
// what the server works out of it (backend/internal/ahv). Nothing is
// computed here.

export type Kind = "early" | "reference" | "late";
export const KINDS: Kind[] = ["early", "reference", "late"];

// AhvPerson is what one person entered; a pension of 0 is one not entered
// yet.
export interface AhvPerson {
  // The monthly pension at the reference age, as the forecast names it.
  pension: number;
  // Months before and after the reference age the earlier and the later
  // variant start.
  early: number;
  late: number;
  // The variant the household's sum is worked out with; unset means the
  // reference age.
  choice?: Kind;
}

export interface AhvInputs {
  me?: AhvPerson;
  partner?: AhvPerson;
}

// The spans the law allows (AHVG Art. 39 and 40, see backend/internal/ahv),
// and the server's bound on the amount: a typing error, not law.
export const EARLY = { min: 1, max: 24 };
export const LATE = { min: 12, max: 60 };
export const MAX_MONTHLY = 10_000;

// The widest span to start with: it shows how far the pension can move.
export const NO_PERSON: AhvPerson = {
  pension: 0,
  early: EARLY.max,
  late: LATE.max,
};

export type AhvPatch = {
  me?: Partial<AhvPerson>;
  partner?: Partial<AhvPerson>;
};

// patched is the inputs with a change applied.
export function patched(
  inputs: AhvInputs | undefined,
  { me, partner }: AhvPatch,
): AhvInputs {
  const next: AhvInputs = { ...inputs };
  if (me) next.me = { ...(inputs?.me ?? NO_PERSON), ...me };
  if (partner) next.partner = { ...(inputs?.partner ?? NO_PERSON), ...partner };
  return next;
}

export interface Age {
  years: number;
  months: number;
}

export interface Variant {
  kind: Kind;
  // The age reached before the first pension is paid, and the month it is
  // paid for (YYYY-MM).
  age: Age;
  from: string;
  // Reduction (negative) or supplement in per mille of the pension.
  rate: number;
  monthly: number;
  // Counts the 13th pension.
  yearly: number;
  // The age from which drawing later has paid more in total; unset when
  // that never happens.
  even?: Age;
}

export interface PersonResult {
  reference: Age;
  from: string;
  // Whether drawing earlier and later is worked out, and why not.
  flexible: boolean;
  reason?: "transition" | "former";
  variants?: Variant[];
}

export interface Phase {
  from: string;
  me: number;
  partner: number;
  sum: number;
}

export interface Household {
  // The most a couple's two pensions may come to a month; 0 without one.
  ceiling: number;
  capped: boolean;
  phases: Phase[];
  monthly: number;
  yearly: number;
}

export interface Forecast {
  // The profile's revision it was worked out from.
  revision: number;
  // The year the law's amounts are taken from, and the highest pension then.
  year: number;
  maximum: number;
  me?: PersonResult;
  partner?: PersonResult;
  household?: Household;
  // What the pension funds pay a year in the chosen mix, if entered, and
  // that with the household's AHV pensions of a year.
  fund?: number;
  total?: number;
}

// monthName shows "2031-04" as the month and year in the language shown.
export function monthName(locale: string, month: string): string {
  const [y, m] = month.split("-").map(Number);
  return new Intl.DateTimeFormat(locale, {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(y, m - 1, 1)));
}

// rateText shows per mille as a percentage with one decimal, unsigned.
export const rateText = (locale: string, rate: number): string =>
  new Intl.NumberFormat(locale, {
    style: "percent",
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(Math.abs(rate) / 1000);
