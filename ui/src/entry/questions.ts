// The entry conversation's questions and their flow, without any rendering:
// which question comes when, what an answer invalidates, how far along the
// household is. The server holds the same codes (backend/internal/profile).

import type { AhvInputs } from "../ahv/model";
import type { Language } from "../i18n";
import type { PensionInputs } from "../pension/model";
import type { TaxInputs } from "../taxes/model";

export type GroupId = "me" | "partner" | "shared";

export interface Groups {
  me: string[];
  partner?: string[];
  shared?: string[];
}

export interface Answers {
  name?: string;
  birth?: string;
  sex?: string;
  household?: string;
  partnerName?: string;
  partnerBirth?: string;
  partnerSex?: string;
  canton?: string;
  work?: string;
  pensum?: string;
  work2?: string;
  pensum2?: string;
  when?: string;
  when2?: string;
  inventory?: Groups;
  docs?: Groups;
  concerns?: string[];
}

export interface Profile {
  // How often the server has saved it, 0 for none yet. A save sends it back;
  // the server refuses one made from an older copy.
  revision: number;
  language: Language | "";
  started: boolean;
  completed: boolean;
  answers: Answers;
  // The figures for pension or capital; unset until something is entered.
  pension?: PensionInputs;
  // The entries for the AHV pension; unset until something is entered.
  ahv?: AhvInputs;
  // Where the household lives and what it draws as capital when; unset
  // until something is entered.
  tax?: TaxInputs;
}

export const EMPTY: Profile = {
  revision: 0,
  language: "",
  started: false,
  completed: false,
  answers: {},
};

// canonical is a value with its keys in order and the unset ones gone, so
// that two copies of one document serialize alike.
const canonical = (v: unknown): unknown => {
  if (Array.isArray(v)) return v.map(canonical);
  if (v === null || typeof v !== "object") return v;
  const o = v as Record<string, unknown>;
  // An empty list counts as unset: the server leaves a group's out.
  const unset = (x: unknown) => x == null || (Array.isArray(x) && !x.length);
  return Object.fromEntries(
    Object.keys(o)
      .filter((k) => !unset(o[k]))
      .sort()
      .map((k) => [k, canonical(o[k])]),
  );
};

// sameDocument tells whether two profiles hold the same, whatever their
// revisions.
export const sameDocument = (a: Profile, b: Profile): boolean =>
  JSON.stringify(canonical({ ...a, revision: 0 })) ===
  JSON.stringify(canonical({ ...b, revision: 0 }));

export type Key = keyof Answers;
export type Value = string | string[] | Groups;

// One entry of the progress rail; a station may hold several questions.
export const STATIONS = [
  "name",
  "birth",
  "household",
  "canton",
  "work",
  "when",
  "inventory",
  "docs",
  "concerns",
] as const;
export type Station = (typeof STATIONS)[number];

// Asked for the AHV: the reference age of women born up to 1969 has rules of
// its own (backend/internal/ahv).
export const SEXES = ["female", "male"];
export const HOUSEHOLDS = ["single", "married", "registered", "unmarried"];
export const WORKS = ["employed", "self_employed", "both", "none"];
export const PENSUMS = ["100", "80-90", "50-70", "under-50"];
export const WHENS = ["early", "regular", "later", "gradual"];
// Offered apart from the others, as the way out of a question.
export const WHEN_UNKNOWN = "unknown";
export const CANTONS = [
  "AG",
  "AI",
  "AR",
  "BE",
  "BL",
  "BS",
  "FR",
  "GE",
  "GL",
  "GR",
  "JU",
  "LU",
  "NE",
  "NW",
  "OW",
  "SG",
  "SH",
  "SO",
  "SZ",
  "TG",
  "TI",
  "UR",
  "VD",
  "VS",
  "ZG",
  "ZH",
];
// Pension assets and their documents always belong to one person; home,
// savings and the tax return to the household (groups: not the tax return
// of an unmarried couple).
export const INVENTORY_PERSON = ["pk", "fz", "3a", "life"];
export const INVENTORY_SHARED = ["home", "savings"];
export const DOCS_PERSON = [
  "pk_statement",
  "pk_rules",
  "ahv_account",
  "ahv_forecast",
  "3a_statements",
];
export const DOCS_SHARED = ["tax_return"];
export const DOCS = [...DOCS_PERSON, ...DOCS_SHARED];
// Which documents a topic's calculations will need. A first guess to show
// what is missing; each calculation settles its own list when it is built.
export const CONCERNS: { id: string; needs: string[] }[] = [
  { id: "enough", needs: ["pk_statement", "ahv_forecast"] },
  { id: "form", needs: ["pk_statement", "pk_rules"] },
  { id: "early", needs: ["pk_rules", "ahv_forecast"] },
  { id: "taxes", needs: ["pk_statement", "3a_statements", "tax_return"] },
  { id: "partner", needs: ["pk_rules"] },
  { id: "deadlines", needs: ["pk_rules"] },
];

