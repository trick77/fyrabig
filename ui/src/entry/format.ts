// How answers read in the chosen language: codes become the catalog's names,
// free text (names) stays as typed.

import type { TFunction } from "i18next";
import {
  type Answers,
  type Groups,
  type GroupId,
  type Key,
  type Question,
  type Station,
  answered,
  groups,
  idle,
  offered,
  paired,
  question,
  ticked,
  visible,
} from "./questions";

// Between the parts of one answer line.
export const SEP = " · ";

// date shows an ISO date the Swiss way, 12.03.1968, in every language.
export function date(iso: string): string {
  const [y, m, d] = iso.split("-");
  return `${d}.${m}.${y}`;
}

export const optionName = (t: TFunction, q: Question, code: string): string =>
  t(`opt.${q.optionSet}.${code}`);

// groupTitle names a group of a groups question: the people by their names.
export function groupTitle(t: TFunction, a: Answers, id: GroupId): string {
  if (!paired(a)) return "";
  if (id === "me") return a.name ?? "";
  if (id === "partner") return a.partnerName ?? "";
  return t("common.shared");
}

// questionText is the question as asked.
export function questionText(t: TFunction, q: Question, a: Answers): string {
  const vars = { name: a.name, partner: a.partnerName };
  if (q.kind === "groups" && paired(a)) return t(`q.${q.key}.textPair`, vars);
  if (q.key === "when" && idle(q, a)) return t("q.when.textIdle", vars);
  // "And Maria?" only reads right after the same question, answered.
  const first = question("when");
  if (
    q.key === "when2" &&
    (idle(q, a) !== idle(first, a) || !answered(a, first))
  ) {
    return t(idle(q, a) ? "q.when2.textIdle" : "q.when2.textWork", vars);
  }
  return t(`q.${q.key}.text`, vars);
}

// shown is an answer as the household reads it back.
export function shown(t: TFunction, q: Question, a: Answers): string {
  const v = a[q.key];
  if (v == null) return "";
  switch (q.kind) {
    case "date":
      return date(v as string);
    case "select":
      return optionName(t, q, v as string);
    case "single": {
      const option = optionName(t, q, v as string);
      // Read back without its question, a timing has to say what it is of.
      const name = idle(q, a) ? t("short.pension", { answer: option }) : option;
      // The partner's answers carry the name: they sit next to one's own.
      return q.key === "work2" || q.key === "when2"
        ? `${a.partnerName}: ${name}`
        : name;
    }
    case "multi": {
      const names = (v as string[]).map((c) => optionName(t, q, c));
      return names.length ? names.join(", ") : t(`q.${q.key}.none`);
    }
    case "groups": {
      const parts = groups(q, a).flatMap((g) => {
        const names = g.options
          .filter((o) => ((v as Groups)[g.id] ?? []).includes(o))
          .map((o) => optionName(t, q, o));
        if (!names.length) return [];
        const title = groupTitle(t, a, g.id);
        return [(title ? `${title}: ` : "") + names.join(", ")];
      });
      return parts.length ? parts.join(SEP) : t(`q.${q.key}.none`);
    }
    default:
      return v as string;
  }
}

// stationAnswers is everything a station holds, for the overview.
export function stationAnswers(t: TFunction, s: Station, a: Answers): string {
  return visible(a)
    .filter((q) => q.station === s)
    .map((q) => shown(t, q, a))
    .filter(Boolean)
    .join(SEP);
}

// short is a station's answer in a few words, for the progress rail.
export function short(t: TFunction, s: Station, a: Answers): string {
  const name = (key: Key) => {
    const v = a[key] as string | undefined;
    return v ? optionName(t, question(key), v) : "";
  };
  switch (s) {
    case "name":
      return a.name ?? "";
    case "birth":
      return (a.birth ?? "").slice(0, 4);
    case "household":
      if (!paired(a)) return t("short.single");
      return a.partnerName
        ? t("short.pairedWith", { partner: a.partnerName })
        : t("short.paired");
    case "canton":
      return name("canton");
    case "work":
      return [name("work"), name("pensum")].filter(Boolean).join(", ");
    case "when":
      return name("when");
    case "inventory":
      return t("short.ticked", { n: ticked(question("inventory"), a) });
    case "docs": {
      const q = question("docs");
      return t("short.docs", { n: ticked(q, a), total: offered(q, a) });
    }
    case "concerns":
      return t("short.topics", { count: a.concerns?.length ?? 0 });
  }
}
