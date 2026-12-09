import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "./api";
import { Einstieg } from "./einstieg/Einstieg";
import {
  type Key,
  type Profile,
  type Value,
  EMPTY,
  active,
  answer,
} from "./einstieg/questions";
import { LANGUAGES, type Language, isLanguage, setLanguage } from "./i18n";
import { Stand } from "./stand/Stand";

type View = "stand" | "talk";

// "/" is wherever the household stands: the overview once the conversation
// is finished, the conversation until then.
const TALK_PATH = "/conversation";
const viewOf = (path: string): View => (path === TALK_PATH ? "talk" : "stand");

export default function App() {
  const { t, i18n } = useTranslation();
  const [load, setLoad] = useState<"loading" | "failed" | "ready">("loading");
  const [profile, setProfile] = useState<Profile>(EMPTY);
  const [view, setView] = useState<View>(() => viewOf(location.pathname));
  const [editing, setEditing] = useState<Key | null>(null);
  const [resumed, setResumed] = useState(false);
  const [saveFailed, setSaveFailed] = useState(false);
  const [confirming, setConfirming] = useState(false);
  // One save at a time: a second click while one runs is dropped, not queued
  // on top of a document the first is about to replace.
  const saving = useRef(false);

  const fetchProfile = useCallback(async () => {
    setLoad("loading");
    try {
      const p = await api.profile();
      if (isLanguage(p.language)) setLanguage(p.language);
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

  const save = async (next: Profile): Promise<boolean> => {
    if (saving.current) return false;
    saving.current = true;
    setSaveFailed(false);
    try {
      setProfile(await api.save(next));
      return true;
    } catch {
      setSaveFailed(true);
      return false;
    } finally {
      saving.current = false;
    }
  };

  const go = (to: View, edit: Key | null = null) => {
    const path = to === "talk" ? TALK_PATH : "/";
    if (location.pathname !== path) history.pushState(null, "", path);
    setView(to);
    setEditing(edit);
    setSaveFailed(false);
    if (to === "stand") window.scrollTo(0, 0);
  };

  const language = (
    isLanguage(i18n.language) ? i18n.language : "de"
  ) as Language;

  const onAnswer = async (key: Key, value: Value) => {
    const answers = answer(profile.answers, key, value);
    const completed = profile.completed || !active(answers, null);
    setView("talk");
    if (await save({ ...profile, language, answers, completed })) {
      setEditing(null);
      setResumed(false);
    }
  };

  const chooseLanguage = (l: Language) => {
    setLanguage(l);
    // Before the first answer there is nothing to store it with; the browser
    // remembers it until then.
    if (profile.started) void save({ ...profile, language: l });
  };

  const reset = async () => {
    setConfirming(false);
    try {
      await api.reset();
    } catch {
      setSaveFailed(true);
      return;
    }
    setProfile(EMPTY);
    setResumed(false);
    go("talk");
    history.replaceState(null, "", "/");
    window.scrollTo(0, 0);
  };

  const shown: View = view === "stand" && profile.completed ? "stand" : "talk";

  return (
    <div className="page">
      <header className="top">
        <div className="mark">{t("title")}</div>
        {profile.completed && (
          <nav className="menu" aria-label={t("menu.label")}>
            <button
              className={shown === "stand" ? "on" : ""}
              aria-current={shown === "stand" ? "page" : undefined}
              onClick={() => go("stand")}
            >
              {t("menu.stand")}
            </button>
            {/* Named so the household sees what is coming; nothing behind them yet. */}
            {(["vorsorge", "steuern", "fristen"] as const).map((m) => (
              <button key={m} className="soon" disabled>
                {t(`menu.${m}`)}
              </button>
            ))}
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
        <Einstieg
          profile={profile}
          editing={editing}
          resumed={resumed}
          saveFailed={saveFailed}
          onStart={() => void save({ ...profile, language, started: true })}
          onAnswer={(k, v) => void onAnswer(k, v)}
          onEdit={(k) => go("talk", k)}
          onDone={() => go("stand")}
        />
      )}
      {load === "ready" && shown === "stand" && (
        <Stand answers={profile.answers} onEdit={(k) => go("talk", k)} />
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
    </div>
  );
}
