import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "../App";
import type { Profile } from "../entry/questions";
import { COUPLE, fakeServer } from "../test/server";
import type { Taxes, TaxInputs, Variant, Year } from "./model";

type Answer = Omit<Taxes, "revision">;

// A couple in the canton of Zurich; the figures are invented, not worked out.
const ZURICH: Profile = {
  ...COUPLE,
  answers: { ...COUPLE.answers, canton: "ZH" },
};
const PLACES = {
  ZH: [
    { number: 198, name: "Uster" },
    { number: 261, name: "Zürich" },
  ],
};
const year = (y: number, amount: number, federal: number): Year => ({
  year: y,
  amount,
  federal,
  canton: 2 * federal,
  municipality: 3 * federal,
  church: 100,
  total: 6 * federal + 100,
});
const sum = (years: Year[]): Variant => ({
  years,
  amount: years.reduce((n, y) => n + y.amount, 0),
  federal: years.reduce((n, y) => n + y.federal, 0),
  canton: years.reduce((n, y) => n + y.canton, 0),
  municipality: years.reduce((n, y) => n + y.municipality, 0),
  church: years.reduce((n, y) => n + y.church, 0),
  total: years.reduce((n, y) => n + y.total, 0),
});
const WORKED: Answer = {
  plan: sum([year(2029, 100_000, 360), year(2030, 500_000, 10_000)]),
  together: sum([year(2029, 600_000, 12_500)]),
  cantonal: true,
  municipal: true,
  church: true,
  editions: { federal: 2027, canton: 2026, multipliers: 2026 },
};
const ENTERED: TaxInputs = {
  municipality: 261,
  confession: "reformed",
  partnerConfession: "none",
  assets: [
    { id: 1, owner: "me", kind: "pk", amount: 400_000, year: 2030 },
    {
      id: 2,
      owner: "me",
      kind: "3a",
      label: "Bank",
      amount: 100_000,
      year: 2029,
    },
    { id: 3, owner: "partner", kind: "3a", amount: 100_000, year: 2030 },
  ],
};

async function open(profile: Profile = ZURICH, answer?: Answer) {
  const server = fakeServer(profile);
  server.municipalities = PLACES;
  if (answer) server.taxes = answer;
  history.replaceState(null, "", "/taxes");
  render(<App />);
  await screen.findByRole("heading", { name: "Was kostet der Kapitalbezug?" });
  return server;
}

const stored = (server: { saved: Profile[] }) => server.saved.at(-1)?.tax;
const group = (name: string) => within(screen.getByRole("group", { name }));
const way = (title: string) =>
  within(screen.getByRole("heading", { name: title }).closest(".way")!);

