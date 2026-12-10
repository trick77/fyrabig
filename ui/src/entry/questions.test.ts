import { describe, expect, it } from "vitest";
import { COUPLE } from "../test/server";
import {
  type Answers,
  STATIONS,
  active,
  answer,
  docRows,
  groups,
  idle,
  offered,
  options,
  question,
  sameDocument,
  stationStates,
  ticked,
  visible,
} from "./questions";

const keys = (a: Answers) => visible(a).map((q) => q.key);
const couple = COUPLE.answers;

describe("visible", () => {
  it("asks someone alone nothing about a partner", () => {
    expect(keys({ household: "single", work: "employed" })).toEqual([
      "name",
      "birth",
      "sex",
      "household",
      "canton",
      "work",
      "pensum",
      "when",
      "inventory",
      "docs",
      "concerns",
    ]);
  });

  it("asks a couple for both, each as far as they work", () => {
    expect(keys(couple)).toContain("pensum2");
    expect(keys(couple)).toContain("when2");
    const idle = { ...couple, work2: "none" };
    expect(keys(idle)).toContain("work2");
    expect(keys(idle)).not.toContain("pensum2");
  });

  it("asks the timing of someone not working too, without the gradual way", () => {
    const none = { ...couple, work2: "none" };
    expect(keys(none)).toContain("when2");
    expect(idle(question("when2"), none)).toBe(true);
    expect(options(question("when2"), none)).toEqual([
      "early",
      "regular",
      "later",
    ]);
    expect(idle(question("when"), none)).toBe(false);
    expect(options(question("when"), none)).toContain("gradual");
  });

  it("skips the workload of someone not working", () => {
    expect(keys({ household: "single", work: "none" })).not.toContain("pensum");
  });
});

describe("active", () => {
  it("is the first question without an answer", () => {
    expect(active({}, null)?.key).toBe("name");
    const a = { name: "Jan", birth: "1968-03-12" };
    expect(active(a, null)?.key).toBe("sex");
    expect(active({ ...a, sex: "male" }, null)?.key).toBe("household");
    // A partner is asked the same, right after the date of birth.
    const pair = { ...couple, partnerSex: undefined };
    expect(active(pair, null)?.key).toBe("partnerSex");
    expect(active(couple, null)).toBeUndefined();
  });

  it("is the one being changed, whatever is answered", () => {
    expect(active(couple, "canton")?.key).toBe("canton");
  });

  it("does not change an answer that no longer applies", () => {
    const alone = answer(couple, "household", "single");
    expect(active(alone, "pensum2")?.key).toBe("inventory");
  });

  it("takes an empty list for an answer", () => {
    expect(active({ ...couple, concerns: [] }, null)).toBeUndefined();
  });
});

describe("answer", () => {
  it("keeps the other answers", () => {
    const next = answer(couple, "canton", "ZH");
    expect(next).toEqual({ ...couple, canton: "ZH" });
    expect(couple.canton).toBe("BE");
  });

  it("drops the partner and asks assets and documents again when a couple becomes one", () => {
    const next = answer(couple, "household", "single");
    expect(next.partnerName).toBeUndefined();
    expect(next.partnerBirth).toBeUndefined();
    expect(next.partnerSex).toBeUndefined();
    expect(next.work2).toBeUndefined();
    expect(next.pensum2).toBeUndefined();
    expect(next.when2).toBeUndefined();
    expect(next.inventory).toBeUndefined();
    expect(next.docs).toBeUndefined();
    expect(next.concerns).toEqual(["form"]);
    expect(active(next, null)?.key).toBe("inventory");
  });

  it("asks assets and documents again when one becomes a couple", () => {
    const alone = answer(couple, "household", "single");
    const full = { ...alone, inventory: { me: ["pk"] }, docs: { me: [] } };
    const next = answer(full, "household", "unmarried");
    expect(next.inventory).toBeUndefined();
    expect(active(next, null)?.key).toBe("partnerName");
  });

  it("asks the documents again when a couple's tax return becomes two", () => {
    const next = answer(couple, "household", "unmarried");
    expect(next.inventory).toEqual(couple.inventory);
    expect(next.docs).toBeUndefined();
    expect(groups(question("docs"), next).map((g) => g.id)).toEqual([
      "me",
      "partner",
    ]);
    expect(groups(question("docs"), next)[1].options).toContain("tax_return");
    expect(groups(question("inventory"), next)).toHaveLength(3);
  });

  it("keeps them between two kinds of couple", () => {
    const next = answer(couple, "household", "registered");
    expect(next.inventory).toEqual(couple.inventory);
    expect(next.partnerName).toBe("Maria");
  });

  it("drops what no longer applies to someone who stops working", () => {
    expect(answer(couple, "work", "none").pensum).toBeUndefined();
    const next = answer(couple, "work2", "none");
    expect(next.pensum2).toBeUndefined();
    expect(next.when2).toBeUndefined();
    expect(next.when).toBe("regular");
    expect(active(next, null)?.key).toBe("when2");
  });

  it("asks again for a choice that is no longer on offer", () => {
    const old = { ...couple, work: "none", when: "gradual" };
    expect(active(old, null)?.key).toBe("when");
    expect(active({ ...old, when: "unknown" }, null)).toBeUndefined();
  });

  it("keeps the timing between two ways of working", () => {
    const next = answer(couple, "work", "both");
    expect(next.when).toBe("regular");
    expect(answer(next, "work", "none").when).toBeUndefined();
  });
});