export type Kind = "text" | "date" | "select" | "single" | "groups" | "multi";

export interface Question {
  key: Key;
  station: Station;
  kind: Kind;
  // The codes on offer; their names are the catalog's opt.<optionSet>.<code>.
  options?: string[];
  optionSet?: string;
  // An option set apart from the others ("I don't know yet").
  quiet?: string;
  // Asked only when it holds.
  cond?: (a: Answers) => boolean;
}

export const paired = (a: Answers): boolean =>
  !!a.household && a.household !== "single";
// joint is a couple the law treats as one household: taxed together, one
// tax return. An unmarried couple is two people asked together, each with
// their own.
export const joint = (a: Answers): boolean =>
  a.household === "married" || a.household === "registered";
export const working = (work: string | undefined): boolean =>
  !!work && work !== "none";

export const QUESTIONS: Question[] = [
  { key: "name", station: "name", kind: "text" },
  { key: "birth", station: "birth", kind: "date" },
  {
    key: "sex",
    station: "birth",
    kind: "single",
    options: SEXES,
    optionSet: "sex",
  },
  {
    key: "household",
    station: "household",
    kind: "single",
    options: HOUSEHOLDS,
    optionSet: "household",
  },
  { key: "partnerName", station: "household", kind: "text", cond: paired },
  { key: "partnerBirth", station: "household", kind: "date", cond: paired },
  {
    key: "partnerSex",
    station: "household",
    kind: "single",
    options: SEXES,
    optionSet: "sex",
    cond: paired,
  },
  {
    key: "canton",
    station: "canton",
    kind: "select",
    options: CANTONS,
    optionSet: "canton",
  },
  {
    key: "work",
    station: "work",
    kind: "single",
    options: WORKS,
    optionSet: "work",
  },
  {
    key: "pensum",
    station: "work",
    kind: "single",
    options: PENSUMS,
    optionSet: "pensum",
    cond: (a) => working(a.work),
  },
  {
    key: "work2",
    station: "work",
    kind: "single",
    options: WORKS,
    optionSet: "work",
    cond: paired,
  },
  {
    key: "pensum2",
    station: "work",
    kind: "single",
    options: PENSUMS,
    optionSet: "pensum",
    cond: (a) => paired(a) && working(a.work2),
  },
  {
    key: "when",
    station: "when",
    kind: "single",
    options: WHENS,
    optionSet: "when",
    quiet: WHEN_UNKNOWN,
  },
  {
    key: "when2",
    station: "when",
    kind: "single",
    options: WHENS,
    optionSet: "when",
    quiet: WHEN_UNKNOWN,
    cond: paired,
  },
  {
    key: "inventory",
    station: "inventory",
    kind: "groups",
    optionSet: "inventory",
  },
  { key: "docs", station: "docs", kind: "groups", optionSet: "docs" },
  {
    key: "concerns",
    station: "concerns",
    kind: "multi",
    options: CONCERNS.map((c) => c.id),
    optionSet: "concerns",
  },
];

export const question = (key: Key): Question =>
  QUESTIONS.find((q) => q.key === key)!;

// idle tells whether a timing question goes to someone without paid work.
// It is asked all the same, about the AHV pension instead of the job: early
// withdrawal and deferral depend on age, not on a job (AHV/IV leaflet 3.04
// "Flexibler Rentenbezug", https://www.ahv-iv.ch/p/3.04.d, read 2026-12).
export const idle = (q: Question, a: Answers): boolean =>
  (q.key === "when" && !working(a.work)) ||
  (q.key === "when2" && !working(a.work2));

// options is what a question offers this household: without a job there is
// no workload to reduce step by step.
export const options = (q: Question, a: Answers): string[] =>
  (q.options ?? []).filter((o) => !(o === "gradual" && idle(q, a)));

