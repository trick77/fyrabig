import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "../App";
import { francs, whole } from "../pension/model";
import { COUPLE, fakeServer } from "../test/server";
import {
  type Forecast,
  type PersonResult,
  monthName,
  patched,
  rateText,
} from "./model";

const PENSION = "Altersrente pro Monat zum Referenzalter, in Franken";
const EARLY = "«Früher» heisst: so viele Monate vor dem Referenzalter";
const LATE = "«Später» heisst: so viele Monate nach dem Referenzalter";

// Invented figures, as the server would answer them for a man born in March
// 1968 with a forecast of 2000 francs.
const JAN: PersonResult = {
  reference: { years: 65, months: 0 },
  from: "2033-04",
  flexible: true,
  variants: [
    {
      kind: "early",
      age: { years: 63, months: 0 },
      from: "2031-04",
      rate: -136,
      monthly: 1728,
      yearly: 22464,
      even: { years: 77, months: 9 },
    },
    {
      kind: "reference",
      age: { years: 65, months: 0 },
      from: "2033-04",
      rate: 0,
      monthly: 2000,
      yearly: 26000,
    },
    {
      kind: "late",
      age: { years: 70, months: 0 },
      from: "2038-04",
      rate: 315,
      monthly: 2630,
      yearly: 34190,
      even: { years: 85, months: 11 },
    },
  ],
};
// A woman of the transitional generation: the reference age only.
const MARIA: PersonResult = {
  reference: { years: 64, months: 3 },
  from: "2025-10",
  flexible: false,
  reason: "transition",
  variants: [
    {
      kind: "reference",
      age: { years: 64, months: 3 },
      from: "2025-10",
      rate: 0,
      monthly: 1900,
      yearly: 24700,
    },
  ],
};
const BOTH: Omit<Forecast, "revision" | "year" | "maximum"> = {
  me: JAN,
  partner: MARIA,
  household: {
    ceiling: 3780,
    capped: true,
    phases: [
      { from: "2025-10", me: 0, partner: 1900, sum: 1900 },
      { from: "2033-04", me: 1938, partner: 1842, sum: 3780 },
    ],
    monthly: 3780,
    yearly: 49140,
  },
  fund: 20500,
  total: 69640,
};

// The grouping mark is the runtime's.
const chf = (n: number) => francs("de-CH", n);

const enter = (el: HTMLElement, value: string) => {
  fireEvent.change(el, { target: { value } });
  fireEvent.blur(el);
};

async function open(profile = COUPLE, forecast = BOTH) {
  const server = fakeServer(profile);
  server.forecast = forecast;
  history.replaceState(null, "", "/ahv");
  render(<App />);
  await screen.findByRole("heading", { name: "AHV: früher oder später?" });
  return server;
}

