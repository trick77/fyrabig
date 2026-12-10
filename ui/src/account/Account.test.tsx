import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "../App";
import { EMPTY, type Profile } from "../entry/questions";
import { COUPLE, JAN, NEXT_CODE, fakeServer } from "../test/server";
import { loadDraft, storeDraft } from "./draft";

const click = (name: string | RegExp) =>
  fireEvent.click(screen.getByRole("button", { name }));
const type = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
const alert = async () => (await screen.findByRole("alert")).textContent;
const overview = () =>
  screen.findByRole("heading", { name: "Das wissen wir, Jan." });

// The conversation finished in this browser, never sent anywhere.
const FINISHED: Profile = { ...COUPLE, revision: 0 };
const PASSWORD = "battery staple";

const fillRegistration = (email: string, password: string, repeat: string) => {
  type("E-Mail-Adresse", email);
  type("Passwort", password);
  type("Passwort wiederholen", repeat);
  click("Konto anlegen");
};

describe("without an account", () => {
  it("keeps the conversation in this browser, and across a reload", async () => {
    const server = fakeServer(EMPTY, true);
    const first = render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: "Los geht’s" }));
    await screen.findByText("Wie soll ich dich ansprechen?");
    type("Vorname oder Spitzname", "Eva");
    click("Weiter");
    await screen.findByText("Danke, Eva.");

    expect(server.saved).toEqual([]);
    expect(server.profile).toEqual(EMPTY);
    expect(loadDraft().answers.name).toBe("Eva");
    expect(screen.getByRole("button", { name: "Anmelden" })).toBeVisible();
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(
      screen.getByText(/bleiben deine Antworten in diesem Browser/),
    ).toBeVisible();
    expect(screen.queryByRole("button", { name: "Abmelden" })).toBeNull();

    first.unmount();
    render(<App />);
    expect(await screen.findByText("Danke, Eva.")).toBeVisible();
    expect(server.saved).toEqual([]);
  });

  it("starts over by forgetting what the browser kept", async () => {
    const server = fakeServer(EMPTY, true);
    storeDraft(FINISHED);
    render(<App />);
    await screen.findByRole("form", { name: "Konto anlegen" });
    click("Neu beginnen");
    click("Ja, alles löschen");
    expect(
      await screen.findByRole("button", { name: "Los geht’s" }),
    ).toBeVisible();
    expect(loadDraft()).toEqual(EMPTY);
    expect(server.saved).toEqual([]);
  });

  it("reads nothing into a draft that is not one", async () => {
    fakeServer(EMPTY, true);
    for (const stored of ["{", "7", `"text"`, `{"answers":3}`, "null"]) {
      localStorage.setItem("draft", stored);
      expect(loadDraft()).toEqual(EMPTY);
    }
    // Whatever revision was written there, no server ever saved it.
    localStorage.setItem("draft", JSON.stringify(COUPLE));
    expect(loadDraft()).toEqual(FINISHED);
  });

  it("ends the conversation with the account, not the overview", async () => {
    const server = fakeServer(EMPTY, true);
    storeDraft(FINISHED);
    render(<App />);
    await screen.findByRole("form", { name: "Konto anlegen" });
    expect(
      screen.getByText("Das war die letzte Frage. Danke, Jan."),
    ).toBeVisible();
    expect(
      screen.queryByRole("button", { name: "Deinen Stand ansehen" }),
    ).toBeNull();
    expect(screen.queryByRole("navigation")).toBeNull();

    // What the page can tell without asking the server.
    fillRegistration("jan", PASSWORD, PASSWORD);
    expect(await alert()).toBe("Das ist keine E-Mail-Adresse.");
    fillRegistration("eva@example.com", "too short", "too short");
    expect(await alert()).toBe("Das Passwort braucht mindestens 10 Zeichen.");
    fillRegistration("eva@example.com", "ä".repeat(37), "ä".repeat(37));
    expect(await alert()).toBe("Das Passwort ist zu lang.");
    fillRegistration("eva@example.com", PASSWORD, "battery stapel");
    expect(await alert()).toBe("Die beiden Passwörter stimmen nicht überein.");
    expect(server.account).toBeNull();

    fillRegistration("eva@example.com", PASSWORD, PASSWORD);
    // The code, and nothing to click past it.
    expect(await screen.findByText(NEXT_CODE)).toBeVisible();
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(screen.queryByRole("contentinfo")).toBeNull();
    expect(screen.queryByText(/Der bisherige Code gilt nicht mehr/)).toBeNull();
    expect(server.account).toEqual({
      email: "eva@example.com",
      password: PASSWORD,
      code: NEXT_CODE,
    });
    // The answers went with the account, and left the browser.
    expect(server.profile).toEqual({ ...FINISHED, revision: 1 });
    await waitFor(() => expect(localStorage.getItem("draft")).toBeNull());

    click("Ich habe ihn notiert");
    expect(await overview()).toBeVisible();
    expect(screen.getByRole("navigation", { name: "Hauptmenü" })).toBeVisible();
    expect(screen.queryByText(NEXT_CODE)).toBeNull();
    expect(screen.getByRole("button", { name: "Abmelden" })).toBeVisible();
  });

  it("says when the address has an account, and leads to the sign-in", async () => {
    const server = fakeServer(EMPTY, true);
    server.account = { ...JAN };
    storeDraft(FINISHED);
    render(<App />);
    await screen.findByRole("form", { name: "Konto anlegen" });
    fillRegistration(JAN.email, PASSWORD, PASSWORD);
    expect(await alert()).toBe("Für diese Adresse gibt es schon ein Konto.");
    expect(server.account.password).toBe(JAN.password);
    // Two ways to the sign-in now: the header's and the one under the form.
    fireEvent.click(screen.getAllByRole("button", { name: "Anmelden" })[1]);
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
    expect(location.pathname).toBe("/login");
  });

  it("says when the server refuses the registration", async () => {
    const server = fakeServer(EMPTY, true);
    storeDraft(FINISHED);
    render(<App />);
    await screen.findByRole("form", { name: "Konto anlegen" });
    for (const [status, text] of [
      [429, /Zu viele Versuche/],
      [400, /Diese Eingabe wurde nicht angenommen/],
      [403, /Neue Konten können hier nicht angelegt werden/],
      [422, /Deine Antworten aus dem Gespräch wurden nicht angenommen/],
      [500, /Das hat nicht geklappt/],
    ] as const) {
      server.fail = status;
      fillRegistration("eva@example.com", PASSWORD, PASSWORD);
      await waitFor(() =>
        expect(screen.getByRole("alert")).toHaveTextContent(text),
      );
    }
    // The answers are still in the browser for the next try.
    expect(loadDraft().answers.name).toBe("Jan");
  });

  it("shows only the sign-in where no account can be opened", async () => {
    const server = fakeServer(EMPTY, true);
    server.registration = false;
    storeDraft(FINISHED);
    render(<App />);
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
    expect(
      screen.getByText("Neue Konten können hier nicht angelegt werden."),
    ).toBeVisible();
    expect(screen.queryByText(/Willkommen bei fyrabig/)).toBeNull();
    expect(screen.queryByRole("form", { name: "Konto anlegen" })).toBeNull();
    expect(
      screen.queryByRole("button", { name: /ein paar Fragen/ }),
    ).toBeNull();
  });
});