describe("sameDocument", () => {
  it("looks past the revision, key order and lists the server leaves out", () => {
    const stored = {
      ...COUPLE,
      revision: 8,
      answers: {
        ...couple,
        docs: { shared: ["tax_return"], me: ["pk_statement"] },
      },
    };
    expect(sameDocument(COUPLE, stored)).toBe(true);
    expect(sameDocument(COUPLE, { ...stored, language: "fr" })).toBe(false);
  });
});

describe("stationStates", () => {
  it("is all to do before the start", () => {
    expect(stationStates({}, false, null)).toEqual(STATIONS.map(() => "todo"));
  });

  it("marks what is answered and where the conversation stands", () => {
    const a = {
      name: "Jan",
      birth: "1968-03-12",
      sex: "male",
      household: "married",
    };
    // The household station waits for the partner's name.
    expect(stationStates(a, true, null).slice(0, 4)).toEqual([
      "done",
      "done",
      "now",
      "todo",
    ]);
  });

  it("is all done at the end, but for the one being changed", () => {
    expect(stationStates(couple, true, null)).toEqual(
      STATIONS.map(() => "done"),
    );
    expect(stationStates(couple, true, "pensum")[4]).toBe("now");
  });
});

describe("groups", () => {
  it("asks a couple per person and for what they share", () => {
    expect(groups(question("inventory"), couple)).toEqual([
      { id: "me", options: ["pk", "fz", "3a", "life"] },
      { id: "partner", options: ["pk", "fz", "3a", "life"] },
      { id: "shared", options: ["home", "savings"] },
    ]);
  });

  it("asks someone alone everything at once", () => {
    expect(groups(question("docs"), { household: "single" })).toEqual([
      {
        id: "me",
        options: [
          "pk_statement",
          "pk_rules",
          "ahv_account",
          "ahv_forecast",
          "3a_statements",
          "tax_return",
        ],
      },
    ]);
  });

  it("counts ticks and what is on offer", () => {
    expect(ticked(question("inventory"), couple)).toBe(4);
    expect(offered(question("docs"), couple)).toBe(11);
    expect(ticked(question("docs"), { household: "single" })).toBe(0);
    expect(offered(question("docs"), { household: "single" })).toBe(6);
  });
});

describe("docRows", () => {
  it("lists every document once per person for a couple", () => {
    const rows = docRows(couple);
    expect(rows).toHaveLength(11);
    expect(rows[0]).toEqual({ doc: "pk_statement", who: "me", ok: true });
    expect(rows[5]).toEqual({ doc: "pk_statement", who: "partner", ok: false });
    expect(rows[10]).toEqual({ doc: "tax_return", who: "", ok: true });
  });

  it("names nobody for someone alone", () => {
    const rows = docRows({ household: "single", docs: { me: ["tax_return"] } });
    expect(rows).toHaveLength(6);
    expect(rows.every((r) => r.who === "")).toBe(true);
    expect(rows.filter((r) => r.ok).map((r) => r.doc)).toEqual(["tax_return"]);
  });
});
