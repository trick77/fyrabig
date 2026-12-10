import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "./App";
import { COUPLE, fakeServer } from "./test/server";

const button = (name: string | RegExp) => screen.getByRole("button", { name });
const click = (name: string | RegExp) => fireEvent.click(button(name));
const type = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
const next = () => click("Weiter");
const birth = (d: string, m: string, y: string) => {
  type("Tag", d);
  type("Monat", m);
  type("Jahr", y);
  next();
};

describe("first visit", () => {
  it("says what it is and what it needs before asking, without a menu", async () => {
    fakeServer();
    render(<App />);
    expect(await screen.findByText(/Willkommen bei fyrabig/)).toBeVisible();
    expect(screen.getByText("Für dieses Gespräch")).toBeVisible();
    expect(screen.getByText("Dein Wohnkanton")).toBeVisible();
    expect(screen.getByText("AHV-Rentenvorausberechnung")).toBeVisible();
    expect(screen.getByText("Neun kurze Fragen")).toBeVisible();
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(screen.queryByText("Wie soll ich dich ansprechen?")).toBeNull();
    expect(screen.queryByRole("button", { name: "Neu beginnen" })).toBeNull();
  });

  it("walks someone alone through to the overview, saving every answer", async () => {
    const server = fakeServer();
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Los geht’s" }));

    await screen.findByText("Wie soll ich dich ansprechen?");
    expect(screen.getByText("Frage 1 von 9")).toBeVisible();
    type("Vorname oder Spitzname", "  Eva ");
    next();
    await screen.findByText("Danke, Eva.");
    expect(server.profile.answers.name).toBe("Eva");

    birth("12", "03", "1968");
    await screen.findByText(/Welches Geschlecht steht in deinem Ausweis/);
    expect(server.profile.answers.birth).toBe("1968-03-12");
    click("Frau");
    await screen.findByText(/allein oder zu zweit/);
    click("Allein");

    await screen.findByText(/In welchem Kanton/);
    fireEvent.change(screen.getByLabelText("Kanton wählen"), {
      target: { value: "ZH" },
    });
    next();
    await screen.findByText(/Wie arbeitest du heute/);
    click("Zurzeit nicht erwerbstätig");

    // No workload for someone not working, and the pension asked for
    // instead of the job.
    await screen.findByText(/Wann möchtest du deine AHV-Rente beziehen, Eva/);
    expect(screen.queryByText("Mit welchem Pensum?")).toBeNull();
    expect(screen.queryByText(/mit reduziertem Pensum/)).toBeNull();
    click("Weiss ich noch nicht");

    await screen.findByText(/Welche Vorsorge und welches Vermögen hast du/);
    expect(button("Nichts davon, weiter")).toBeVisible();
    click("Säule 3a");
    click("Wohneigentum");
    click("Säule 3a");
    click("Säule 3a");
    next();

    await screen.findByText(/Welche Unterlagen hast du/);
    click("Nichts davon, weiter");

    await screen.findByText(/Was beschäftigt dich am meisten/);
    expect(screen.queryByRole("navigation")).toBeNull();
    click("Steuern beim Bezug");
    next();

    await screen.findByText(/Das war die letzte Frage. Danke, Eva/);
    expect(screen.getByRole("navigation")).toBeVisible();
    expect(screen.getByText("Alle neun Fragen beantwortet")).toBeVisible();
    expect(server.profile).toEqual({
      // The start and ten answers, each saved on the one before.
      revision: 11,
      language: "de",
      started: true,
      completed: true,
      answers: {
        name: "Eva",
        birth: "1968-03-12",
        sex: "female",
        household: "single",
        canton: "ZH",
        work: "none",
        when: "unknown",
        inventory: { me: ["3a", "home"] },
        docs: { me: [] },
        concerns: ["taxes"],
      },
    });

    click("Deinen Stand ansehen");
    expect(
      await screen.findByRole("heading", { name: "Das wissen wir, Eva." }),
    ).toBeVisible();
    expect(screen.getByText(/fehlen noch 6 Unterlagen/)).toBeVisible();
    expect(
      screen.getByText(
        "Dafür brauchen wir noch: Vorsorgeausweis der Pensionskasse, Auszüge der Säule-3a-Konten, Letzte Steuererklärung",
      ),
    ).toBeVisible();
  });

  it("refuses a date that is none, and says how to enter one", async () => {
    fakeServer({
      revision: 1,
      language: "de",
      started: true,
      completed: false,
      answers: { name: "Eva" },
    });
    render(<App />);
    await screen.findByText(/Wann bist du geboren/);
    birth("31", "02", "1968");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Bitte als Tag, Monat und Jahr eingeben",
    );
    type("Tag", "28");
    expect(screen.queryByRole("alert")).toBeNull();
    next();
    await screen.findByText(/Welches Geschlecht steht in deinem Ausweis/);
  });
});