describe("signing in", () => {
  const openLogin = async () => {
    fireEvent.click(await screen.findByRole("button", { name: "Anmelden" }));
    await screen.findByRole("heading", { name: "Anmelden" });
  };
  const signIn = (email: string, password: string) => {
    type("E-Mail-Adresse", email);
    type("Passwort", password);
    fireEvent.submit(screen.getByRole("form", { name: "Anmelden" }));
  };

  it("brings the account's profile and drops the browser's draft", async () => {
    const server = fakeServer(COUPLE, true);
    server.account = { ...JAN };
    storeDraft({ ...FINISHED, answers: { ...FINISHED.answers, name: "Eva" } });
    render(<App />);
    await openLogin();

    signIn(JAN.email, "not the password");
    expect(await alert()).toBe("E-Mail-Adresse oder Passwort stimmen nicht.");
    server.throttled = true;
    signIn(JAN.email, JAN.password);
    await waitFor(() =>
      expect(screen.getByRole("alert")).toHaveTextContent(/Zu viele Versuche/),
    );
    expect(server.signedIn).toBe(false);
    // A refused try is not a session that ran out.
    expect(screen.queryByText(/nicht mehr angemeldet/)).toBeNull();

    server.throttled = false;
    signIn(JAN.email, JAN.password);
    expect(await overview()).toBeVisible();
    expect(location.pathname).toBe("/");
    expect(localStorage.getItem("draft")).toBeNull();
    expect(server.saved).toEqual([]);
  });

  it("says so when the browser does not keep the session", async () => {
    const server = fakeServer(COUPLE, true);
    server.account = { ...JAN };
    server.keeps = false;
    storeDraft(FINISHED);
    render(<App />);
    await openLogin();
    signIn(JAN.email, JAN.password);
    expect(await alert()).toMatch(/dein Browser hat sie nicht behalten/);
    expect(screen.getByRole("heading", { name: "Anmelden" })).toBeVisible();
    expect(location.pathname).toBe("/login");
    // Nobody is signed in: what the browser kept stays.
    expect(loadDraft().answers.name).toBe("Jan");
  });

  it("shows a new recovery code even when the session is not kept", async () => {
    const server = fakeServer(COUPLE, true);
    server.account = { ...JAN };
    server.keeps = false;
    history.replaceState(null, "", "/recover");
    render(<App />);
    await screen.findByRole("heading", { name: "Neues Passwort setzen" });
    type("E-Mail-Adresse", JAN.email);
    type("Wiederherstellungscode", JAN.code);
    type("Neues Passwort", PASSWORD);
    type("Passwort wiederholen", PASSWORD);
    click("Passwort setzen");
    // The old code is spent: the new one must be seen whatever else failed.
    expect(await screen.findByText(NEXT_CODE)).toBeVisible();
    click("Ich habe ihn notiert");
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
    expect(await alert()).toMatch(/dein Browser hat sie nicht behalten/);
  });

  it("leads back to the conversation for who has no account", async () => {
    fakeServer(EMPTY, true);
    history.replaceState(null, "", "/login");
    render(<App />);
    await screen.findByRole("heading", { name: "Anmelden" });
    click("Zuerst ein paar Fragen beantworten");
    expect(await screen.findByText(/Willkommen bei fyrabig/)).toBeVisible();
  });

  it("sets a new password for the recovery code", async () => {
    const server = fakeServer(COUPLE, true);
    server.account = { ...JAN };
    render(<App />);
    await openLogin();
    click("Passwort vergessen?");
    await screen.findByRole("heading", { name: "Neues Passwort setzen" });
    expect(location.pathname).toBe("/recover");
    const recover = (code: string) => {
      type("E-Mail-Adresse", JAN.email);
      type("Wiederherstellungscode", code);
      type("Neues Passwort", PASSWORD);
      type("Passwort wiederholen", PASSWORD);
      click("Passwort setzen");
    };
    recover("00000-00000-00000-00000");
    expect(await alert()).toBe("E-Mail-Adresse oder Code stimmen nicht.");

    recover(JAN.code);
    expect(await screen.findByText(NEXT_CODE)).toBeVisible();
    expect(
      screen.getByText(/Der bisherige Code gilt nicht mehr/),
    ).toBeVisible();
    expect(server.account.password).toBe(PASSWORD);
    click("Ich habe ihn notiert");
    expect(await overview()).toBeVisible();
  });

  it("goes back from the recovery to the sign-in", async () => {
    fakeServer(EMPTY, true);
    history.replaceState(null, "", "/recover");
    render(<App />);
    await screen.findByRole("heading", { name: "Neues Passwort setzen" });
    click("Zurück zur Anmeldung");
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
  });

  it("has no sign-in page for who is signed in", async () => {
    fakeServer(COUPLE);
    history.replaceState(null, "", "/login");
    render(<App />);
    expect(await overview()).toBeVisible();
    expect(screen.queryByRole("heading", { name: "Anmelden" })).toBeNull();
  });
});

