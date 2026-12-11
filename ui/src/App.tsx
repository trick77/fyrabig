import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Account } from "./account/Account";
import { Login } from "./account/Login";
import { Recover } from "./account/Recover";
import { type Issued, RecoveryCode } from "./account/RecoveryCode";
import { Register } from "./account/Register";
import {
  SESSION_SIGNAL,
  announceSession,
  clearDraft,
  loadDraft,
  storeDraft,
} from "./account/draft";
import { type Session, ApiError, ConflictError, api, onSignedOut } from "./api";
import { Deadlines } from "./deadlines/Deadlines";
import { Entry } from "./entry/Entry";
import {
  type Key,
  type Profile,
  type Value,
  EMPTY,
  active,
  answer,
  paired,
  sameDocument,
  visible,
} from "./entry/questions";
import { LANGUAGES, type Language, isLanguage, setLanguage } from "./i18n";
import { Overview } from "./overview/Overview";
import { Pension, patched } from "./pension/Pension";
import { Ahv } from "./ahv/Ahv";
import { patched as patchedAhv } from "./ahv/model";
import { Taxes } from "./taxes/Taxes";
import { NO_INPUTS } from "./taxes/model";

type View =
  | "overview"
  | "ahv"
  | "pension"
  | "taxes"
  | "deadlines"
  | "talk"
  | "account"
  | "login"
  | "recover";
// The pages behind the menu's "pensions", first pillar first.
const PENSIONS = ["ahv", "pension"] as const;
// What went wrong, as a key of the catalog's status texts.
type Notice =
  "saveFailed" | "refused" | "conflict" | "expired" | "noSession" | "failed";

// "/" is wherever the household stands: the overview once the conversation
// is finished, the conversation until then.
const TALK_PATH = "/conversation";
const PATHS: Record<View, string> = {
  overview: "/",
  ahv: "/ahv",
  pension: "/pension",
  taxes: "/taxes",
  deadlines: "/deadlines",
  talk: TALK_PATH,
  account: "/account",
  login: "/login",
  recover: "/recover",
};
const viewOf = (path: string): View =>
  (Object.keys(PATHS) as View[]).find((v) => PATHS[v] === path) ?? "overview";
// The pages of someone who is not signed in.
const outside = (v: View) => v === "login" || v === "recover";
// Until the server says otherwise.
const NOBODY: Session = { signedIn: false, registration: true };
const signedOutNow = (err: unknown) =>
  err instanceof ApiError && err.status === 401;