describe("coming back", () => {
  it("picks up where the conversation was left and says so", async () => {
    const server = fakeServer({
      revision: 1,
      language: "de",
      started: true,
      completed: false,
      answers: {
        name: "Jan",
        birth: "1968-03-12",
        sex: "male",
        household: "married",
      },
    });
    render(<App />);
    expect(
      await screen.findByText(
        "Willkommen zurück, Jan. Wir waren bei «Haushalt».",
      ),
    ).toBeVisible();
    expect(screen.getByText("Wie heisst dein Partner?")).toBeVisible();
    expect(screen.getByText("Frage 3 von 9")).toBeVisible();
    type("Vorname", "Maria");
    // Enter that only confirms an input method's candidate sends nothing.
    fireEvent.keyDown(screen.getByLabelText("Vorname"), {
      key: "Enter",
      isComposing: true,
    });
    fireEvent.keyDown(screen.getByLabelText("Vorname"), { key: "Enter" });
    await screen.findByText("Und wann ist Maria geboren?");
    expect(server.saved).toHaveLength(1);
    // Said once, not after every answer.
    expect(screen.queryByText(/Willkommen zurück/)).toBeNull();
  });

  it("opens the overview once the conversation is finished", async () => {
    fakeServer(COUPLE);
    render(<App />);
    expect(
      await screen.findByRole("heading", { name: "Das wissen wir, Jan." }),
    ).toBeVisible();
    const nav = within(screen.getByRole("navigation"));
    expect(nav.getByRole("button", { name: "Dein Stand" })).toHaveAttribute(
      "aria-current",
      "page",
    );
    expect(nav.getByRole("button", { name: "Steuern" })).toBeDisabled();
    expect(
      screen.getByText("Reglement der Pensionskasse (Maria)"),
    ).toBeVisible();
    expect(screen.getByText(/fehlen noch 9 Unterlagen/)).toBeVisible();
  });

  it("asks what a finished conversation was not asked back then", async () => {
    const { when2: _, ...answers } = COUPLE.answers;
    const server = fakeServer({
      ...COUPLE,
      answers: { ...answers, work2: "none", pensum2: undefined },
    });
    render(<App />);
    await screen.findByText("Und Maria: Wann soll die AHV-Rente beginnen?");
    expect(screen.queryByRole("navigation")).toBeNull();
    click("Später");
    await screen.findByText(/Das war die letzte Frage/);
    expect(server.profile.completed).toBe(true);
    expect(server.profile.answers.when2).toBe("later");
  });

  it("asks a household finished before the AHV page for the sex of both", async () => {
    const { sex: _, partnerSex: __, ...answers } = COUPLE.answers;
    const server = fakeServer({ ...COUPLE, answers });
    render(<App />);
    await screen.findByText(/Welches Geschlecht steht in deinem Ausweis/);
    expect(screen.queryByRole("navigation")).toBeNull();
    click("Mann");
    await screen.findByText(
      "Und welches Geschlecht steht im Ausweis von Maria?",
    );
    click("Frau");
    await screen.findByText(/Das war die letzte Frage/);
    expect(server.profile.completed).toBe(true);
    expect(server.profile.answers).toMatchObject({
      sex: "male",
      partnerSex: "female",
    });
  });

  it("takes the language the household chose", async () => {
    fakeServer({ ...COUPLE, language: "it" });
    render(<App />);
    expect(
      await screen.findByRole("heading", {
        name: "Ecco che cosa sappiamo, Jan.",
      }),
    ).toBeVisible();
    expect(document.documentElement.lang).toBe("it-CH");
  });
});

