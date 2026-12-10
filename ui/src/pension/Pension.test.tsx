import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "../App";
import { COUPLE, fakeServer } from "../test/server";
import {
  type PersonResult,
  francs,
  parseReturn,
  parseWhole,
  percent,
  whole,
} from "./model";

const CAPITAL = "Voraussichtliches Altersguthaben, in Franken";
const YEARLY = "Voraussichtliche Altersrente pro Jahr, in Franken";
const AGE = "Alter, für das die Zahlen gelten";

// Invented figures, as the server would answer them for 500 000 francs of
// savings and a pension of 30 000 at 65.
const JAN: PersonResult = {
  rate: 600,
  variants: [
    { share: 0, pension: 30000, capital: 0, lasts: 0, forever: false },
    { share: 50, pension: 15000, capital: 250000, lasts: 81, forever: false },
    { share: 100, pension: 0, capital: 500000, lasts: 0, forever: true },
  ],
};

// The grouping mark is the runtime's: an apostrophe here, a typographic one
// in browsers.
const chf = (n: number) => francs("de-CH", n);

const enter = (el: HTMLElement, value: string) => {
  fireEvent.change(el, { target: { value } });
  fireEvent.blur(el);
};

async function open(profile = COUPLE) {
  const server = fakeServer(profile);
  history.replaceState(null, "", "/pension");
  render(<App />);
  await screen.findByRole("heading", { name: "Rente oder Kapital?" });
  return server;
}