describe("taxes", () => {
  it("is reached from the menu", async () => {
    fakeServer(ZURICH);
    history.replaceState(null, "", "/");
    render(<App />);
    const menu = await screen.findByRole("navigation", { name: "Hauptmenü" });
    fireEvent.click(within(menu).getByRole("button", { name: "Steuern" }));
    await screen.findByRole("heading", {
      name: "Was kostet der Kapitalbezug?",
    });
    expect(location.pathname).toBe("/taxes");
    expect(
      within(menu).getByRole("button", { name: "Steuern" }),
    ).toHaveAttribute("aria-current", "page");
    expect(
      await screen.findByText(/Sobald ein Guthaben einen Betrag/),
    ).toBeVisible();
  });

  it("stores the municipality and each person's confession", async () => {
    const server = await open();
    expect(screen.getByText(/Du wohnst im Kanton Zürich/)).toBeVisible();
    const place = screen.getByLabelText("Wohngemeinde");
    await within(place).findByRole("option", { name: "Uster" });
    fireEvent.change(place, { target: { value: "261" } });
    await waitFor(() => expect(stored(server)?.municipality).toBe(261));
    fireEvent.change(screen.getByLabelText("Konfession von Jan"), {
      target: { value: "catholic" },
    });
    fireEvent.change(screen.getByLabelText("Konfession von Maria"), {
      target: { value: "none" },
    });
    await waitFor(() =>
      expect(stored(server)).toEqual({
        municipality: 261,
        confession: "catholic",
        partnerConfession: "none",
        assets: [],
      }),
    );
    // Back to nothing chosen.
    fireEvent.change(place, { target: { value: "" } });
    fireEvent.change(screen.getByLabelText("Konfession von Jan"), {
      target: { value: "" },
    });
    await waitFor(() =>
      expect(stored(server)).toEqual({ partnerConfession: "none", assets: [] }),
    );
  });

  it("enters, changes and removes a pot", async () => {
    const server = await open();
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    fireEvent.click(jan.getByRole("button", { name: "Guthaben hinzufügen" }));
    // The first one is the pension fund, as most have one.
    await screen.findByRole("group", { name: "Guthaben 1" });
    expect(stored(server)?.assets).toEqual([
      { id: 1, owner: "me", kind: "pk", amount: 0, year: 0 },
    ]);
    const pot = () => group("Guthaben 1");
    fireEvent.change(pot().getByLabelText("Art"), { target: { value: "fz" } });
    const label = pot().getByLabelText("Bezeichnung (freiwillig)");
    fireEvent.change(label, { target: { value: " Stiftung " } });
    fireEvent.keyDown(label, { key: "Enter" });
    const amount = pot().getByLabelText("Betrag, in Franken");
    fireEvent.change(amount, { target: { value: "120'000" } });
    fireEvent.blur(amount);
    const when = pot().getByLabelText("Jahr der Auszahlung");
    fireEvent.change(when, { target: { value: "1999" } });
    fireEvent.blur(when);
    expect(await pot().findByRole("alert")).toHaveTextContent(
      "Bitte ein Jahr zwischen 2000 und 2100 angeben.",
    );
    fireEvent.change(when, { target: { value: "2031" } });
    fireEvent.blur(when);
    await waitFor(() =>
      expect(stored(server)?.assets).toEqual([
        {
          id: 1,
          owner: "me",
          kind: "fz",
          label: "Stiftung",
          amount: 120_000,
          year: 2031,
        },
      ]),
    );
    // Left unchanged, nothing is stored again: the save that empties the
    // name is the very next one.
    const saves = server.saved.length;
    fireEvent.blur(pot().getByLabelText("Bezeichnung (freiwillig)"));
    fireEvent.change(pot().getByLabelText("Bezeichnung (freiwillig)"), {
      target: { value: "" },
    });
    fireEvent.blur(pot().getByLabelText("Bezeichnung (freiwillig)"));
    await waitFor(() =>
      expect(stored(server)?.assets[0]).not.toHaveProperty("label"),
    );
    expect(server.saved).toHaveLength(saves + 1);

    // A second one, hers, then his is removed: hers stays, and keeps its
    // number.
    const maria = within(screen.getByRole("group", { name: "Maria" }));
    fireEvent.click(maria.getByRole("button", { name: "Guthaben hinzufügen" }));
    await waitFor(() => expect(stored(server)?.assets).toHaveLength(2));
    fireEvent.click(
      within(screen.getByRole("group", { name: "Jan" })).getByRole("button", {
        name: "Entfernen",
      }),
    );
    await waitFor(() =>
      expect(stored(server)?.assets).toEqual([
        { id: 2, owner: "partner", kind: "pk", amount: 0, year: 0 },
      ]),
    );
  });

  it("keeps what is typed into a pot when the one above it goes", async () => {
    const server = await open({ ...ZURICH, tax: ENTERED });
    const jan = () => within(screen.getByRole("group", { name: "Jan" }));
    // Typed into his second pot, not left yet.
    const amount = jan().getAllByLabelText("Betrag, in Franken")[1];
    fireEvent.change(amount, { target: { value: "70'000" } });
    fireEvent.click(jan().getAllByRole("button", { name: "Entfernen" })[0]);
    await waitFor(() => expect(stored(server)?.assets).toHaveLength(2));
    const left = jan().getByLabelText("Betrag, in Franken");
    expect(left).toHaveValue("70'000");
    fireEvent.blur(left);
    await waitFor(() =>
      expect(stored(server)?.assets).toEqual([
        { ...ENTERED.assets[1], amount: 70_000 },
        ENTERED.assets[2],
      ]),
    );
  });

  it("offers the capital of pension or capital, once", async () => {
    const server = fakeServer({ ...ZURICH, tax: { assets: [] } });
    const variant = (capital: number) => ({
      share: 50,
      pension: 0,
      capital,
      lasts: 0,
      forever: false,
    });
    server.comparison = {
      me: { rate: 600, variants: [variant(0), variant(250_000), variant(0)] },
    };
    history.replaceState(null, "", "/taxes");
    render(<App />);
    fireEvent.click(
      await screen.findByRole("button", {
        name: "Kapital aus «Rente oder Kapital» übernehmen: CHF 250'000",
      }),
    );
    await waitFor(() =>
      expect(stored(server)?.assets).toEqual([
        { id: 1, owner: "me", kind: "pk", amount: 250_000, year: 0 },
      ]),
    );
    // With a pension fund pot there, the next one is a pillar 3a, and the
    // offer is gone.
    expect(screen.queryByRole("button", { name: /übernehmen/ })).toBeNull();
    const jan = within(screen.getByRole("group", { name: "Jan" }));
    fireEvent.click(jan.getByRole("button", { name: "Guthaben hinzufügen" }));
    await waitFor(() => expect(stored(server)?.assets[1]?.kind).toBe("3a"));
  });

  it("shows the plan next to everything in one year", async () => {
    await open({ ...ZURICH, tax: ENTERED }, WORKED);
    const plan = way("Dein Plan");
    const first = within(await plan.findByRole("region", { name: "2029" }));
    expect(first.getByText("CHF 100'000")).toBeVisible();
    expect(first.getByText("CHF 360")).toBeVisible();
    expect(first.getByText("CHF 720")).toBeVisible();
    expect(first.getByText("CHF 1'080")).toBeVisible();
    expect(first.getByText("CHF 100")).toBeVisible();
    expect(first.getByText("CHF 2'260")).toBeVisible();
    expect(plan.getByRole("region", { name: "2030" })).toBeVisible();
    const all = within(
      plan.getByRole("region", { name: "Alle Jahre zusammen" }),
    );
    expect(all.getByText("CHF 600'000")).toBeVisible();
    expect(all.getByText("CHF 62'360")).toBeVisible();
    // One year needs no sum of its own.
    const together = way("Alles im selben Jahr");
    expect(together.getByText("CHF 75'100")).toBeVisible();
    expect(
      together.queryByRole("region", { name: "Alle Jahre zusammen" }),
    ).toBeNull();
    expect(
      screen.getByText(
        "Dein Plan kostet CHF 12'740 weniger Steuern als der Bezug von allem im selben Jahr.",
      ),
    ).toBeVisible();
    // The stored entries are on the page, each pot under its owner.
    expect(screen.getByLabelText("Wohngemeinde")).toHaveValue("261");
    expect(group("Maria").getByLabelText("Betrag, in Franken")).toHaveValue(
      "100'000",
    );
    expect(group("Jan").getAllByLabelText("Art")).toHaveLength(2);
    expect(
      screen.getByText(/bei Ehepaaren und eingetragenen Partnern/),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Quellen: DBG Art. 36 und 38, Tarif 2027. Steuergesetz des Kantons Zürich §§ 35 und 37, Tarif 2026. Steuerfüsse 2026: Statistisches Amt des Kantons Zürich. Gemeinden: Amtliches Gemeindeverzeichnis des Bundesamts für Statistik, Stand 1. Januar 2026./,
      ),
    ).toBeVisible();
  });

  it("says which way the difference goes, or that there is none", async () => {
    const one = sum([year(2030, 600_000, 12_500)]);
    const server = await open(
      { ...ZURICH, tax: ENTERED },
      {
        ...WORKED,
        plan: one,
        together: one,
        varies: true,
      },
    );
    expect(
      await screen.findByText(
        "Dein Plan zieht alles im selben Jahr: Es gibt keinen Unterschied.",
      ),
    ).toBeVisible();
    expect(
      screen.getByText(/je nach Ortsteil verschiedene Steuerfüsse/),
    ).toBeVisible();
    // Two years that cost what one does: equal, yet not the same year.
    const two = sum([year(2029, 100_000, 2_500), year(2030, 500_000, 10_000)]);
    two.total = one.total;
    server.taxes = { ...WORKED, plan: two, together: one };
    fireEvent.change(screen.getByLabelText("Konfession von Jan"), {
      target: { value: "catholic" },
    });
    expect(
      await screen.findByText(
        "Dein Plan kostet gleich viel Steuern wie der Bezug von allem im selben Jahr.",
      ),
    ).toBeVisible();
    // Tariffs differ by year: a plan may cost more.
    const dearer = sum([
      year(2029, 100_000, 2_500),
      year(2030, 500_000, 12_090),
    ]);
    server.taxes = { ...WORKED, plan: dearer, together: one };
    fireEvent.change(screen.getByLabelText("Konfession von Jan"), {
      target: { value: "none" },
    });
    expect(
      await screen.findByText(
        "Dein Plan kostet CHF 12'640 mehr Steuern als der Bezug von allem im selben Jahr.",
      ),
    ).toBeVisible();
  });

  it("says what is not in the sums yet", async () => {
    const federal: Answer = {
      plan: sum([
        {
          ...year(2030, 500_000, 10_000),
          canton: 0,
          municipality: 0,
          church: 0,
          total: 10_000,
        },
      ]),
      cantonal: false,
      municipal: false,
      church: false,
      editions: { federal: 2027 },
    };
    federal.together = federal.plan;
    // The server has no tariff for the canton.
    const server = await open({ ...COUPLE, tax: ENTERED }, federal);
    expect(
      await screen.findByText(
        /Für den Kanton Bern ist der Tarif noch nicht hinterlegt/,
      ),
    ).toBeVisible();
    const plan = way("Dein Plan");
    expect(plan.getAllByText("noch offen")).toHaveLength(3);
    expect(
      screen.getByText(/Quellen: DBG Art. 36 und 38, Tarif 2027. Gemeinden/),
    ).toBeVisible();
    expect(screen.queryByText(/Steuergesetz des Kantons/)).toBeNull();
    // Zurich without a municipality: the canton's tax is in, the rest open.
    server.taxes = {
      ...federal,
      cantonal: true,
      editions: { federal: 2027, canton: 2026 },
    };
    fireEvent.change(screen.getByLabelText("Konfession von Jan"), {
      target: { value: "none" },
    });
    expect(await screen.findByText(/Ohne Wohngemeinde fehlen/)).toBeVisible();
    await waitFor(() =>
      expect(way("Dein Plan").getAllByText("noch offen")).toHaveLength(2),
    );
    expect(screen.queryByText(/noch nicht hinterlegt/)).toBeNull();
    // With the municipality but a confession missing, the church tax alone.
    server.taxes = { ...WORKED, church: false };
    fireEvent.change(screen.getByLabelText("Konfession von Jan"), {
      target: { value: "" },
    });
    expect(
      await screen.findByText(/Solange eine Konfession fehlt/),
    ).toBeVisible();
    const first = within(
      way("Dein Plan").getByRole("region", { name: "2029" }),
    );
    expect(first.getAllByText("noch offen")).toHaveLength(1);
    expect(first.getByText("CHF 1'080")).toBeVisible();
  });

  it("lists the municipalities by name and drops one that is not among them", async () => {
    const server = fakeServer({
      ...ZURICH,
      tax: { ...ENTERED, municipality: 351 },
    });
    server.municipalities = {
      ZH: [
        { number: 198, name: "Uster" },
        { number: 261, name: "Zürich" },
        { number: 295, name: "Horgen" },
        { number: 9, name: "Äugst" },
      ],
    };
    history.replaceState(null, "", "/taxes");
    render(<App />);
    const place = await screen.findByLabelText("Wohngemeinde");
    // Still loading, the stored one stands; Bern is none of Zurich's.
    await within(place).findByRole("option", { name: "Uster" });
    expect(place).toHaveValue("");
    expect(
      within(place)
        .getAllByRole("option")
        .map((o) => o.textContent),
    ).toEqual(["Bitte wählen", "Äugst", "Horgen", "Uster", "Zürich"]);
  });

  it("puts a name back that could not be stored", async () => {
    const server = await open({ ...ZURICH, tax: ENTERED });
    const label = group("Jan").getAllByLabelText("Bezeichnung (freiwillig)")[1];
    expect(label).toHaveValue("Bank");
    server.fail = 500;
    fireEvent.change(label, { target: { value: "Versicherung" } });
    fireEvent.blur(label);
    await waitFor(() => expect(label).toHaveValue("Bank"));
  });

  it("takes no more pots than the server stores", async () => {
    const assets = Array.from({ length: 30 }, (_, n) => ({
      id: n + 1,
      owner: "me" as const,
      kind: "3a" as const,
      amount: 1000,
      year: 2030,
    }));
    await open({ ...ZURICH, tax: { assets } });
    expect(
      group("Jan").getByRole("button", { name: "Guthaben hinzufügen" }),
    ).toBeDisabled();
    expect(
      group("Maria").getByRole("button", { name: "Guthaben hinzufügen" }),
    ).toBeDisabled();
  });

  it("asks for no confession where the churches levy no tax", async () => {
    const geneva = {
      ...COUPLE,
      answers: { ...COUPLE.answers, canton: "GE" },
      tax: { assets: ENTERED.assets },
    };
    // Without a commune yet: its tax alone is missing.
    const server = await open(geneva, {
      ...WORKED,
      municipal: false,
      churchless: true,
    });
    expect(
      await screen.findByText(
        "Ohne Wohngemeinde fehlt die Gemeindesteuer in den Summen.",
      ),
    ).toBeVisible();
    expect(screen.getByRole("heading", { name: "Wohnort" })).toBeVisible();
    expect(
      screen.getByText(/Eine Kirchensteuer gibt es in diesem Kanton nicht/),
    ).toBeVisible();
    expect(
      screen.getByText(/an Bund, Kanton und Gemeinde, getrennt/),
    ).toBeVisible();
    expect(screen.queryByLabelText(/Konfession/)).toBeNull();
    const first = () =>
      within(way("Dein Plan").getByRole("region", { name: "2029" }));
    expect(first().queryByText("Kirche")).toBeNull();
    expect(first().getAllByText("noch offen")).toHaveLength(1);
    server.taxes = { ...WORKED, churchless: true };
    fireEvent.click(
      group("Jan").getByRole("button", { name: "Guthaben hinzufügen" }),
    );
    await waitFor(() => expect(first().queryByText("noch offen")).toBeNull());
    expect(
      screen.getByText(
        /Gesetz über die Besteuerung der natürlichen Personen des Kantons Genf \(LIPP\) Art. 41 und 45, Tarif 2026. Gemeindezuschläge 2026: Kanton Genf/,
      ),
    ).toBeVisible();
  });

  it("asks for no confession there even without a result", async () => {
    const server = fakeServer({
      ...COUPLE,
      answers: { ...COUPLE.answers, canton: "VD" },
      tax: { assets: ENTERED.assets },
    });
    server.failTaxes = true;
    history.replaceState(null, "", "/taxes");
    render(<App />);
    expect(
      await screen.findByText("Die Steuern konnten nicht berechnet werden."),
    ).toBeVisible();
    expect(screen.getByRole("heading", { name: "Wohnort" })).toBeVisible();
    expect(screen.queryByLabelText(/Konfession/)).toBeNull();
  });

  it("says that a commune's fractions levy a tax of their own", async () => {
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "VD" }, tax: ENTERED },
      { ...WORKED, churchless: true, varies: true },
    );
    expect(
      await screen.findByText(/erheben die Fraktionen eine eigene Steuer/),
    ).toBeVisible();
    expect(screen.queryByText(/je nach Ortsteil/)).toBeNull();
  });

  it("says what sets Lucerne, Basel-Landschaft and Ticino apart", async () => {
    const inCanton = (canton: string, household = "married") => ({
      ...COUPLE,
      answers: { ...COUPLE.answers, canton, household },
      tax: ENTERED,
    });
    // Ticino: the conversion by age, a church not on record, the sources.
    await open(inCanton("TI"), {
      ...WORKED,
      church: false,
      unrecorded: true,
    });
    expect(
      await screen.findByText(/Wie die Kirche der gewählten Konfession/),
    ).toBeVisible();
    expect(screen.queryByText(/Solange eine Konfession fehlt/)).toBeNull();
    expect(
      screen.getByText(/Als Alter gilt das Jahr der Auszahlung/),
    ).toBeVisible();
    expect(
      screen.getByText(/Steuergesetz des Kantons Tessin \(LT\) Art. 35 und 38/),
    ).toBeVisible();
    expect(screen.getByText(/Divisione delle contribuzioni/)).toBeVisible();
    cleanup();
    // Without a year of birth: the federal tax alone, and why.
    const federal: Answer = {
      ...WORKED,
      cantonal: false,
      municipal: false,
      church: false,
      needsBirth: true,
      editions: { federal: 2027 },
    };
    await open(inCanton("TI"), federal);
    expect(
      await screen.findByText(/Ohne Geburtsdatum und Geschlecht/),
    ).toBeVisible();
    expect(screen.queryByText(/noch nicht hinterlegt/)).toBeNull();
    cleanup();
    // Basel-Landschaft taxes spouses apart.
    await open(inCanton("BL"), WORKED);
    expect(
      await screen.findByText(/besteuert die Bezüge jeder Person für sich/),
    ).toBeVisible();
    expect(screen.getByText(/§ 36, Tarif 2026/)).toBeVisible();
    cleanup();
    // Lucerne has one rate for all: a parent's tariff holds at the
    // Confederation alone.
    await open(inCanton("LU", "single"), WORKED);
    expect(
      await screen.findByText(
        /Der Kanton Luzern besteuert Kapitalbezüge für alle zum gleichen Satz/,
      ),
    ).toBeVisible();
    expect(screen.getByText(/Steuereinheiten 2026/)).toBeVisible();
    expect(screen.queryByText(/Als Alter gilt/)).toBeNull();
  });

  it("says what sets Thurgau apart", async () => {
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "TG" }, tax: ENTERED },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Steuergesetz des Kantons Thurgau § 39, Stand 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(/Amt für Daten und Statistik des Kantons Thurgau/),
    ).toBeVisible();
    expect(screen.getByText(/einwohnerstärksten Ortsteile/)).toBeVisible();
    cleanup();
    // Another canton says nothing of Thurgau's parts.
    await open(ZURICH, WORKED);
    expect(screen.queryByText(/einwohnerstärksten Ortsteile/)).toBeNull();
  });

  it("says what sets Basel-Stadt apart", async () => {
    const inCanton = (household = "married") => ({
      ...COUPLE,
      answers: { ...COUPLE.answers, canton: "BS", household },
      tax: ENTERED,
    });
    await open(inCanton(), WORKED);
    expect(
      await screen.findByText(
        /Kanton Basel-Stadt besteuert die Bezüge jeder Person für sich/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steuergesetz des Kantons Basel-Stadt §§ 39 und 228, Tarif 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steuerfüsse 2026 von Riehen und Bettingen: Steuerverwaltung Basel-Stadt/,
      ),
    ).toBeVisible();
    cleanup();
    // One rate for all: a single parent's tariff holds at the Confederation
    // alone.
    await open(inCanton("single"), WORKED);
    expect(
      await screen.findByText(
        /Der Kanton Basel-Stadt besteuert Kapitalbezüge für alle zum gleichen Satz/,
      ),
    ).toBeVisible();
  });

  it("says what sets Uri apart", async () => {
    await open(
      {
        ...COUPLE,
        answers: { ...COUPLE.answers, canton: "UR", household: "single" },
        tax: ENTERED,
      },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Gesetz über die direkten Steuern im Kanton Uri Art. 45, Stand 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(/Steuerfüsse 2026: Amt für Steuern des Kantons Uri/),
    ).toBeVisible();
    // One rate for all: a single parent's tariff holds at the Confederation
    // alone.
    expect(
      screen.getByText(
        /Der Kanton Uri besteuert Kapitalbezüge für alle zum gleichen Satz/,
      ),
    ).toBeVisible();
  });

  it("says what sets Glarus apart", async () => {
    await open(
      {
        ...COUPLE,
        answers: { ...COUPLE.answers, canton: "GL", household: "single" },
        tax: ENTERED,
      },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Steuergesetz des Kantons Glarus Art. 36, Stand 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Gemeinde- und Kirchensteuern 2026: Steuerverwaltung des Kantons Glarus/,
      ),
    ).toBeVisible();
    // One rate for all: a single parent's tariff holds at the Confederation
    // alone.
    expect(
      screen.getByText(
        /Der Kanton Glarus besteuert Kapitalbezüge für alle zum gleichen Satz/,
      ),
    ).toBeVisible();
  });

  it("says what sets Obwalden apart", async () => {
    await open(
      {
        ...COUPLE,
        answers: { ...COUPLE.answers, canton: "OW", household: "single" },
        tax: ENTERED,
      },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Steuergesetz des Kantons Obwalden Art. 38 und 40, Stand 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steuerfüsse 2026: Steuerverwaltung des Kantons Obwalden/,
      ),
    ).toBeVisible();
    // One rate for all: a single parent's tariff holds at the Confederation
    // alone.
    expect(
      screen.getByText(
        /Der Kanton Obwalden besteuert Kapitalbezüge für alle zum gleichen Satz/,
      ),
    ).toBeVisible();
  });

  it("says where Appenzell Ausserrhoden's figures are from", async () => {
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "AR" }, tax: ENTERED },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Steuergesetz des Kantons Appenzell Ausserrhoden Art. 41, Tarif 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steuerfüsse 2026: Steuerverwaltung des Kantons Appenzell Ausserrhoden/,
      ),
    ).toBeVisible();
  });

  it("says where Jura's figures are from", async () => {
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "JU" }, tax: ENTERED },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Steuergesetz des Kantons Jura \(LI\) Art. 37, Tarif 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steueranlagen 2026 der Gemeinden und Kirchensteuersätze: Kanton Jura, Service des contributions/,
      ),
    ).toBeVisible();
  });

  it("says where Schaffhausen's figures are from", async () => {
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "SH" }, tax: ENTERED },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Gesetz über die direkten Steuern des Kantons Schaffhausen Art. 38 und 40, Tarif 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steuerfüsse 2026: Steuerverwaltung des Kantons Schaffhausen/,
      ),
    ).toBeVisible();
  });

  it("says where Graubünden's figures are from", async () => {
    // The indexed amounts hold from the tax period 2025, which is the tariff year the result names.
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "GR" }, tax: ENTERED },
      { ...WORKED, editions: { ...WORKED.editions, canton: 2025 } },
    );
    expect(
      await screen.findByText(
        /Steuergesetz für den Kanton Graubünden Art. 39 und 40a, Tarif 2025; teuerungsbereinigte Beträge nach dem Kantonsblatt der Eidgenössischen Steuerverwaltung/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Gemeindesteuerfüsse 2026: Steuerverwaltung des Kantons Graubünden/,
      ),
    ).toBeVisible();
  });

  it("says where Nidwalden's figures are from", async () => {
    await open(
      {
        ...COUPLE,
        answers: { ...COUPLE.answers, canton: "NW", household: "single" },
        tax: ENTERED,
      },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Steuergesetz des Kantons Nidwalden Art. 40 und 42, Tarif 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steuerfüsse 2026, Rabatte abgezogen: Kantonales Steueramt Nidwalden/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Der Kanton Nidwalden besteuert Kapitalbezüge für alle zum gleichen Satz/,
      ),
    ).toBeVisible();
  });

  it("asks for no confession in Neuchâtel and names its sources", async () => {
    // The tariff's periods run from 2024, the year the result names.
    await open(
      {
        ...COUPLE,
        answers: { ...COUPLE.answers, canton: "NE", household: "single" },
        tax: ENTERED,
      },
      {
        ...WORKED,
        churchless: true,
        editions: { ...WORKED.editions, canton: 2024 },
      },
    );
    expect(screen.queryByLabelText(/Konfession/)).toBeNull();
    expect(
      await screen.findByText(
        /Gesetz über die direkten Steuern des Kantons Neuenburg \(LCdir\) Art. 40bquater und 42, Tarif 2024/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Gemeindekoeffizienten 2026: Kanton Neuenburg, Service des contributions/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Der Kanton Neuenburg sieht das für Kapitalbezüge nicht vor/,
      ),
    ).toBeVisible();
  });

  it("says where Fribourg's figures are from", async () => {
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "FR" }, tax: ENTERED },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Gesetz über die direkten Kantonssteuern des Kantons Freiburg \(DStG\) Art. 39, Tarif 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Gemeindesteuerfüsse 2026: Kanton Freiburg, Amt für Gemeinden; Steuerfüsse der Pfarreien: Open Data des Kantons Freiburg/,
      ),
    ).toBeVisible();
  });

  it("says where Solothurn's figures are from", async () => {
    await open(
      { ...COUPLE, answers: { ...COUPLE.answers, canton: "SO" }, tax: ENTERED },
      WORKED,
    );
    expect(
      await screen.findByText(
        /Steuergesetz des Kantons Solothurn §§ 44 und 47, Tarif 2026/,
      ),
    ).toBeVisible();
    expect(
      screen.getByText(
        /Steuerfüsse 2026: Amt für Gemeinden des Kantons Solothurn; Dornach nach Beschluss des Regierungsrats vom 30. Juni 2026/,
      ),
    ).toBeVisible();
  });

  it("asks each of an unmarried couple for children, spouses not", async () => {
    const server = await open({
      ...COUPLE,
      answers: { ...COUPLE.answers, canton: "VD", household: "unmarried" },
    });
    expect(screen.queryByLabelText(/Konfession/)).toBeNull();
    expect(screen.getByLabelText("Kinder im Haushalt von Jan")).toBeVisible();
    expect(
      screen.getByText(
        /Der Kanton Waadt sieht das für Kapitalbezüge nicht vor/,
      ),
    ).toBeVisible();
    fireEvent.change(screen.getByLabelText("Kinder im Haushalt von Maria"), {
      target: { value: "yes" },
    });
    await waitFor(() => expect(stored(server)?.partnerParent).toBe(true));
    expect(stored(server)?.parent).toBeUndefined();
    expect(screen.getByText(/Es zählt das Jahr des Bezugs/)).toBeVisible();
    // Both: common children count for one of them.
    expect(screen.queryByText(/nur für einen von euch/)).toBeNull();
    fireEvent.change(screen.getByLabelText("Kinder im Haushalt von Jan"), {
      target: { value: "yes" },
    });
    expect(await screen.findByText(/nur für einen von euch/)).toBeVisible();
    cleanup();
    await open(ZURICH);
    expect(screen.queryByLabelText(/Kinder im Haushalt/)).toBeNull();
    expect(screen.queryByText(/Tarif der Verheirateten/)).toBeNull();
  });

  it("plans one person without names, taxed alone", async () => {
    const single = {
      ...ZURICH,
      answers: { ...ZURICH.answers, household: "single" },
    };
    const server = await open(single);
    expect(screen.getByLabelText("Konfession")).toBeVisible();
    expect(screen.queryByText(/Konfession von/)).toBeNull();
    expect(screen.queryByRole("group", { name: "Jan" })).toBeNull();
    expect(screen.queryByText(/bei Ehepaaren/)).toBeNull();
    // Taxed alone: asked for children, which spouses are not.
    expect(screen.getByText(/nach dem Tarif der Verheirateten/)).toBeVisible();
    fireEvent.change(screen.getByLabelText("Kinder im Haushalt"), {
      target: { value: "yes" },
    });
    await waitFor(() => expect(stored(server)?.parent).toBe(true));
    fireEvent.change(screen.getByLabelText("Kinder im Haushalt"), {
      target: { value: "no" },
    });
    await waitFor(() => expect(stored(server)?.parent).toBeUndefined());
    fireEvent.click(
      screen.getByRole("button", { name: "Guthaben hinzufügen" }),
    );
    await waitFor(() => expect(stored(server)?.assets).toHaveLength(1));
  });

  it("says so when the taxes cannot be worked out, and tries again", async () => {
    const server = fakeServer({ ...ZURICH, tax: ENTERED });
    server.taxes = WORKED;
    server.failTaxes = true;
    // No list of municipalities either: the stored one stays what it is.
    server.municipalities = false;
    history.replaceState(null, "", "/taxes");
    render(<App />);
    const failed = (
      await screen.findByText("Die Steuern konnten nicht berechnet werden.")
    ).closest<HTMLElement>("[role=alert]")!;
    expect(screen.getByLabelText("Wohngemeinde")).toHaveValue("261");
    expect(screen.queryByText(/Quellen/)).toBeNull();
    server.failTaxes = false;
    fireEvent.click(
      within(failed).getByRole("button", { name: "Noch einmal versuchen" }),
    );
    expect(
      await screen.findByRole("heading", { name: "Dein Plan" }),
    ).toBeVisible();
    expect(screen.queryByText(/Gemeinden: Amtliches/)).toBeNull();
  });

  it("says so when the municipalities cannot be loaded, and tries again", async () => {
    const server = fakeServer(ZURICH);
    server.municipalities = false;
    history.replaceState(null, "", "/taxes");
    render(<App />);
    const missing = (
      await screen.findByText("Die Gemeinden konnten nicht geladen werden.")
    ).closest<HTMLElement>("[role=alert]")!;
    // Failing again, it says so again.
    fireEvent.click(
      within(missing).getByRole("button", { name: "Noch einmal versuchen" }),
    );
    await waitFor(() => expect(server.listed).toBeGreaterThanOrEqual(2));
    const again = (
      await screen.findByText("Die Gemeinden konnten nicht geladen werden.")
    ).closest<HTMLElement>("[role=alert]")!;
    server.municipalities = PLACES;
    fireEvent.click(
      within(again).getByRole("button", { name: "Noch einmal versuchen" }),
    );
    await within(screen.getByLabelText("Wohngemeinde")).findByRole("option", {
      name: "Uster",
    });
    expect(
      screen.queryByText("Die Gemeinden konnten nicht geladen werden."),
    ).toBeNull();
  });

  it("drops the partner's pots with the partner", async () => {
    // Whether the partner lives with children goes too: a later one is
    // someone else.
    const server = await open({
      ...ZURICH,
      tax: { ...ENTERED, partnerParent: true },
    });
    fireEvent.click(
      within(screen.getByRole("navigation", { name: "Hauptmenü" })).getByRole(
        "button",
        { name: "Dein Stand" },
      ),
    );
    fireEvent.click(
      await screen.findByRole("button", { name: /Haushalt.*ändern/ }),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Allein" }));
    await waitFor(() =>
      expect(stored(server)).toEqual({
        municipality: 261,
        confession: "reformed",
        assets: ENTERED.assets.slice(0, 2),
      }),
    );
  });
});
