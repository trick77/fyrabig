import { describe, expect, it } from "vitest";
import i18n from "../i18n";
import { COUPLE } from "../test/server";
import { date, questionText, short, shown, stationAnswers } from "./format";
import { type Answers, question } from "./questions";

const t = i18n.t;
const couple = COUPLE.answers;
const alone: Answers = {
  name: "Eva",
  household: "single",
  inventory: { me: ["pk", "home"] },
  docs: { me: [] },
  concerns: [],
};

describe("shown", () => {
  it("shows dates the Swiss way", () => {
    expect(date("1968-03-12")).toBe("12.03.1968");
    expect(shown(t, question("birth"), couple)).toBe("12.03.1968");
  });

  it("names codes in the language shown", async () => {
    expect(shown(t, question("canton"), couple)).toBe("Bern");
    expect(shown(t, question("household"), couple)).toBe(
      "Zu zweit, verheiratet",
    );
    await i18n.changeLanguage("fr");
    expect(shown(i18n.t, question("canton"), couple)).toBe("Berne");
    expect(shown(i18n.t, question("name"), couple)).toBe("Jan");
  });

  it("says whose answer the partner's is", () => {
    expect(shown(t, question("work2"), couple)).toBe("Maria: Selbständig");
    expect(shown(t, question("when2"), couple)).toBe(
      "Maria: Weiss ich noch nicht",
    );
    expect(shown(t, question("pensum2"), couple)).toBe("50 bis 70 %");
  });

  it("lists ticks per person for a couple", () => {
    expect(shown(t, question("inventory"), couple)).toBe(
      "Jan: Pensionskasse, Säule 3a · Maria: Lebensversicherung · Gemeinsam: Wohneigentum",
    );
    expect(shown(t, question("docs"), couple)).toBe(
      "Jan: Vorsorgeausweis der Pensionskasse · Gemeinsam: Letzte Steuererklärung",
    );
  });

  it("lists them plainly for someone alone, and says when there are none", () => {
    expect(shown(t, question("inventory"), alone)).toBe(
      "Pensionskasse, Wohneigentum",
    );
    expect(shown(t, question("docs"), alone)).toBe("Noch keine");
    expect(shown(t, question("concerns"), alone)).toBe("Nichts Bestimmtes");
    expect(shown(t, question("concerns"), couple)).toBe("Rente oder Kapital?");
  });

  it("is empty for a question not answered", () => {
    expect(shown(t, question("canton"), alone)).toBe("");
  });
});

describe("questionText", () => {
  it("addresses the couple where both are asked", () => {
    expect(questionText(t, question("inventory"), couple)).toMatch(/habt ihr/);
    expect(questionText(t, question("inventory"), alone)).toMatch(/hast du/);
  });

  it("uses the names given", () => {
    expect(questionText(t, question("partnerBirth"), couple)).toBe(
      "Und wann ist Maria geboren?",
    );
    expect(questionText(t, question("when"), couple)).toMatch(/, Jan\?/);
  });

  it("asks someone without a job about the pension, not the job", () => {
    const when = question("when");
    const when2 = question("when2");
    expect(questionText(t, when, couple)).toMatch(/aufhören zu arbeiten/);
    expect(questionText(t, when2, couple)).toBe("Und Maria?");
    const one = { ...couple, work2: "none" };
    expect(questionText(t, when2, one)).toBe(
      "Und Maria: Wann soll die AHV-Rente beginnen?",
    );
    const other = { ...couple, work: "none" };
    expect(questionText(t, when, other)).toMatch(/AHV-Rente beziehen, Jan\?/);
    expect(questionText(t, when2, other)).toBe(
      "Und Maria: Wann soll die Erwerbsarbeit enden?",
    );
    const both = { ...other, work2: "none" };
    expect(questionText(t, when2, both)).toBe("Und Maria?");
    // Not after a question that is open again.
    expect(questionText(t, when2, { ...both, when: undefined })).toBe(
      "Und Maria: Wann soll die AHV-Rente beginnen?",
    );
  });

  it("says which timing an answer is when read back", () => {
    const one = { ...couple, work2: "none", when2: "later" };
    expect(shown(t, question("when"), one)).toBe("Zum Referenzalter");
    expect(shown(t, question("when2"), one)).toBe("Maria: Später (AHV-Rente)");
  });
});

describe("short", () => {
  it("says each station in a few words", () => {
    expect(short(t, "name", couple)).toBe("Jan");
    expect(short(t, "birth", couple)).toBe("1968");
    expect(short(t, "household", couple)).toBe("zu zweit, mit Maria");
    expect(short(t, "household", { household: "married" })).toBe("zu zweit");
    expect(short(t, "household", alone)).toBe("allein");
    expect(short(t, "canton", couple)).toBe("Bern");
    expect(short(t, "work", couple)).toBe("Angestellt, 100 %");
    expect(short(t, "work", { work: "none" })).toBe(
      "Zurzeit nicht erwerbstätig",
    );
    expect(short(t, "when", couple)).toBe("Zum Referenzalter");
    expect(short(t, "inventory", couple)).toBe("4 angekreuzt");
    expect(short(t, "docs", couple)).toBe("2 von 11 vorhanden");
    expect(short(t, "concerns", couple)).toBe("1 Thema");
    expect(short(t, "concerns", alone)).toBe("0 Themen");
  });
});

describe("stationAnswers", () => {
  it("joins everything a station holds", () => {
    expect(stationAnswers(t, "household", couple)).toBe(
      "Zu zweit, verheiratet · Maria · 01.07.1970 · Frau",
    );
    expect(stationAnswers(t, "birth", couple)).toBe("12.03.1968 · Mann");
    expect(stationAnswers(t, "work", couple)).toBe(
      "Angestellt · 100 % · Maria: Selbständig · 50 bis 70 %",
    );
  });
});