export default function App() {
  const { t, i18n } = useTranslation();
  const [load, setLoad] = useState<"loading" | "failed" | "ready">("loading");
  const [session, setSession] = useState<Session>(NOBODY);
  // A recovery code just issued: it is shown before anything else.
  const [code, setCode] = useState<{ code: string; after: Issued } | null>(
    null,
  );
  // Whether saves go to the server or stay in this browser. Not the state: a
  // queued save asks when its turn comes.
  const signed = useRef(false);
  // Set by a sign-in the server accepted, until the session is asked for.
  const entering = useRef(false);
  const [profile, setProfile] = useState<Profile>(EMPTY);
  const [view, setView] = useState<View>(() => viewOf(location.pathname));
  const [editing, setEditing] = useState<Key | null>(null);
  const [resumed, setResumed] = useState(false);
  const [notice, setNotice] = useState<Notice | null>(null);
  const [confirming, setConfirming] = useState(false);
  // What the server holds as far as this page knows: the document the next
  // save starts from. State alone would not do, a save queued behind another
  // must build on that one's result, not on the render it was clicked in.
  const latest = useRef<Profile>(EMPTY);
  // Saves run one after the other, each on the result of the one before:
  // none is dropped, none overwrites another.
  const queue = useRef<Promise<unknown>>(Promise.resolve());
  // Counts the times the profile was replaced under the page (another
  // browser's copy, a start over). A save clicked before that was meant for
  // the profile shown then and is dropped, not applied to the new one.
  const generation = useRef(0);
  // Until the profile is here, a chosen language has nowhere to go but here.
  const loaded = useRef(false);
  const picked = useRef<Language | null>(null);

  const adopt = (p: Profile) => {
    latest.current = p;
    setProfile(p);
  };

  // refresh takes over what the server holds when a page learns it is newer
  // than what is shown: another browser saved. In the saves' queue, so one
  // of our own that is still on its way is not mistaken for that.
  const refresh = useCallback(() => {
    queue.current = queue.current.then(async () => {
      try {
        const p = await api.profile();
        if (p.revision === latest.current.revision) return;
        generation.current++;
        latest.current = p;
        setProfile(p);
        if (isLanguage(p.language)) setLanguage(p.language);
        setEditing(null);
        setNotice("conflict");
      } catch {
        // The next save says so, or brings the newer copy itself.
      }
    });
  }, []);

  // fetchProfile asks who is signed in and brings their profile: the
  // account's from the server, or the conversation this browser keeps until
  // there is an account.
  const fetchProfile = useCallback(async () => {
    setLoad("loading");
    try {
      const s = await api.session();
      signed.current = s.signedIn;
      setSession(s);
      const expected = entering.current;
      entering.current = false;
      if (s.signedIn) {
        // What this browser kept of a conversation without an account goes:
        // the account's profile counts.
        clearDraft();
      } else if (expected) {
        // The server signed this browser in and the browser did not keep
        // the cookie: it is for HTTPS only under every name but localhost.
        history.replaceState(null, "", PATHS.login);
        setView("login");
        setNotice("noSession");
      }
      let p = s.signedIn ? await api.profile() : loadDraft();
      // A language chosen while this was on its way, or after it failed,
      // is the newer wish: it goes into the profile, not the other way round.
      const pick = picked.current;
      if (!pick) {
        if (isLanguage(p.language)) setLanguage(p.language);
      } else if (p.started && p.language !== pick) {
        p = { ...p, language: pick };
        if (s.signedIn) p = await api.save(p);
        else storeDraft(p);
      }
      // Stored as finished by a version that asked less: the open question
      // comes first, the next save stores it so.
      if (p.completed && active(p.answers, null)) {
        p = { ...p, completed: false };
      }
      picked.current = null;
      loaded.current = true;
      latest.current = p;
      setProfile(p);
      setResumed(p.started && !!active(p.answers, null));
      // "/" means the overview only once there is one. Pinned here, so the
      // last answer does not swap the conversation's closing line away.
      if (!p.completed) {
        setView((v) => (outside(v) || v === "account" ? v : "talk"));
      }
      setLoad("ready");
    } catch (err) {
      // Signed out between the two requests: the sign-in page says so.
      setLoad(signedOutNow(err) ? "ready" : "failed");
    }
  }, []);

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- the first load
    void fetchProfile();
  }, [fetchProfile]);

  // The server no longer knows this browser's session: nothing of the
  // account stays on the page, and the sign-in says why it is there.
  useEffect(() => {
    onSignedOut(() => {
      if (!signed.current) return;
      signed.current = false;
      generation.current++;
      latest.current = EMPTY;
      setProfile(EMPTY);
      setSession((s) => ({ signedIn: false, registration: s.registration }));
      // A recovery code not yet noted stays up: it exists nowhere else.
      setEditing(null);
      setConfirming(false);
      setResumed(false);
      history.replaceState(null, "", PATHS.login);
      setView("login");
      setNotice("expired");
    });
    return () => onSignedOut(() => {});
  }, []);

  useEffect(() => {
    const back = () => {
      setView(viewOf(location.pathname));
      setEditing(null);
    };
    window.addEventListener("popstate", back);
    return () => window.removeEventListener("popstate", back);
  }, []);

  // Another tab signed in or out: whose profile this is has to be asked
  // anew, and a save clicked for the one shown must not reach another's.
  useEffect(() => {
    const changed = (e: StorageEvent) => {
      if (e.key !== SESSION_SIGNAL) return;
      generation.current++;
      setEditing(null);
      setConfirming(false);
      void fetchProfile();
    };
    window.addEventListener("storage", changed);
    return () => window.removeEventListener("storage", changed);
  }, [fetchProfile]);

  // save applies change to the latest profile and stores the result; false
  // when it was not stored: with the reason on screen, or dropped because the
  // profile it was clicked on is gone. A change that returns
  // null has nothing to store. change runs when its turn comes, not when it
  // was clicked: it must read what it depends on (the language) then.
  const save = (change: (p: Profile) => Profile | null): Promise<boolean> => {
    // Cleared by the click, not when the save's turn comes: that would wipe
    // the notice of the save before it in the queue.
    setNotice(null);
    const from = generation.current;
    const run = async (): Promise<boolean> => {
      if (from !== generation.current) return false;
      let next: Profile | null = null;
      try {
        next = change(latest.current);
        if (next && signed.current) adopt(await api.save(next));
        else if (next) {
          storeDraft(next);
          adopt(next);
        }
        return true;
      } catch (err) {
        // The sign-in page is up and says so.
        if (signedOutNow(err)) return false;
        if (err instanceof ConflictError) {
          if (next && sameDocument(next, err.stored)) {
            // Our own save, stored before its response got lost.
            adopt(err.stored);
            return true;
          }
          // Another browser was faster: show what is stored now rather than
          // write an older copy over it.
          generation.current++;
          adopt(err.stored);
          if (isLanguage(err.stored.language)) setLanguage(err.stored.language);
          setEditing(null);
          setNotice("conflict");
        } else {
          const refused = err instanceof ApiError && err.refused;
          setNotice(refused ? "refused" : "saveFailed");
        }
        return false;
      }
    };
    const result = queue.current.then(run);
    queue.current = result;
    return result;
  };

  const go = (to: View, edit: Key | null = null) => {
    const path = PATHS[to];
    if (location.pathname !== path) history.pushState(null, "", path);
    setView(to);
    setEditing(edit);
    setNotice(null);
    if (to !== "talk") window.scrollTo(0, 0);
  };

  // The language shown right now; not a render's copy, a queued save asks
  // when it runs.
  const current = (): Language =>
    isLanguage(i18n.language) ? i18n.language : "de";
  const language = current();

  const onAnswer = async (key: Key, value: Value) => {
    setView("talk");
    const stored = await save((p) => {
      const answers = answer(p.answers, key, value);
      // Worked out anew each time: a changed answer can open questions
      // again (a partner added), and then there is no overview to show.
      const completed = !active(answers, null);
      // A partner's figures go with the partner, like the answers about
      // them: a later partner is someone else.
      const alone = <T extends { partner?: unknown }>(entries?: T) =>
        entries && !paired(answers)
          ? { ...entries, partner: undefined }
          : entries;
      return {
        ...p,
        language: current(),
        answers,
        completed,
        pension: alone(p.pension),
        ahv: alone(p.ahv),
        tax:
          p.tax && !paired(answers)
            ? {
                ...p.tax,
                partnerConfession: undefined,
                partnerParent: undefined,
                assets: p.tax.assets.filter((x) => x.owner !== "partner"),
              }
            : p.tax,
      };
    });
    if (stored) {
      setEditing(null);
      setResumed(false);
    }
  };

  const chooseLanguage = (l: Language) => {
    setLanguage(l);
    if (!loaded.current) {
      picked.current = l;
      return;
    }
    // Before the start there is nothing to store it with; the browser
    // remembers it until then. Decided when the save's turn comes: the start
    // itself may still be on its way.
    void save((p) =>
      p.started && p.language !== l ? { ...p, language: l } : null,
    );
  };

  const reset = async () => {
    setConfirming(false);
    setNotice(null);
    // Behind any save still on its way: that one must not bring the profile
    // back. The queue itself never rejects, or the saves after it would not
    // run.
    const from = generation.current;
    const done = queue.current.then(async () => {
      // The profile it was clicked on is gone (the session ran out in the
      // save before it): nothing of the page now is to be emptied.
      if (from !== generation.current) return false;
      let empty = EMPTY;
      if (signed.current) empty = await api.reset();
      else clearDraft();
      // Within the queue's turn: an answer clicked while this was on its way
      // must not land in the emptied profile.
      generation.current++;
      // The empty profile at the revision the next save has to name.
      adopt(empty);
      return true;
    });
    queue.current = done.catch(() => undefined);
    try {
      if (!(await done)) return;
    } catch (err) {
      if (!signedOutNow(err)) setNotice("saveFailed");
      return;
    }
    setResumed(false);
    setEditing(null);
    setView("talk");
    history.replaceState(null, "", "/");
    window.scrollTo(0, 0);
  };

  // enter follows a sign-in the server accepted: the account's profile is
  // fetched, and fetchProfile checks the browser really holds the session.
  const enter = () => {
    entering.current = true;
    announceSession();
    generation.current++;
    history.replaceState(null, "", "/");
    setView("overview");
    setNotice(null);
    setEditing(null);
    void fetchProfile();
  };

  // issued is enter with a recovery code to show first.
  const issued = (fresh: string, after: Issued) => {
    setCode({ code: fresh, after });
    enter();
  };

  // left is the page once the server has ended the session: nothing of the
  // account stays on it, and a save still queued is dropped.
  const left = (to: View) => {
    announceSession();
    signed.current = false;
    generation.current++;
    adopt(EMPTY);
    setSession((s) => ({ signedIn: false, registration: s.registration }));
    setConfirming(false);
    setEditing(null);
    setResumed(false);
    setNotice(null);
    history.replaceState(null, "", PATHS[to]);
    setView(to);
    window.scrollTo(0, 0);
  };

  // signOut ends this browser's session, or with everywhere every session
  // of the account.
  const signOut = async (everywhere = false) => {
    setNotice(null);
    // Behind the saves still on their way: they belong to the account.
    const done = queue.current.then(() =>
      everywhere ? api.signOutEverywhere() : api.signOut(),
    );
    queue.current = done.catch(() => undefined);
    try {
      await done;
    } catch (err) {
      // Ended already, from another browser: the sign-in is up and says so.
      if (!signedOutNow(err)) setNotice("failed");
      return;
    }
    left("login");
  };

  const guest = !session.signedIn;
  let shown: View;
  if (guest) {
    // Without an account there is the conversation, where one may be opened,
    // and the sign-in.
    shown = outside(view) ? view : session.registration ? "talk" : "login";
  } else if (view === "account") {
    shown = view;
  } else if (!profile.completed) {
    // Until the conversation is finished there is nothing else to show.
    shown = "talk";
  } else {
    shown = outside(view) ? "overview" : view;
  }
  const pensions = (PENSIONS as readonly View[]).includes(shown);
  // A recovery code waiting to be noted stands before every page.
  const ready = load === "ready" && !code;
  // An answer that no longer applies cannot be changed (questions.active).
  const edit =
    editing && visible(profile.answers).some((q) => q.key === editing)
      ? editing
      : null;

  return (
    <div className="page">
      <header className="top">
        <div className="mark">{t("title")}</div>
        {!guest && !code && profile.completed && (
          <nav className="menu" aria-label={t("menu.label")}>
            <button
              className={shown === "overview" ? "on" : ""}
              aria-current={shown === "overview" ? "page" : undefined}
              onClick={() => go("overview")}
            >
              {t("menu.overview")}
            </button>
            <button
              className={pensions ? "on" : ""}
              aria-current={pensions ? "true" : undefined}
              onClick={() => go(PENSIONS[0])}
            >
              {t("menu.pensions")}
            </button>
            <button
              className={shown === "taxes" ? "on" : ""}
              aria-current={shown === "taxes" ? "page" : undefined}
              onClick={() => go("taxes")}
            >
              {t("menu.taxes")}
            </button>
            <button
              className={shown === "deadlines" ? "on" : ""}
              aria-current={shown === "deadlines" ? "page" : undefined}
              onClick={() => go("deadlines")}
            >
              {t("menu.deadlines")}
            </button>
            <button
              className={shown === "talk" ? "on" : ""}
              aria-current={shown === "talk" ? "page" : undefined}
              onClick={() => go("talk")}
            >
              {t("menu.talk")}
            </button>
          </nav>
        )}
        <div className="lang" role="group" aria-label={t("menu.language")}>
          {LANGUAGES.map((l) => (
            <button
              key={l}
              lang={l}
              className={l === language ? "on" : ""}
              aria-pressed={l === language}
              onClick={() => chooseLanguage(l)}
            >
              {l.toUpperCase()}
            </button>
          ))}
        </div>
        {ready && guest && shown === "talk" && (
          <button className="signin" onClick={() => go("login")}>
            {t("account.signIn")}
          </button>
        )}
      </header>

      {code && (
        <RecoveryCode
          code={code.code}
          after={code.after}
          onDone={() => setCode(null)}
        />
      )}
      {!code && load === "loading" && (
        <p className="status">{t("status.loading")}</p>
      )}
      {!code && load === "failed" && (
        <div className="status" role="alert">
          <p>{t("status.loadFailed")}</p>
          <button className="go" onClick={() => void fetchProfile()}>
            {t("status.retry")}
          </button>
        </div>
      )}
      {ready && shown === "login" && (
        <Login
          registration={session.registration}
          onDone={enter}
          onRecover={() => go("recover")}
          onConversation={() => go("talk")}
        />
      )}
      {ready && shown === "recover" && (
        <Recover
          onDone={(fresh) => issued(fresh, "reset")}
          onBack={() => go("login")}
        />
      )}
      {ready && shown === "account" && (
        <Account
          email={session.email ?? ""}
          onBack={() => go(profile.completed ? "overview" : "talk")}
          onCode={(fresh) => setCode({ code: fresh, after: "request" })}
          onSignOutEverywhere={() => void signOut(true)}
          onDeleted={() => left("talk")}
        />
      )}
      {ready && shown === "talk" && (
        <Entry
          profile={profile}
          editing={edit}
          resumed={resumed}
          onStart={() => void save((p) => ({ ...p, language, started: true }))}
          onAnswer={(k, v) => void onAnswer(k, v)}
          onEdit={(k) => go("talk", k)}
          onDone={() => go("overview")}
          closing={
            guest && (
              <Register
                profile={profile}
                onDone={(fresh) => issued(fresh, "register")}
                onSignIn={() => go("login")}
              />
            )
          }
        />
      )}
      {ready && shown === "overview" && (
        <Overview
          answers={profile.answers}
          onEdit={(k) => go("talk", k)}
          onPension={() => go("pension")}
        />
      )}
      {ready && pensions && (
        <nav className="tabs" aria-label={t("menu.pensions")}>
          {PENSIONS.map((v) => (
            <button
              key={v}
              className={shown === v ? "on" : ""}
              aria-current={shown === v ? "page" : undefined}
              onClick={() => go(v)}
            >
              {t(`tabs.${v}`)}
            </button>
          ))}
        </nav>
      )}
      {ready && shown === "ahv" && (
        <Ahv
          profile={profile}
          onChange={(change) =>
            save((p) => {
              const ahv = patchedAhv(p.ahv, change);
              return JSON.stringify(ahv) === JSON.stringify(p.ahv)
                ? null
                : { ...p, ahv };
            })
          }
          onNewer={refresh}
        />
      )}
      {ready && shown === "pension" && (
        <Pension
          profile={profile}
          onChange={(change) =>
            save((p) => {
              const pension = patched(p.pension, change);
              // Enter, then leaving the field: the second one has nothing
              // left to store.
              return JSON.stringify(pension) === JSON.stringify(p.pension)
                ? null
                : { ...p, pension };
            })
          }
          onNewer={refresh}
        />
      )}
      {ready && shown === "taxes" && (
        <Taxes
          profile={profile}
          onChange={(change) =>
            save((p) => {
              const tax = change(p.tax ?? NO_INPUTS);
              return JSON.stringify(tax) === JSON.stringify(p.tax)
                ? null
                : { ...p, tax };
            })
          }
          onNewer={refresh}
        />
      )}
      {ready && shown === "deadlines" && (
        <Deadlines
          profile={profile}
          onAhv={() => go("ahv")}
          onNewer={refresh}
        />
      )}

      {/* The sign-in has nothing to say about answers, and nothing to reset. */}
      {ready && (!guest || shown === "talk") && (
        <footer>
          <span>{t(guest ? "footer.draft" : "footer.note")}</span>
          {!guest && (
            <>
              <button onClick={() => go("account")}>
                {t("account.manage.title")}
              </button>
              <button onClick={() => void signOut()}>
                {t("account.signOut")}
              </button>
            </>
          )}
          {confirming ? (
            <span role="alertdialog" aria-label={t("footer.confirm")}>
              {t("footer.confirm")}{" "}
              <button onClick={() => void reset()}>{t("footer.yes")}</button>{" "}
              <button onClick={() => setConfirming(false)}>
                {t("footer.no")}
              </button>
            </span>
          ) : (
            profile.started && (
              <button onClick={() => setConfirming(true)}>
                {t("footer.reset")}
              </button>
            )
          )}
        </footer>
      )}

      {/* At the screen's edge, in every view: a save can fail from the
          overview and the footer as well as from a question. */}
      {notice && (
        <div className="notice" role="alert">
          <span>{t(`status.${notice}`)}</span>
          <button
            aria-label={t("status.dismiss")}
            onClick={() => setNotice(null)}
          >
            ×
          </button>
        </div>
      )}
    </div>
  );
}
