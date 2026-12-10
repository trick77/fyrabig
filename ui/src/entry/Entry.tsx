import { Fragment, useEffect, useRef, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { questionText, shown } from "./format";
import { Input } from "./Inputs";
import { Progress } from "./Progress";
import {
  type Key,
  type Profile,
  type Value,
  DOCS,
  active,
  answered,
  joint,
  paired,
  visible,
} from "./questions";

interface Props {
  profile: Profile;
  // The answer being changed; the others stay as they are.
  editing: Key | null;
  // Back in a conversation left earlier: say so, and where it stood.
  resumed: boolean;
  onStart: () => void;
  onAnswer: (key: Key, value: Value) => void;
  onEdit: (key: Key) => void;
  onDone: () => void;
  // What the finished conversation ends with in place of the way to the
  // overview: without an account there is none to go to yet.
  closing?: ReactNode;
}

// How far down the screen the current question sits: always the same place,
// instead of drifting to the bottom edge as the conversation grows.
const ANCHOR = 0.28;

// Entry is the entry conversation: what it is for and what it needs, then
// one question at a time, earlier answers above and open to change.
export function Entry(props: Props) {
  const { profile, editing, resumed } = props;
  const { t } = useTranslation();
  const a = profile.answers;
  const act = profile.started ? active(a, editing) : undefined;
  const thread = useRef<HTMLElement>(null);

  useEffect(() => {
    if (!profile.started || !thread.current) return;
    const ctl = thread.current.querySelector<HTMLElement>(".ctl");
    const lead = thread.current.querySelector<HTMLElement>("[data-lead]");
    const ask = ctl?.previousElementSibling;
    if (!ctl || !lead || !ask) return;
    const calm = window.matchMedia?.("(prefers-reduced-motion: reduce)");
    const behavior = calm?.matches ? "auto" : "smooth";
    // A tall answer block would push its own question off screen: then the
    // question goes to the top instead.
    const tall =
      ctl.getBoundingClientRect().bottom - ask.getBoundingClientRect().top >
      window.innerHeight - 200;
    if (tall) ask.scrollIntoView({ block: "start", behavior });
    else if (editing) ctl.scrollIntoView({ block: "center", behavior });
    else {
      const y =
        lead.getBoundingClientRect().top +
        window.scrollY -
        window.innerHeight * ANCHOR;
      window.scrollTo({ top: Math.max(0, y), behavior });
    }
  }, [profile.started, act?.key, editing]);

  const lines: ReactNode[] = [];
  if (profile.started) {
    let dim = false;
    // The thanks after the name leads into the next question: they move as one.
    let ackLeads = false;
    for (const q of visible(a)) {
      const cls = dim ? " dim" : "";
      if (q === act) {
        const pre = resumed && !editing;
        if (pre) {
          lines.push(
            <p key="resume" className="bot q" data-lead>
              {t(a.name ? "resume.named" : "resume.plain", {
                name: a.name,
                station: t(`stations.${q.station}`),
              })}
            </p>,
          );
        }
        lines.push(
          <p
            key={`${q.key}-q`}
            className={pre ? "bot" : "bot q"}
            data-lead={pre || ackLeads ? undefined : true}
          >
            {questionText(t, q, a)}
          </p>,
          <Input
            // Mounted anew when who is asked changes: its ticks are per group.
            key={`${q.key}-in-${paired(a)}-${joint(a)}`}
            q={q}
            answers={a}
            onAnswer={(v) => props.onAnswer(q.key, v)}
          />,
        );
        if (!editing) break;
        dim = true;
        continue;
      }
      if (!answered(a, q)) {
        // While an answer is changed, a question still open elsewhere (a
        // partner just added) must not hide the one being changed below it.
        if (editing) continue;
        break;
      }
      lines.push(
        <p key={`${q.key}-q`} className={"bot q" + cls}>
          {questionText(t, q, a)}
        </p>,
        <div key={`${q.key}-a`} className={"me" + cls}>
          <span>{shown(t, q, a)}</span>
          <button onClick={() => props.onEdit(q.key)}>
            {t("common.change")}
          </button>
        </div>,
      );
      ackLeads = false;
      if (q.key === "name") {
        const next = visible(a)[visible(a).indexOf(q) + 1];
        ackLeads = next === act && !(resumed && !editing);
        lines.push(
          <p
            key="name-ack"
            className={"bot" + cls}
            data-lead={ackLeads ? true : undefined}
          >
            {t("q.name.ack", { name: a.name })}
          </p>,
        );
      }
    }
    if (!act && props.closing) {
      lines.push(<Fragment key="closing">{props.closing}</Fragment>);
    } else if (!act) {
      lines.push(
        <p key="done" className="bot q" data-lead>
          {t("done.text", { name: a.name })}
        </p>,
        <div key="done-go" className="ctl">
          <button className="go" onClick={props.onDone}>
            {t("done.go")}
          </button>
        </div>,
      );
    }
  }

  return (
    <main className={"talk" + (profile.started ? " going" : "")}>
      <Progress
        answers={a}
        started={profile.started}
        editing={editing}
        onEdit={props.onEdit}
      />
      <section className="thread" ref={thread} aria-live="polite">
        <p className="bot lead">{t("intro.lead")}</p>
        <p className="bot">{t("intro.why")}</p>
        <p className="bot">{t("intro.time")}</p>
        <p className="bot">{t("intro.before")}</p>
        <div className="check">
          <div>
            <div className="sub">{t("intro.now.sub")}</div>
            <h3>{t("intro.now.title")}</h3>
            <ul>
              <li>{t("intro.now.birth")}</li>
              <li>{t("intro.now.partner")}</li>
              <li>{t("intro.now.canton")}</li>
              <li>{t("intro.now.when")}</li>
            </ul>
            <p>{t("intro.now.note")}</p>
          </div>
          <div className="later">
            <div className="sub">{t("intro.later.sub")}</div>
            <h3>{t("intro.later.title")}</h3>
            <ul>
              {DOCS.map((d) => (
                <li key={d}>{t(`opt.docs.${d}`)}</li>
              ))}
            </ul>
            <p>{t("intro.later.note")}</p>
          </div>
        </div>
        {profile.started ? (
          lines
        ) : (
          <div className="ctl">
            <button className="go" onClick={props.onStart}>
              {t("intro.start")}
            </button>
          </div>
        )}
      </section>
    </main>
  );
}
