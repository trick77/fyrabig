import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError, ConflictError, api } from "./api";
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

type View = "overview" | "ahv" | "pension" | "deadlines" | "talk";
// The pages behind the menu's "pensions", first pillar first.
const PENSIONS = ["ahv", "pension"] as const;
// What went wrong with the last save, as a key of the catalog's status texts.
type Notice = "saveFailed" | "refused" | "conflict";

// "/" is wherever the household stands: the overview once the conversation
// is finished, the conversation until then.
const TALK_PATH = "/conversation";
const PATHS: Record<View, string> = {
  overview: "/",
  ahv: "/ahv",
  pension: "/pension",
  deadlines: "/deadlines",
  talk: TALK_PATH,
};
const viewOf = (path: string): View =>
  (Object.keys(PATHS) as View[]).find((v) => PATHS[v] === path) ?? "overview";

export default function App() {
  const { t, i18n } = useTranslation();
  const [load, setLoad] = useState<"loading" | "failed" | "ready">("loading");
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

  const fetchProfile = useCallback(async () => {
    setLoad("loading");
    try {
      let p = await api.profile();
      // A language chosen while this was on its way, or after it failed,
      // is the newer wish: it goes into the profile, not the other way round.
      const pick = picked.current;
      if (!pick) {
        if (isLanguage(p.language)) setLanguage(p.language);
      } else if (p.started && p.language !== pick) {
        p = await api.save({ ...p, language: pick });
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
      if (!p.completed) setView("talk");
      setLoad("ready");
    } catch {
      setLoad("failed");
    }
  }, []);

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- the first load
    void fetchProfile();
  }, [fetchProfile]);

  useEffect(() => {
    const back = () => {
      setView(viewOf(location.pathname));
      setEditing(null);
    };
    window.addEventListener("popstate", back);
    return () => window.removeEventListener("popstate", back);
  }, []);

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
        if (next) adopt(await api.save(next));
        return true;
      } catch (err) {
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
    const done = queue.current.then(async () => {
      const empty = await api.reset();
      // Within the queue's turn: an answer clicked while this was on its way
      // must not land in the emptied profile.
      generation.current++;
      // The empty profile at the revision the next save has to name.
      adopt(empty);
    });
    queue.current = done.catch(() => undefined);
    try {
      await done;
    } catch {
      setNotice("saveFailed");
      return;
    }
    setResumed(false);
    setEditing(null);
    setView("talk");
    history.replaceState(null, "", "/");
    window.scrollTo(0, 0);
  };

  // Until the conversation is finished there is nothing else to show.
  const shown: View = profile.completed ? view : "talk";
  const pensions = (PENSIONS as readonly View[]).includes(shown);
  // An answer that no longer applies cannot be changed (questions.active).
  const edit =
    editing && visible(profile.answers).some((q) => q.key === editing)
      ? editing
      : null;

  return (
    <div className="page">
      <header className="top">
        <div className="mark">{t("title")}</div>
        {profile.completed && (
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
            {/* Named so the household sees what is coming; nothing behind it yet. */}
            <button className="soon" disabled>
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
      </header>

      {load === "loading" && <p className="status">{t("status.loading")}</p>}
      {load === "failed" && (
        <div className="status" role="alert">
          <p>{t("status.loadFailed")}</p>
          <button className="go" onClick={() => void fetchProfile()}>
            {t("status.retry")}
          </button>
        </div>
      )}
      {load === "ready" && shown === "talk" && (
        <Entry
          profile={profile}
          editing={edit}
          resumed={resumed}
          onStart={() => void save((p) => ({ ...p, language, started: true }))}
          onAnswer={(k, v) => void onAnswer(k, v)}
          onEdit={(k) => go("talk", k)}
          onDone={() => go("overview")}
        />
      )}
      {load === "ready" && shown === "overview" && (
        <Overview
          answers={profile.answers}
          onEdit={(k) => go("talk", k)}
          onPension={() => go("pension")}
        />
      )}
      {load === "ready" && pensions && (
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
      {load === "ready" && shown === "ahv" && (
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
      {load === "ready" && shown === "pension" && (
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
      {load === "ready" && shown === "deadlines" && (
        <Deadlines
          profile={profile}
          onAhv={() => go("ahv")}
          onNewer={refresh}
        />
      )}

      {load === "ready" && (
        <footer>
          <span>{t("footer.note")}</span>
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
