import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "../App";
import { de } from "../i18n/de";
import { COUPLE, fakeServer } from "../test/server";
import { type Deadlines, DATED, OPEN, known } from "./model";

type Answer = Omit<Deadlines, "revision" | "today">;

// Invented lists, as the server would answer them: he draws early, she is of
// the transitional generation.
const BOTH: Answer = {
  me: {
    draw: "early",
    flexible: true,
    dates: [
      { code: "fund_earliest", month: "2026-03", state: "since" },
      {
        code: "ahv_register",
        month: "2026-09",
        until: "2026-10",
        state: "over",
      },
      { code: "ahv_apply", month: "2031-12" },
      { code: "ahv_start", month: "2032-01" },
      // A state a newer server names and this page has no label for.
      { code: "ahv_reference", month: "2033-04", state: "later_invention" },
      // And a code it has no text for.
      { code: "later_invention", month: "2034-01" },
    ],
    open: ["ahv_forecast", "fund_capital", "fund_consent", "later_invention"],
  },
  partner: {
    draw: "reference",
    flexible: false,
    dates: [{ code: "ahv_reference", month: "2025-10", state: "reached" }],
    open: [],
  },
};

async function open(profile = COUPLE, answer: Answer = BOTH) {
  const server = fakeServer(profile);
  server.deadlines = answer;
  history.replaceState(null, "", "/deadlines");
  render(<App />);
  await screen.findByRole("heading", { name: "Was bis wann zu tun ist" });
  return server;
}

const item = (code: keyof typeof de.deadlines.item) => de.deadlines.item[code];

describe("deadlines", () => {
  it("lists each person's dates with month, text and source", async () => {
    await open();
    const jan = (
      await screen.findByRole("heading", { name: "Termine von Jan" })
    ).closest("section")!;
    const rows = within(jan).getAllByRole("listitem");
    // Five dated ones and three without a date: the unknown code is left out.
    expect(rows).toHaveLength(8);
    expect(rows[0]).toHaveTextContent("März 2026");
    // What opened in a month that is over is not missed, and not dimmed.
    expect(rows[0]).toHaveTextContent("seither möglich");
    expect(rows[0]).not.toHaveClass("past");
    expect(rows[0]).toHaveTextContent(item("fund_earliest").title);
    expect(rows[1]).toHaveTextContent("September 2026 bis Oktober 2026");
    expect(rows[1]).toHaveTextContent("vorbei");
    expect(rows[1]).toHaveClass("past");
    expect(rows[2]).toHaveTextContent("Dezember 2031");
    expect(rows[2].querySelector("em")).toBeNull();
    expect(rows[4].querySelector("em")).toBeNull();
    expect(rows[4]).not.toHaveClass("past");
    expect(rows[2]).toHaveTextContent(item("ahv_apply").text);
    expect(rows[2]).toHaveTextContent(item("ahv_apply").source);
    expect(
      within(jan).getByText(de.deadlines.draw.early, { exact: false }),
    ).toBeInTheDocument();
    expect(within(jan).getByText("Ohne Datum")).toBeInTheDocument();
    expect(rows[7]).toHaveTextContent(item("fund_consent").title);

    const maria = screen
      .getByRole("heading", { name: "Termine von Maria" })
      .closest("section")!;
    expect(within(maria).getAllByRole("listitem")).toHaveLength(1);
    const row = within(maria).getByRole("listitem");
    expect(row).toHaveTextContent("Oktober 2025");
    // Her pension runs: reached, not missed.
    expect(row).toHaveTextContent("erreicht");
    expect(row).not.toHaveTextContent("vorbei");
    // Nothing to choose for her, and nothing without a date.
    expect(within(maria).queryByRole("button")).toBeNull();
    expect(within(maria).queryByText("Ohne Datum")).toBeNull();
    expect(
      within(maria).getByText(de.deadlines.fixed, { exact: false }),
    ).toBeInTheDocument();
  });

  it("leads to the AHV page, where the time is chosen", async () => {
    await open();
    fireEvent.click(
      await screen.findByRole("button", { name: de.deadlines.change }),
    );
    await screen.findByRole("heading", { name: "AHV: früher oder später?" });
    expect(location.pathname).toBe("/ahv");
  });

  it("is reached from the menu", async () => {
    fakeServer(COUPLE).deadlines = BOTH;
    history.replaceState(null, "", "/");
    render(<App />);
    const menu = await screen.findByRole("navigation", { name: "Hauptmenü" });
    fireEvent.click(within(menu).getByRole("button", { name: "Fristen" }));
    await screen.findByRole("heading", { name: "Was bis wann zu tun ist" });
    expect(location.pathname).toBe("/deadlines");
    expect(
      within(menu).getByRole("button", { name: "Fristen" }),
    ).toHaveAttribute("aria-current", "page");
  });

  it("names one person's dates without a name", async () => {
    const single = {
      ...COUPLE,
      answers: { ...COUPLE.answers, household: "single" },
    };
    await open(single, { me: BOTH.me });
    expect(
      await screen.findByRole("heading", { name: "Deine Termine" }),
    ).toBeInTheDocument();
    expect(screen.queryByText(/Termine von/)).toBeNull();
  });

  it("says what is missing for someone the server has no list for", async () => {
    await open(COUPLE, { me: BOTH.me });
    const maria = (
      await screen.findByRole("heading", { name: "Termine von Maria" })
    ).closest("section")!;
    expect(within(maria).getByText(de.deadlines.unknown)).toBeInTheDocument();
  });

  it("offers to try again when the list cannot be loaded", async () => {
    const server = fakeServer(COUPLE);
    server.deadlines = BOTH;
    server.failDeadlines = true;
    history.replaceState(null, "", "/deadlines");
    render(<App />);
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(de.deadlines.failed);
    expect(screen.queryByText(/Termine von/)).toBeNull();
    server.failDeadlines = false;
    fireEvent.click(
      within(alert).getByRole("button", { name: "Noch einmal versuchen" }),
    );
    await screen.findByRole("heading", { name: "Termine von Jan" });
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  });

  it("has a text for every code the page knows", () => {
    for (const code of [...DATED, ...OPEN]) {
      expect(known(code)).toBe(true);
      expect(de.deadlines.item[code].title).not.toBe("");
    }
    expect(Object.keys(de.deadlines.item).sort()).toEqual(
      [...DATED, ...OPEN].sort(),
    );
    expect(known("later_invention")).toBe(false);
  });
});