describe("changing an answer", () => {
  it("asks one question again and keeps the rest", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Wohnkanton: ändern" }),
    );
    expect(await screen.findByText("Antwort ändern")).toBeVisible();
    expect(location.pathname).toBe("/conversation");
    expect(screen.getByLabelText("Kanton wählen")).toHaveValue("BE");
    fireEvent.change(screen.getByLabelText("Kanton wählen"), {
      target: { value: "GR" },
    });
    next();
    await screen.findByText("Alle neun Fragen beantwortet");
    expect(server.profile.answers).toEqual({ ...COUPLE.answers, canton: "GR" });
  });

  it("asks assets and documents again when a couple becomes one", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    click("Gespräch");
    await screen.findByText(/Das war die letzte Frage/);
    // From the progress rail this time.
    click("Haushalt");
    fireEvent.click(await screen.findByRole("button", { name: "Allein" }));
    await screen.findByText(/Welche Vorsorge und welches Vermögen hast du/);
    expect(server.profile.answers.partnerName).toBeUndefined();
    expect(screen.getByText("Frage 7 von 9")).toBeVisible();
    // Open questions again: no overview to show, so no menu either.
    expect(server.profile.completed).toBe(false);
    expect(screen.queryByRole("navigation")).toBeNull();
    click("Nichts davon, weiter");
    await screen.findByText(/Welche Unterlagen hast du/);
    click("Nichts davon, weiter");
    await screen.findByText(/Das war die letzte Frage/);
    expect(server.profile.completed).toBe(true);
    expect(screen.getByRole("navigation")).toBeVisible();
  });

  it("keeps a tick list usable when another browser turns one into a couple", async () => {
    const alone = {
      revision: 6,
      language: "de" as const,
      started: true,
      completed: false,
      answers: {
        name: "Eva",
        birth: "1968-03-12",
        sex: "female",
        household: "single",
        canton: "ZH",
        work: "none",
        when: "unknown",
      },
    };
    const server = fakeServer(alone);
    render(<App />);
    await screen.findByText(/Welche Vorsorge und welches Vermögen hast du/);
    click("Pensionskasse");
    // Meanwhile, elsewhere: married, and everything about the partner.
    server.profile = {
      ...alone,
      revision: 10,
      answers: {
        ...alone.answers,
        household: "married",
        partnerName: "Tom",
        partnerBirth: "1966-01-02",
        partnerSex: "male",
        work2: "none",
        when2: "unknown",
      },
    };
    next();
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "an einem anderen Ort geändert",
    );
    // The same question, now asked per person, and it still takes ticks.
    const tom = within(await screen.findByRole("group", { name: "Tom" }));
    fireEvent.click(tom.getByRole("button", { name: "Säule 3a" }));
    next();
    await screen.findByText(/Welche Unterlagen habt ihr/);
    expect(server.profile.answers.inventory).toEqual({
      me: [],
      partner: ["3a"],
      shared: [],
    });
  });

  it("ticks per person for a couple", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Vorsorge: ändern" }),
    );
    const maria = within(await screen.findByRole("group", { name: "Maria" }));
    expect(
      maria.getByRole("button", { name: "Lebensversicherung" }),
    ).toHaveAttribute("aria-pressed", "true");
    fireEvent.click(maria.getByRole("button", { name: "Pensionskasse" }));
    fireEvent.click(
      within(screen.getByRole("group", { name: "Gemeinsam" })).getByRole(
        "button",
        { name: "Wohneigentum" },
      ),
    );
    next();
    await screen.findByText("Alle neun Fragen beantwortet");
    expect(server.profile.answers.inventory).toEqual({
      me: ["pk", "3a"],
      partner: ["pk", "life"],
      shared: [],
    });
  });
});

describe("language", () => {
  it("switches at once and is stored with the profile", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    click("FR");
    expect(
      await screen.findByRole("heading", {
        name: "Voici ce que nous savons, Jan.",
      }),
    ).toBeVisible();
    expect(button("FR")).toHaveAttribute("aria-pressed", "true");
    await waitFor(() => expect(server.profile.language).toBe("fr"));
    expect(localStorage.getItem("ui-language")).toBe("fr");
  });

  it("is kept in the browser until there is a profile to store it with", async () => {
    const server = fakeServer();
    render(<App />);
    await screen.findByText(/Willkommen bei fyrabig/);
    click("EN");
    expect(await screen.findByText(/Welcome to fyrabig/)).toBeVisible();
    click("Let’s go");
    await screen.findByText("What should I call you?");
    expect(server.profile.language).toBe("en");
    // The start is the only save: the choice before it sent none.
    expect(server.saved).toHaveLength(1);
  });

  it("is stored when chosen while the start is still on its way", async () => {
    const server = fakeServer();
    let release = () => {};
    server.hold = new Promise<void>((r) => (release = r));
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Los geht’s" }));
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(1));
    expect(server.saved).toHaveLength(1);
    click("FR");
    server.hold = null;
    release();
    await screen.findByText("Comment dois-je t’appeler ?");
    await waitFor(() => expect(server.profile.language).toBe("fr"));
    expect(server.profile.started).toBe(true);
  });
});