describe("AHV earlier or later", () => {
  it("stores each person's entries with the profile", async () => {
    const server = await open(COUPLE, {
      me: { ...JAN, variants: undefined },
      partner: { ...MARIA, variants: undefined },
    });
    expect(
      await screen.findByText(/Sobald die Monatsrente erfasst ist/),
    ).toBeVisible();
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    const maria = within(screen.getByRole("group", { name: "Maria" }));
    expect(
      jan.getByText("Referenzalter: 65. Die Rente beginnt im April 2033."),
    ).toBeVisible();
    expect(
      maria.getByText(
        "Referenzalter: 64 Jahre und 3 Monate. Die Rente beginnt im Oktober 2025.",
      ),
    ).toBeVisible();
    // The widest span to start with.
    expect(jan.getByLabelText(EARLY)).toHaveValue("24");
    expect(jan.getByLabelText(LATE)).toHaveValue("60");
    // Nothing but the reference age for the transitional generation.
    expect(maria.queryByLabelText(EARLY)).toBeNull();
    expect(maria.getByText(/Frauen der Jahrgänge 1961 bis 1969/)).toBeVisible();

    enter(jan.getByLabelText(PENSION), "2'000");
    await waitFor(() => expect(server.profile.ahv?.me?.pension).toBe(2000));
    enter(jan.getByLabelText(EARLY), "12");
    await waitFor(() => expect(server.profile.ahv?.me?.early).toBe(12));
    enter(maria.getByLabelText(PENSION), "1900");
    await waitFor(() =>
      expect(server.profile.ahv?.partner?.pension).toBe(1900),
    );
    expect(server.profile.ahv).toEqual({
      me: { pension: 2000, early: 12, late: 60 },
      partner: { pension: 1900, early: 24, late: 60 },
    });
    // Every stored state is worked out anew: on opening and after each save.
    await waitFor(() => expect(server.forecasted).toBeGreaterThanOrEqual(4));
    expect(server.forecasted).toBe(4);
  });

  it("says when a pension is above what one person can have", async () => {
    await open({
      ...COUPLE,
      ahv: {
        me: { pension: 3780, early: 24, late: 60 },
        partner: { pension: 2520, early: 24, late: 60 },
      },
    });
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    expect(
      await jan.findByText(/über der höchsten Altersrente von CHF 2.520/),
    ).toBeVisible();
    // The highest one itself is fine.
    const maria = within(screen.getByRole("group", { name: "Maria" }));
    expect(maria.queryByText(/über der höchsten Altersrente/)).toBeNull();
  });

  it("refuses months outside the span the law allows", async () => {
    const server = await open();
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    const early = await jan.findByLabelText(EARLY);
    for (const value of ["25", "0", "", "ein Jahr"]) {
      enter(early, value);
      expect(await jan.findByRole("alert")).toHaveTextContent(
        "Eine Zahl zwischen 1 und 24.",
      );
      enter(early, "24");
      await waitFor(() => expect(jan.queryByRole("alert")).toBeNull());
    }
    enter(await jan.findByLabelText(LATE), "11");
    expect(await jan.findByRole("alert")).toHaveTextContent(
      "Eine Zahl zwischen 12 und 60.",
    );
    enter(jan.getByLabelText(PENSION), "26000");
    await waitFor(() =>
      expect(jan.getAllByRole("alert")[0]).toHaveTextContent(
        /höchstens 10.000/,
      ),
    );
    expect(server.saved).toEqual([]);
  });

  it("shows the three times as the server worked them out", async () => {
    await open();
    const jan = within(await screen.findByRole("region", { name: "Jan" }));
    const columns = jan.getAllByRole("heading", { level: 4 });
    expect(columns.map((h) => h.textContent)).toEqual([
      "Früher",
      "Zum Referenzalter",
      "Später",
    ]);
    expect(jan.getByText("April 2031")).toBeVisible();
    expect(jan.getByText("Alter 63")).toBeVisible();
    expect(jan.getByText(rateText("de-CH", -136))).toBeVisible();
    expect(rateText("de-CH", -136)).toMatch(/^13[.,]6\s?%$/);
    expect(jan.getByText(chf(1728))).toBeVisible();
    expect(jan.getByText(chf(34190))).toBeVisible();
    expect(jan.getByText("Alter 77 Jahre und 9 Monate")).toBeVisible();
    expect(jan.getByText("Alter 85 Jahre und 11 Monate")).toBeVisible();

    // One time only for Maria, and nothing to pick.
    const maria = within(screen.getByRole("region", { name: "Maria" }));
    expect(maria.getAllByRole("heading", { level: 4 })).toHaveLength(1);
    expect(maria.getByText("Alter 64 Jahre und 3 Monate")).toBeVisible();
    expect(maria.queryByRole("button")).toBeNull();
  });

  it("stores the time picked for the sum", async () => {
    const server = await open({
      ...COUPLE,
      ahv: { me: { pension: 2000, early: 24, late: 60 } },
    });
    const jan = within(await screen.findByRole("region", { name: "Jan" }));
    // Unset means the reference age.
    const picks = () =>
      jan.getAllByRole("button").map((b) => b.getAttribute("aria-pressed"));
    expect(picks()).toEqual(["false", "true", "false"]);
    fireEvent.click(jan.getAllByRole("button")[2]);
    await waitFor(() => expect(server.profile.ahv?.me?.choice).toBe("late"));
    expect(picks()).toEqual(["false", "false", "true"]);
    expect(
      jan.getByRole("button", { name: "Für die Summe gewählt" }),
    ).toBeVisible();
    expect(server.profile.ahv?.me).toEqual({
      pension: 2000,
      early: 24,
      late: 60,
      choice: "late",
    });
  });

  it("adds up the household month by month and with the pension fund", async () => {
    await open();
    const sum = within(
      await screen.findByRole("region", { name: "Zusammengezählt" }),
    );
    const rows = sum
      .getAllByRole("row")
      .map((r) => Array.from(r.children).map((c) => c.textContent));
    expect(rows).toEqual([
      ["Rente ab", "Jan", "Maria", "Zusammen pro Monat"],
      ["Oktober 2025", "–", chf(1900), chf(1900)],
      ["April 2033", chf(1938), chf(1842), chf(3780)],
    ]);
    expect(
      sum.getByText(new RegExp(`zusammen höchstens ${chf(3780)} pro Monat`)),
    ).toBeVisible();
    expect(sum.getByText(chf(49140))).toBeVisible();
    expect(sum.getByText(chf(20500))).toBeVisible();
    expect(sum.getByText(chf(69640))).toBeVisible();
    // What a couple has to know is among the notes.
    expect(screen.getByText(/teilt die AHV die Einkommen/)).toBeVisible();
    expect(screen.getByText(/Der Rentenzuschlag für Frauen/)).toBeVisible();
    expect(screen.getByText(/Beträge Stand 2026/)).toBeVisible();
  });

  it("waits for everyone's pension before it adds up", async () => {
    await open(COUPLE, { me: JAN, partner: { ...MARIA, variants: undefined } });
    const sum = within(
      await screen.findByRole("region", { name: "Zusammengezählt" }),
    );
    expect(sum.getByText(/Sobald für alle die Monatsrente/)).toBeVisible();
    expect(sum.queryByRole("table")).toBeNull();
  });

  it("shows someone alone their own, without ceiling or fund", async () => {
    const {
      partnerName: _,
      partnerBirth: __,
      partnerSex: ___,
      ...answers
    } = COUPLE.answers;
    await open(
      { ...COUPLE, answers: { ...answers, household: "single" } },
      {
        me: JAN,
        household: {
          ceiling: 0,
          capped: false,
          phases: [{ from: "2033-04", me: 2000, partner: 0, sum: 2000 }],
          monthly: 2000,
          yearly: 26000,
        },
      },
    );
    // No name over one person's entries.
    expect(screen.queryByRole("group", { name: "Jan" })).toBeNull();
    const sum = within(
      await screen.findByRole("region", { name: "Zusammengezählt" }),
    );
    expect(sum.getAllByRole("columnheader").map((c) => c.textContent)).toEqual([
      "Rente ab",
      "Rente pro Monat",
    ]);
    expect(sum.getByText(/den du oben gewählt hast/)).toBeVisible();
    expect(sum.queryByText(/Plafonierung/)).toBeNull();
    expect(
      sum.getByText(/sobald die Zahlen unter «Pensionskasse»/),
    ).toBeVisible();
    expect(screen.queryByText(/teilt die AHV die Einkommen/)).toBeNull();
  });

  it("says when the calculation cannot be loaded, and tries again", async () => {
    const server = fakeServer(COUPLE);
    server.forecast = BOTH;
    server.failForecast = true;
    history.replaceState(null, "", "/ahv");
    render(<App />);
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Die Berechnung konnte nicht geladen werden.",
    );
    server.failForecast = false;
    fireEvent.click(
      screen.getByRole("button", { name: "Noch einmal versuchen" }),
    );
    expect(await screen.findByRole("region", { name: "Jan" })).toBeVisible();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("takes over what another browser stored when the answer is newer", async () => {
    const server = fakeServer(COUPLE);
    server.forecast = BOTH;
    history.replaceState(null, "", "/");
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    // Meanwhile, on the other tablet.
    server.profile = {
      ...COUPLE,
      revision: 8,
      ahv: { me: { pension: 2100, early: 24, late: 60 } },
    };
    fireEvent.click(screen.getByRole("button", { name: "Vorsorge" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "an einem anderen Ort geändert",
    );
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    expect(jan.getByLabelText(PENSION)).toHaveValue(whole("de-CH", 2100));
  });

  it("lets a partner's entries go with the partner", async () => {
    const server = fakeServer({
      ...COUPLE,
      ahv: {
        me: { pension: 2000, early: 24, late: 60 },
        partner: { pension: 1900, early: 24, late: 60 },
      },
    });
    history.replaceState(null, "", "/conversation");
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Haushalt" }));
    fireEvent.click(await screen.findByRole("button", { name: "Allein" }));
    await waitFor(() =>
      expect(server.profile.answers.household).toBe("single"),
    );
    expect(server.profile.ahv).toEqual({
      me: { pension: 2000, early: 24, late: 60 },
    });
  });
});

describe("model", () => {
  it("applies a change to what is stored", () => {
    expect(patched(undefined, { me: { pension: 2000 } })).toEqual({
      me: { pension: 2000, early: 24, late: 60 },
    });
    const stored = {
      me: { pension: 2000, early: 12, late: 36 },
      partner: { pension: 1900, early: 24, late: 60 },
    };
    expect(patched(stored, { me: { choice: "early" } })).toEqual({
      me: { pension: 2000, early: 12, late: 36, choice: "early" },
      partner: { pension: 1900, early: 24, late: 60 },
    });
  });

  it("names a month in the language shown", () => {
    expect(monthName("de-CH", "2033-04")).toBe("April 2033");
    expect(monthName("fr-CH", "2025-12")).toBe("décembre 2025");
    expect(monthName("en-CH", "2031-01")).toBe("January 2031");
  });
});
