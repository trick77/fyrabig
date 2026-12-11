// Taxes on capital withdrawals: what the household enters and what the
// server works out of it (backend/internal/tax). Nothing is computed here.

export type Owner = "me" | "partner";
// Pension fund, vested benefits, pillar 3a.
export const KINDS = ["pk", "fz", "3a"] as const;
export type Kind = (typeof KINDS)[number];
export const CONFESSIONS = [
  "reformed",
  "catholic",
  "christ_catholic",
  "none",
] as const;
export type Confession = (typeof CONFESSIONS)[number];

// Asset is one pot drawn as capital; a 0 is a field not entered yet.
export interface Asset {
  // A number of its own among the household's pots: what a change is
  // addressed to, whatever was added or removed in between.
  id: number;
  owner: Owner;
  kind: Kind;
  label?: string;
  amount: number;
  year: number;
}

export interface TaxInputs {
  // The BFS number of the municipality of residence.
  municipality?: number;
  confession?: Confession;
  partnerConfession?: Confession;
  // Lives with children and bears most of their upkeep: taxed alone, such a
  // person has the tariff of married couples.
  parent?: boolean;
  partnerParent?: boolean;
  assets: Asset[];
}

export const NO_INPUTS: TaxInputs = { assets: [] };

// added is the entries with one more pot, numbered past all there are.
export function added(inputs: TaxInputs, pot: Omit<Asset, "id">): TaxInputs {
  const id = Math.max(0, ...inputs.assets.map((x) => x.id)) + 1;
  return { ...inputs, assets: [...inputs.assets, { id, ...pot }] };
}

export interface Levels {
  federal: number;
  canton: number;
  municipality: number;
  church: number;
  total: number;
}

export interface Year extends Levels {
  year: number;
  amount: number;
}

export interface Variant extends Levels {
  years: Year[];
  amount: number;
}

export interface Taxes {
  // The profile's revision it was worked out from.
  revision: number;
  // The household's own years, and everything in the first of them; unset
  // until an asset has an amount and a year.
  plan?: Variant;
  together?: Variant;
  // Whether the canton's tariff is in, and the municipality's and churches'
  // multipliers: without them those taxes are not in the sums.
  cantonal: boolean;
  municipal: boolean;
  // Whether the church tax is in for everyone taxed: it needs the
  // multipliers and each one's confession.
  church: boolean;
  // The canton's churches levy no tax: the result has no line for it.
  churchless?: boolean;
  // A church of a chosen confession levies a tax on capital benefits that is
  // not on record: church is false then.
  unrecorded?: boolean;
  // The canton converts a benefit by the age and sex of whoever draws, and
  // one of them is not known: cantonal is false then.
  needsBirth?: boolean;
  // Parts of the municipality levy differently; the first is worked out, in
  // Vaud the commune's own figure without its fractions'.
  varies?: boolean;
  // The tax years the figures are of.
  editions: { federal: number; canton?: number; multipliers?: number };
}

export interface Municipality {
  number: number;
  name: string;
}

export interface Directory {
  // The day the official directory was read (YYYY-MM-DD).
  asOf: string;
  municipalities: Municipality[];
}

// The server's bounds (backend/internal/profile): typing errors, not law.
export const YEAR = { min: 2000, max: 2100 };
export const MAX_LABEL = 80;
export const MAX_ASSETS = 30;