describe("when the server fails", () => {
  it("offers to load again", async () => {
    const server = fakeServer(COUPLE);
    server.fail = 500;
    render(<App />);
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Deine Angaben konnten nicht geladen werden.",
    );
    server.fail = 0;
    click("Noch einmal versuchen");
    expect(
      await screen.findByRole("heading", { name: "Das wissen wir, Jan." }),
    ).toBeVisible();
  });

  it("keeps a language chosen before the profile could be loaded", async () => {
    const server = fakeServer(COUPLE);
    server.fail = 500;
    render(<App />);
    await screen.findByRole("alert");
    click("FR");
    server.fail = 0;
    click("Réessayer");
    expect(
      await screen.findByRole("heading", {
        name: "Voici ce que nous savons, Jan.",
      }),
    ).toBeVisible();
    expect(server.profile.language).toBe("fr");
  });

  it("keeps the question open when an answer cannot be saved", async () => {
    const server = fakeServer({
      revision: 1,
      language: "de",
      started: true,
      completed: false,
      answers: {},
    });
    render(<App />);
    await screen.findByText("Wie soll ich dich ansprechen?");
    server.fail = 500;
    type("Vorname oder Spitzname", "Eva");
    next();
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Das konnte nicht gespeichert werden.",
    );
    expect(screen.getByLabelText("Vorname oder Spitzname")).toHaveValue("Eva");
    expect(screen.queryByText("Danke, Eva.")).toBeNull();
    server.fail = 0;
    next();
    await screen.findByText("Danke, Eva.");
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

describe("when a save is not taken", () => {
  it("says a refusal is not worth repeating", async () => {
    const server = fakeServer({ ...COUPLE, completed: false, revision: 1 });
    history.replaceState(null, "", "/conversation");
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Wohnkanton" }));
    await screen.findByText("Antwort ändern");
    server.fail = 400;
    next();
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Diese Eingabe wurde nicht angenommen.",
    );
    click("Meldung schliessen");
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("shows a failed save in the overview too", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    server.fail = 500;
    click("FR");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "L’enregistrement a échoué.",
    );
    expect(server.profile.language).toBe("de");
  });

  it("shows a failed start over, and keeps everything", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    server.fail = 500;
    click("Neu beginnen");
    click("Ja, alles löschen");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Das konnte nicht gespeichert werden.",
    );
    expect(
      screen.getByRole("heading", { name: "Das wissen wir, Jan." }),
    ).toBeVisible();
    // The next save still goes through.
    server.fail = 0;
    click("IT");
    await waitFor(() => expect(server.profile.language).toBe("it"));
  });

  it("shows what another browser stored instead of writing over it", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    // Meanwhile, on the other tablet.
    server.profile = {
      ...COUPLE,
      revision: 8,
      answers: { ...COUPLE.answers, canton: "GR" },
    };
    click("FR");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Deine Angaben wurden inzwischen an einem anderen Ort geändert.",
    );
    expect(screen.getByText("Graubünden")).toBeVisible();
    expect(server.profile.answers.canton).toBe("GR");
    expect(server.profile.language).toBe("de");
    // From the copy just shown, a save is taken again.
    click("FR");
    await waitFor(() => expect(server.profile.language).toBe("fr"));
    expect(server.profile.answers.canton).toBe("GR");
  });
});

describe("two actions in a row", () => {
  it("stores both, the second on top of the first", async () => {
    const server = fakeServer(COUPLE);
    let release = () => {};
    server.hold = new Promise<void>((r) => (release = r));
    render(<App />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Wohnkanton: ändern" }),
    );
    fireEvent.change(await screen.findByLabelText("Kanton wählen"), {
      target: { value: "GR" },
    });
    next();
    // The answer is still on its way when the language is switched.
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(1));
    expect(server.saved).toHaveLength(1);
    click("FR");
    server.hold = null;
    release();
    await waitFor(() => expect(server.profile.language).toBe("fr"));
    expect(server.profile.answers.canton).toBe("GR");
    expect(server.profile.revision).toBe(9);
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("keeps the first one's failure on screen when the second is stored", async () => {
    const server = fakeServer(COUPLE);
    let release = (_status: number) => {};
    server.hold = new Promise<number>((r) => (release = r));
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    click("FR");
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(1));
    click("IT");
    server.hold = null;
    release(500);
    await waitFor(() => expect(server.profile.language).toBe("it"));
    expect(screen.getByRole("alert")).toBeVisible();
  });

  it("drops the second when the first met another browser's copy", async () => {
    const server = fakeServer(COUPLE);
    let release = () => {};
    server.hold = new Promise<void>((r) => (release = r));
    history.replaceState(null, "", "/conversation");
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Haushalt" }));
    await screen.findByText("Antwort ändern");
    // Meanwhile, on the other tablet.
    server.profile = {
      ...COUPLE,
      revision: 8,
      answers: { ...COUPLE.answers, canton: "GR" },
    };
    click("Allein");
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(1));
    // Clicked on a copy that is about to be replaced.
    click("Allein");
    server.hold = null;
    release();
    expect(await screen.findByRole("alert")).toBeVisible();
    // A save that does go through, behind the dropped one in the queue.
    click("FR");
    await waitFor(() => expect(server.profile.language).toBe("fr"));
    expect(server.saved).toHaveLength(2);
    expect(server.profile.answers.household).toBe("married");
    expect(server.profile.answers.partnerName).toBe("Maria");
  });
});