export const visible = (a: Answers): Question[] =>
  QUESTIONS.filter((q) => !q.cond || q.cond(a));

// null as well as undefined: the server sends neither, but a hand-edited
// document might.
// A choice counts only while it is still on offer: an answer stored before
// the question changed for this household is asked again.
export const answered = (a: Answers, q: Question): boolean => {
  const v = a[q.key];
  if (v == null) return false;
  return (
    q.kind !== "single" || v === q.quiet || options(q, a).includes(v as string)
  );
};

// active is the question to show a control for: the one being changed, else
// the first without an answer; none once all are answered.
export function active(a: Answers, editing: Key | null): Question | undefined {
  const shown = visible(a);
  // A question that no longer applies (its condition went with another
  // answer) cannot be changed.
  const edited = editing && shown.find((q) => q.key === editing);
  return edited || shown.find((q) => !answered(a, q));
}

export interface Group {
  id: GroupId;
  options: string[];
}

// groups is who a groups question asks: a couple each for themselves plus
// what they share, someone alone everything at once.
export function groups(q: Question, a: Answers): Group[] {
  const [person, shared] =
    q.key === "docs"
      ? [DOCS_PERSON, DOCS_SHARED]
      : [INVENTORY_PERSON, INVENTORY_SHARED];
  if (!paired(a)) return [{ id: "me", options: [...person, ...shared] }];
  // The tax return is the one thing here that is shared by law, not by
  // arrangement: without joint taxation there are two.
  if (q.key === "docs" && !joint(a)) {
    return [
      { id: "me", options: [...person, ...shared] },
      { id: "partner", options: [...person, ...shared] },
    ];
  }
  return [
    { id: "me", options: person },
    { id: "partner", options: person },
    { id: "shared", options: shared },
  ];
}

const PARTNER_KEYS: Key[] = [
  "partnerName",
  "partnerBirth",
  "partnerSex",
  "work2",
  "pensum2",
  "when2",
];

// answer returns the answers with one more given, and without those it makes
// meaningless.
export function answer(a: Answers, key: Key, value: Value): Answers {
  const next: Answers = { ...a, [key]: value };
  // Alone or as a couple changes who is asked: assets and documents are asked
  // again rather than guessed over.
  if (paired(next) !== paired(a)) {
    delete next.inventory;
    delete next.docs;
  } else if (joint(next) !== joint(a)) {
    // One tax return or two.
    delete next.docs;
  }
  if (!paired(next)) for (const k of PARTNER_KEYS) delete next[k];
  if (!working(next.work)) delete next.pensum;
  if (!working(next.work2)) delete next.pensum2;
  // With or without a job the timing question is another one (idle), so its
  // answer does not carry over.
  if (working(next.work) !== working(a.work)) delete next.when;
  if (working(next.work2) !== working(a.work2)) delete next.when2;
  return next;
}

export type StationState = "done" | "now" | "todo";

export function stationStates(
  a: Answers,
  started: boolean,
  editing: Key | null,
): StationState[] {
  const now = started ? active(a, editing)?.station : undefined;
  const shown = visible(a);
  return STATIONS.map((s) => {
    if (s === now) return "now";
    const done = shown
      .filter((q) => q.station === s)
      .every((q) => answered(a, q));
    return started && done ? "done" : "todo";
  });
}

// ticked counts what a groups answer holds among what is on offer now.
export function ticked(q: Question, a: Answers): number {
  const v = a[q.key] as Groups | undefined;
  return groups(q, a).reduce(
    (n, g) => n + g.options.filter((o) => (v?.[g.id] ?? []).includes(o)).length,
    0,
  );
}

export const offered = (q: Question, a: Answers): number =>
  groups(q, a).reduce((n, g) => n + g.options.length, 0);

export interface DocRow {
  doc: string;
  // Whose it is; "" for someone planning alone and for the household's own.
  who: GroupId | "";
  ok: boolean;
}

// docRows is one row per document and person.
export function docRows(a: Answers): DocRow[] {
  const q = question("docs");
  const couple = paired(a);
  return groups(q, a).flatMap((g) =>
    g.options.map((doc) => ({
      doc,
      who: couple && g.id !== "shared" ? g.id : ("" as const),
      ok: (a.docs?.[g.id] ?? []).includes(doc),
    })),
  );
}