describe("pension or capital", () => {
  it("opens from the menu and from the overview's topic", async () => {
    fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    fireEvent.click(screen.getByRole("button", { name: "Zum Vergleich" }));
    await screen.findByRole("heading", { name: "Rente oder Kapital?" });
    expect(location.pathname).toBe("/pension");
    // The menu's entry stands for both pages behind it, the tab for this one.
    expect(screen.getByRole("button", { name: "Vorsorge" })).toHaveAttribute(
      "aria-current",
      "true",
    );
    expect(
      screen.getByRole("button", { name: "Pensionskasse" }),
    ).toHaveAttribute("aria-current", "page");
    fireEvent.click(screen.getByRole("button", { name: "Dein Stand" }));
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    // The menu opens the first pillar, the tab leads on to the second.
    fireEvent.click(screen.getByRole("button", { name: "Vorsorge" }));
    await screen.findByRole("heading", { name: "AHV: früher oder später?" });
    expect(location.pathname).toBe("/ahv");
    fireEvent.click(screen.getByRole("button", { name: "Pensionskasse" }));
    await screen.findByRole("heading", { name: "Rente oder Kapital?" });
    expect(location.pathname).toBe("/pension");
  });

  it("is not there before the conversation is finished", async () => {
    fakeServer({ ...COUPLE, completed: false, answers: { name: "Jan" } });
    history.replaceState(null, "", "/pension");
    render(<App />);
    await screen.findByText(/Willkommen zurück, Jan/);
    expect(screen.queryByRole("heading", { name: "Rente oder Kapital?" })).toBe(
      null,
    );
  });

  it("stores each person's figures with the profile", async () => {
    const server = await open();
    expect(
      screen.getByText(/Sobald Alter, Guthaben und Rente erfasst sind/),
    ).toBeVisible();
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    const maria = within(screen.getByRole("group", { name: "Maria" }));
    enter(jan.getByLabelText(CAPITAL), "500'000");
    await waitFor(() =>
      expect(server.profile.pension?.me?.capital).toBe(500000),
    );
    // Read back the way the language writes it.
    expect(jan.getByLabelText(CAPITAL)).toHaveValue(whole("de-CH", 500000));
    expect(whole("de-CH", 500000)).toMatch(/^500.000$/);
    enter(maria.getByLabelText(AGE), "64");
    await waitFor(() => expect(server.profile.pension?.partner?.age).toBe(64));
    expect(server.profile.pension).toEqual({
      share: 50,
      return: 0,
      me: { age: 0, capital: 500000, pension: 0 },
      partner: { age: 64, capital: 0, pension: 0 },
    });
    // Every stored state is compared anew: on opening and after each save.
    await waitFor(() => expect(server.compared).toBeGreaterThanOrEqual(3));
    expect(server.compared).toBe(3);
  });

  it("keeps every figure when fields are left one right after the other", async () => {
    const server = await open();
    let release = () => {};
    server.hold = new Promise<void>((r) => (release = r));
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    enter(jan.getByLabelText(AGE), "65");
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(1));
    // The first save is still on its way.
    enter(jan.getByLabelText(CAPITAL), "500000");
    enter(jan.getByLabelText(YEARLY), "30000");
    server.hold = null;
    release();
    await waitFor(() =>
      expect(server.profile.pension?.me?.pension).toBe(30000),
    );
    expect(server.profile.pension?.me).toEqual({
      age: 65,
      capital: 500000,
      pension: 30000,
    });
    expect(server.saved).toHaveLength(3);
  });

  it("stores on Enter and leaves an unchanged field alone", async () => {
    const server = await open();
    const age = within(
      screen.getByRole("group", { name: "Jan" }),
    ).getByLabelText(AGE);
    fireEvent.change(age, { target: { value: "65" } });
    fireEvent.keyDown(age, { key: "Enter" });
    await waitFor(() => expect(server.profile.pension?.me?.age).toBe(65));
    fireEvent.blur(age);
    enter(age, " 65 ");
    expect(age).toHaveValue("65");
    enter(age, "64");
    await waitFor(() => expect(server.profile.pension?.me?.age).toBe(64));
    expect(server.saved).toHaveLength(2);
  });

  it("refuses what is no figure and says what one is", async () => {
    const server = await open({
      ...COUPLE,
      pension: {
        share: 50,
        return: 0,
        me: { age: 65, capital: 500000, pension: 30000 },
      },
    });
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    enter(jan.getByLabelText(AGE), "40");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Ein Alter zwischen 50 und 75.",
    );
    expect(jan.getByLabelText(AGE)).toBeInvalid();
    enter(jan.getByLabelText(AGE), "66");
    await waitFor(() => expect(server.profile.pension?.me?.age).toBe(66));
    expect(screen.queryByRole("alert")).toBeNull();

    // A year's pension above the savings is two fields mixed up.
    enter(jan.getByLabelText(YEARLY), "600000");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "kann nicht höher sein als das Guthaben",
    );
    enter(jan.getByLabelText(YEARLY), "31000");
    await waitFor(() =>
      expect(server.profile.pension?.me?.pension).toBe(31000),
    );
    enter(jan.getByLabelText(CAPITAL), "20000");
    expect(await screen.findByRole("alert")).toBeVisible();
    enter(jan.getByLabelText(CAPITAL), "");
    await waitFor(() => expect(server.profile.pension?.me?.capital).toBe(0));
    // Only what was a figure got stored.
    expect(server.saved).toHaveLength(3);
  });

  it("stores the assumptions", async () => {
    const server = await open();
    const share = screen.getByLabelText("Kapitalanteil beim gemischten Weg");
    fireEvent.change(share, { target: { value: "30" } });
    expect(screen.getByText("30 % Kapital")).toBeVisible();
    fireEvent.keyUp(share);
    await waitFor(() => expect(server.profile.pension?.share).toBe(30));
    fireEvent.blur(share);

    const ret = screen.getByLabelText(
      "Rendite auf dem bezogenen Kapital, in Prozent pro Jahr",
    );
    enter(ret, "12");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Eine Rendite zwischen 0 und 10 Prozent.",
    );
    enter(ret, "1,5");
    await waitFor(() => expect(server.profile.pension?.return).toBe(150));
    expect(ret).toHaveValue("1.5");
    expect(server.saved).toHaveLength(2);
  });

  it("leaves the slider where it was moved to while a save came back", async () => {
    const server = await open();
    let release = () => {};
    server.hold = new Promise<void>((r) => (release = r));
    const share = screen.getByLabelText("Kapitalanteil beim gemischten Weg");
    fireEvent.change(share, { target: { value: "45" } });
    fireEvent.keyUp(share);
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(1));
    // Moved on before the first position is stored.
    fireEvent.change(share, { target: { value: "40" } });
    server.hold = null;
    release();
    await waitFor(() => expect(server.profile.pension?.share).toBe(45));
    await waitFor(() => expect(server.compared).toBeGreaterThanOrEqual(2));
    expect(share).toHaveValue("40");
    // Let go, and moved again before that one is stored: the 40 coming back
    // must not pull the slider off 35.
    server.hold = new Promise<void>((r) => (release = r));
    fireEvent.keyUp(share);
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(2));
    fireEvent.change(share, { target: { value: "35" } });
    fireEvent.keyUp(share);
    server.hold = null;
    release();
    await waitFor(() => expect(server.profile.pension?.share).toBe(35));
    expect(share).toHaveValue("35");
    expect(server.saved.map((p) => p.pension?.share)).toEqual([45, 40, 35]);
  });

  it("stores a figure once when Enter is followed by leaving the field", async () => {
    const server = await open();
    let release = () => {};
    server.hold = new Promise<void>((r) => (release = r));
    const age = within(
      screen.getByRole("group", { name: "Jan" }),
    ).getByLabelText(AGE);
    fireEvent.change(age, { target: { value: "65" } });
    fireEvent.keyDown(age, { key: "Enter" });
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(1));
    fireEvent.blur(age);
    server.hold = null;
    release();
    // A save behind both, to know the second had its turn.
    enter(
      within(screen.getByRole("group", { name: "Maria" })).getByLabelText(AGE),
      "64",
    );
    await waitFor(() => expect(server.profile.pension?.partner?.age).toBe(64));
    expect(server.saved).toHaveLength(2);
    expect(server.profile.pension?.me?.age).toBe(65);
  });

  it("puts the stored figure back when a save fails", async () => {
    const server = await open({
      ...COUPLE,
      pension: {
        share: 50,
        return: 0,
        me: { age: 65, capital: 500000, pension: 30000 },
      },
    });
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    const share = screen.getByLabelText("Kapitalanteil beim gemischten Weg");
    server.fail = 502;
    enter(jan.getByLabelText(AGE), "66");
    await screen.findByText(/Das konnte nicht gespeichert werden/);
    await waitFor(() => expect(jan.getByLabelText(AGE)).toHaveValue("65"));
    fireEvent.change(share, { target: { value: "30" } });
    fireEvent.keyUp(share);
    await waitFor(() => expect(share).toHaveValue("50"));
    expect(server.profile.pension?.me?.age).toBe(65);
  });

  it("drops a refusal once the figure it was made against changes", async () => {
    const server = await open({
      ...COUPLE,
      pension: {
        share: 50,
        return: 0,
        me: { age: 65, capital: 500000, pension: 30000 },
      },
    });
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    enter(jan.getByLabelText(CAPITAL), "25000");
    expect(await screen.findByRole("alert")).toBeVisible();
    enter(jan.getByLabelText(YEARLY), "1500");
    await waitFor(() => expect(server.profile.pension?.me?.pension).toBe(1500));
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
    // The field shows what is stored, not the figure that was refused.
    expect(jan.getByLabelText(CAPITAL)).toHaveValue(whole("de-CH", 500000));
  });

  it("takes over what another browser stored when the comparison is newer", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    // Meanwhile, on the other tablet.
    server.profile = {
      ...COUPLE,
      revision: 8,
      pension: {
        share: 50,
        return: 0,
        me: { age: 65, capital: 500000, pension: 30000 },
      },
    };
    server.comparison = { me: JAN };
    fireEvent.click(screen.getByRole("button", { name: "Zum Vergleich" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "an einem anderen Ort geändert",
    );
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    expect(jan.getByLabelText(AGE)).toHaveValue("65");
    expect(await screen.findByRole("region", { name: "Jan" })).toBeVisible();
    await waitFor(() =>
      expect(document.querySelector("[aria-busy=true]")).toBeNull(),
    );
  });

  it("lets a partner's figures go with the partner", async () => {
    const server = fakeServer({
      ...COUPLE,
      pension: {
        share: 50,
        return: 0,
        me: { age: 65, capital: 500000, pension: 30000 },
        partner: { age: 64, capital: 200000, pension: 11000 },
      },
    });
    history.replaceState(null, "", "/conversation");
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Haushalt" }));
    fireEvent.click(await screen.findByRole("button", { name: "Allein" }));
    await waitFor(() =>
      expect(server.profile.answers.household).toBe("single"),
    );
    expect(server.profile.pension).toEqual({
      share: 50,
      return: 0,
      me: { age: 65, capital: 500000, pension: 30000 },
    });
  });

  it("shows the three ways as the server worked them out", async () => {
    const server = fakeServer(COUPLE);
    server.comparison = {
      me: JAN,
      partner: { ...JAN, rate: 550 },
      household: [
        { share: 0, pension: 41000, capital: 0 },
        { share: 50, pension: 20500, capital: 350000 },
        { share: 100, pension: 0, capital: 700000 },
      ],
    };
    history.replaceState(null, "", "/pension");
    render(<App />);
    const jan = within(await screen.findByRole("region", { name: "Jan" }));
    expect(
      jan.getAllByRole("heading", { level: 4 }).map((h) => h.textContent),
    ).toEqual([
      "Alles als Rente",
      "Gemischt, 50 % Kapital",
      "Alles als Kapital",
    ]);
    expect(jan.getByText(chf(30000))).toBeVisible();
    expect(jan.getByText(chf(15000))).toBeVisible();
    expect(jan.getByText(chf(250000))).toBeVisible();
    // Up to and including the last age with a full year paid.
    expect(jan.getByText("80")).toBeVisible();
    expect(jan.getByText("unbegrenzt")).toBeVisible();
    expect(
      screen.getByText("Umwandlungssatz nach diesen Zahlen: 6.00%"),
    ).toBeVisible();
    expect(
      screen.getByText("Umwandlungssatz nach diesen Zahlen: 5.50%"),
    ).toBeVisible();
    const both = within(
      screen.getByRole("region", { name: "Haushalt zusammen" }),
    );
    expect(both.getByText(chf(41000))).toBeVisible();
    expect(both.getByText(chf(700000))).toBeVisible();
    expect(screen.getByText(/Teuerung und Steuern sind nicht/)).toBeVisible();
    expect(
      screen.queryByText(/Sobald Alter, Guthaben und Rente erfasst sind/),
    ).toBeNull();
  });

  it("asks someone alone once, without a consent to get", async () => {
    const server = fakeServer({
      ...COUPLE,
      answers: { ...COUPLE.answers, household: "single" },
    });
    server.comparison = { me: JAN };
    history.replaceState(null, "", "/pension");
    render(<App />);
    await screen.findByRole("region", { name: "Die drei Wege" });
    expect(screen.queryByRole("group", { name: "Jan" })).toBeNull();
    expect(screen.getAllByLabelText(CAPITAL)).toHaveLength(1);
    expect(screen.queryByText(/schriftliche Zustimmung/)).toBeNull();
    expect(screen.getByText(/Quelle: BVG Art. 37 und 37a/)).toBeVisible();
  });

  it("names the partner's consent for a married couple", async () => {
    await open();
    expect(screen.getByText(/schriftliche Zustimmung/)).toBeVisible();
  });

  it("says when the comparison cannot be loaded, and loads it again", async () => {
    const server = fakeServer(COUPLE);
    server.comparison = { me: JAN };
    server.failCompare = true;
    history.replaceState(null, "", "/pension");
    render(<App />);
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Der Vergleich konnte nicht geladen werden.",
    );
    expect(screen.queryByRole("region", { name: "Jan" })).toBeNull();
    server.failCompare = false;
    fireEvent.click(
      screen.getByRole("button", { name: "Noch einmal versuchen" }),
    );
    expect(await screen.findByRole("region", { name: "Jan" })).toBeVisible();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("does not show a comparison of an older state", async () => {
    const server = fakeServer(COUPLE);
    server.comparison = { me: JAN };
    history.replaceState(null, "", "/pension");
    render(<App />);
    await screen.findByRole("region", { name: "Jan" });
    // The save goes through, the comparison of the new state does not.
    server.failCompare = true;
    enter(
      within(screen.getByRole("group", { name: "Jan" })).getByLabelText(AGE),
      "66",
    );
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Der Vergleich konnte nicht geladen werden.",
    );
    expect(server.profile.pension?.me?.age).toBe(66);
    expect(screen.queryByRole("region", { name: "Jan" })).toBeNull();
  });
});

describe("reading figures", () => {
  it("takes amounts as people copy them from paper", () => {
    expect(parseWhole("500'000", 1e8)).toBe(500000);
    expect(parseWhole("500’000", 1e8)).toBe(500000);
    expect(parseWhole(" 500 000 ", 1e8)).toBe(500000);
    expect(parseWhole("", 1e8)).toBe(0);
    expect(parseWhole("500.50", 1e8)).toBeNull();
    expect(parseWhole("-5", 1e8)).toBeNull();
    expect(parseWhole("200000000", 1e8)).toBeNull();
    expect(parseWhole("49", 75, 50)).toBeNull();
  });

  it("takes a return with comma or point, up to two decimals", () => {
    expect(parseReturn("1,5")).toBe(150);
    expect(parseReturn("1.25 %")).toBe(125);
    expect(parseReturn("")).toBe(0);
    expect(parseReturn("10")).toBe(1000);
    expect(parseReturn("10.01")).toBeNull();
    expect(parseReturn("1.234")).toBeNull();
    expect(parseReturn("x")).toBeNull();
  });

  it("writes a rate with two decimals", () => {
    expect(percent("de-CH", 680)).toBe("6.80%");
  });
});