describe("a save whose response was lost", () => {
  it("is not taken for another browser's when tried again", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    server.lose = true;
    click("FR");
    expect(await screen.findByRole("alert")).toBeVisible();
    expect(server.profile.language).toBe("fr");
    server.lose = false;
    click("FR");
    await waitFor(() => expect(server.saved.length).toBeGreaterThanOrEqual(2));
    // Stored only from the revision the retry took over.
    click("IT");
    await waitFor(() => expect(server.profile.language).toBe("it"));
    expect(screen.queryByRole("alert")).toBeNull();
    expect(server.saved).toHaveLength(3);
  });
});

describe("changing an answer above a question still open", () => {
  it("shows the question being changed, not only up to the gap", async () => {
    // Alone until now; as a couple, the partner's name is open.
    fakeServer({
      revision: 3,
      language: "de",
      started: true,
      completed: false,
      answers: {
        name: "Eva",
        birth: "1968-03-12",
        sex: "female",
        household: "married",
        canton: "ZH",
        work: "none",
      },
    });
    render(<App />);
    await screen.findByText("Wie heisst dein Partner?");
    click("Wohnkanton");
    expect(await screen.findByText("Antwort ändern")).toBeVisible();
    expect(screen.getByLabelText("Kanton wählen")).toHaveValue("ZH");
    fireEvent.change(screen.getByLabelText("Kanton wählen"), {
      target: { value: "GR" },
    });
    next();
    // Back at the gap afterwards.
    expect(await screen.findByLabelText("Vorname")).toBeVisible();
    expect(screen.getByText("Graubünden")).toBeVisible();
  });
});

describe("starting over", () => {
  it("asks first, then deletes everything", async () => {
    const server = fakeServer(COUPLE);
    history.replaceState(null, "", "/conversation");
    render(<App />);
    await screen.findByText(/Das war die letzte Frage/);
    click("Neu beginnen");
    click("Abbrechen");
    expect(server.profile.started).toBe(true);
    click("Neu beginnen");
    click("Ja, alles löschen");
    expect(
      await screen.findByRole("button", { name: "Los geht’s" }),
    ).toBeVisible();
    expect(server.profile.started).toBe(false);
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(location.pathname).toBe("/");
    // The count went on over the reset, and the fresh start goes on from it.
    click("Los geht’s");
    await screen.findByText("Wie soll ich dich ansprechen?");
    expect(server.profile.revision).toBe(9);
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

describe("an answer given while everything is being deleted", () => {
  it("does not land in the empty profile", async () => {
    const server = fakeServer(COUPLE);
    let release = () => {};
    history.replaceState(null, "", "/conversation");
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Haushalt" }));
    await screen.findByText("Antwort ändern");
    server.hold = new Promise<void>((r) => (release = r));
    click("Neu beginnen");
    click("Ja, alles löschen");
    click("Allein");
    server.hold = null;
    release();
    await screen.findByRole("button", { name: "Los geht’s" });
    // A save that does go through, behind the dropped one in the queue.
    click("Los geht’s");
    await screen.findByText("Wie soll ich dich ansprechen?");
    expect(server.saved).toHaveLength(1);
    expect(server.profile.answers).toEqual({});
  });
});

describe("the browser's back button", () => {
  it("moves between conversation and overview", async () => {
    fakeServer(COUPLE);
    render(<App />);
    await screen.findByRole("heading", { name: "Das wissen wir, Jan." });
    click("Gespräch");
    await screen.findByText(/Das war die letzte Frage/);
    expect(location.pathname).toBe("/conversation");
    history.replaceState(null, "", "/");
    fireEvent.popState(window);
    expect(
      await screen.findByRole("heading", { name: "Das wissen wir, Jan." }),
    ).toBeVisible();
  });
});