describe("signed in", () => {
  it("signs out, and nothing of the account stays on the page", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await overview();
    click("Abmelden");
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
    expect(server.signedIn).toBe(false);
    expect(location.pathname).toBe("/login");
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(screen.queryByRole("contentinfo")).toBeNull();
    expect(screen.queryByText(/Jan/)).toBeNull();
    // The conversation of someone new, not the account's.
    click("Zuerst ein paar Fragen beantworten");
    expect(
      await screen.findByRole("button", { name: "Los geht’s" }),
    ).toBeVisible();
  });

  it("says so when signing out fails", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await overview();
    server.fail = 500;
    click("Abmelden");
    expect(await alert()).toMatch(/Das hat nicht geklappt/);
    expect(
      screen.getByRole("heading", { name: "Das wissen wir, Jan." }),
    ).toBeVisible();
  });

  it("changes the password", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await overview();
    click("Konto");
    await screen.findByRole("heading", { name: "Konto" });
    expect(location.pathname).toBe("/account");
    expect(
      screen.getByText("Du bist angemeldet als jan@example.com."),
    ).toBeVisible();
    const change = (current: string, password: string, repeat: string) => {
      type("Bisheriges Passwort", current);
      type("Neues Passwort", password);
      type("Passwort wiederholen", repeat);
      fireEvent.submit(screen.getByRole("form", { name: "Passwort ändern" }));
    };
    change(JAN.password, PASSWORD, "something else");
    expect(await alert()).toBe("Die beiden Passwörter stimmen nicht überein.");
    change("not the password", PASSWORD, PASSWORD);
    expect(await alert()).toBe("Das Passwort stimmt nicht.");
    expect(server.account?.password).toBe(JAN.password);

    change(JAN.password, PASSWORD, PASSWORD);
    expect(await screen.findByRole("status")).toHaveTextContent(
      /Dein Passwort ist geändert/,
    );
    expect(server.account?.password).toBe(PASSWORD);
    expect(screen.getByLabelText("Bisheriges Passwort")).toHaveValue("");
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("hands out a new recovery code for the password", async () => {
    const server = fakeServer(COUPLE);
    history.replaceState(null, "", "/account");
    render(<App />);
    await screen.findByRole("heading", { name: "Konto" });
    const renew = (password: string) => {
      type("Passwort für den neuen Code", password);
      click("Neuen Code erzeugen");
    };
    renew("not the password");
    expect(await alert()).toBe("Das Passwort stimmt nicht.");
    expect(server.account?.code).toBe(JAN.code);

    renew(JAN.password);
    expect(await screen.findByText(NEXT_CODE)).toBeVisible();
    expect(
      screen.getByText("Der bisherige Code gilt nicht mehr, das ist der neue."),
    ).toBeVisible();
    expect(server.account?.code).toBe(NEXT_CODE);
    // Nothing else until it is confirmed, then the page it was asked on.
    expect(screen.queryByRole("heading", { name: "Konto" })).toBeNull();
    click("Ich habe ihn notiert");
    expect(await screen.findByRole("heading", { name: "Konto" })).toBeVisible();
    expect(server.signedIn).toBe(true);
    expect(screen.getByLabelText("Passwort für den neuen Code")).toHaveValue(
      "",
    );
  });

  it("signs out everywhere", async () => {
    const server = fakeServer(COUPLE);
    history.replaceState(null, "", "/account");
    render(<App />);
    await screen.findByRole("heading", { name: "Konto" });
    click("Auf allen Geräten abmelden");
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
    expect(server.signedIn).toBe(false);
    expect(server.everywhere).toBe(true);
    expect(screen.queryByText(/Jan/)).toBeNull();
  });

  it("leads to the sign-in when the sessions ended elsewhere already", async () => {
    const server = fakeServer(COUPLE);
    history.replaceState(null, "", "/account");
    render(<App />);
    await screen.findByRole("heading", { name: "Konto" });
    server.signedIn = false;
    click("Auf allen Geräten abmelden");
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
    // Signed out is what was asked for: no failure is reported.
    expect(await alert()).toMatch(/Du bist nicht mehr angemeldet/);
    expect(screen.queryByText(/Das hat nicht geklappt/)).toBeNull();
    expect(server.everywhere).toBe(false);
  });

  it("says so when signing out everywhere fails", async () => {
    const server = fakeServer(COUPLE);
    history.replaceState(null, "", "/account");
    render(<App />);
    await screen.findByRole("heading", { name: "Konto" });
    server.fail = 500;
    click("Auf allen Geräten abmelden");
    expect(await alert()).toMatch(/Das hat nicht geklappt/);
    expect(screen.getByRole("heading", { name: "Konto" })).toBeVisible();
  });

  it("deletes the account for its password", async () => {
    const server = fakeServer(COUPLE);
    history.replaceState(null, "", "/account");
    render(<App />);
    await screen.findByRole("heading", { name: "Konto" });
    const remove = (password: string) => {
      type("Passwort zur Bestätigung", password);
      click("Konto und alle Angaben löschen");
    };
    remove("not the password");
    expect(await alert()).toBe("Das Passwort stimmt nicht.");
    expect(server.account).not.toBeNull();

    remove(JAN.password);
    expect(await screen.findByText(/Willkommen bei fyrabig/)).toBeVisible();
    expect(server.account).toBeNull();
    expect(location.pathname).toBe("/conversation");
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(screen.queryByRole("button", { name: "Abmelden" })).toBeNull();
  });

  it("reaches the account before the conversation is finished", async () => {
    fakeServer({ ...EMPTY, revision: 3 });
    render(<App />);
    await screen.findByRole("button", { name: "Los geht’s" });
    click("Konto");
    expect(await screen.findByRole("heading", { name: "Konto" })).toBeVisible();
    // No menu yet to leave the page by.
    expect(screen.queryByRole("navigation")).toBeNull();
    click("Zurück zu deinen Angaben");
    expect(
      await screen.findByRole("button", { name: "Los geht’s" }),
    ).toBeVisible();
  });

  it("goes back from the account to the overview", async () => {
    fakeServer(COUPLE);
    history.replaceState(null, "", "/account");
    render(<App />);
    await screen.findByRole("heading", { name: "Konto" });
    click("Zurück zu deinen Angaben");
    expect(await overview()).toBeVisible();
  });

  it("starts a new conversation plainly after the session ran out", async () => {
    const server = fakeServer({
      ...EMPTY,
      revision: 2,
      language: "de",
      started: true,
      answers: { name: "Jan" },
    });
    render(<App />);
    expect(await screen.findByText(/Willkommen zurück, Jan/)).toBeVisible();
    server.signedIn = false;
    click("Neu beginnen");
    click("Ja, alles löschen");
    await screen.findByRole("heading", { name: "Anmelden" });
    click("Zuerst ein paar Fragen beantworten");
    fireEvent.click(await screen.findByRole("button", { name: "Los geht’s" }));
    await screen.findByText("Wie soll ich dich ansprechen?");
    expect(screen.queryByText(/Willkommen zurück/)).toBeNull();
  });

  it("asks anew whose profile it shows when another tab signed in", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await overview();
    // In another tab: signed out, and another household registered.
    server.account = { email: "eva@example.com", password: PASSWORD, code: "" };
    server.profile = {
      ...COUPLE,
      revision: 1,
      answers: { ...COUPLE.answers, name: "Eva" },
    };
    expect(localStorage.getItem("session-changed")).toBeNull();
    window.dispatchEvent(
      new StorageEvent("storage", { key: "session-changed", newValue: "1" }),
    );
    expect(
      await screen.findByRole("heading", { name: "Das wissen wir, Eva." }),
    ).toBeVisible();
    // Some other key of the browser's is none of its business.
    const asked = server.saved.length;
    window.dispatchEvent(new StorageEvent("storage", { key: "ui-language" }));
    expect(screen.queryByText("Einen Moment …")).toBeNull();
    expect(server.saved.length).toBe(asked);
    // Signing out here tells the other tabs in turn.
    click("Abmelden");
    await screen.findByRole("heading", { name: "Anmelden" });
    expect(localStorage.getItem("session-changed")).not.toBeNull();
  });

  it("drops a start over queued behind the save that found the session gone", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await overview();
    server.signedIn = false;
    // A save on its way, and the start over clicked before it is back.
    fireEvent.click(screen.getByRole("button", { name: "FR" }));
    click("Recommencer");
    click("Oui, tout effacer");
    expect(
      await screen.findByRole("heading", { name: "Se connecter" }),
    ).toBeVisible();
    expect(await alert()).toMatch(/Tu n’es plus connecté/);
    // The sign-in stays: the start over was for the account's profile.
    await waitFor(() => expect(location.pathname).toBe("/login"));
    expect(screen.getByRole("heading", { name: "Se connecter" })).toBeVisible();
  });

  it("leads to the sign-in when the session is gone", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await overview();
    // The password was changed on another device.
    server.signedIn = false;
    fireEvent.click(screen.getByRole("button", { name: "FR" }));
    expect(
      await screen.findByRole("heading", { name: "Se connecter" }),
    ).toBeVisible();
    expect(await alert()).toMatch(/Tu n’es plus connecté/);
    expect(location.pathname).toBe("/login");
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(screen.queryByText(/Jan/)).toBeNull();
  });

  it("leads to the sign-in when starting over finds the session gone", async () => {
    const server = fakeServer(COUPLE);
    render(<App />);
    await overview();
    server.signedIn = false;
    click("Neu beginnen");
    click("Ja, alles löschen");
    expect(
      await screen.findByRole("heading", { name: "Anmelden" }),
    ).toBeVisible();
    expect(await alert()).toMatch(/nicht mehr angemeldet/);
    expect(server.profile).toEqual(COUPLE);
  });
});
