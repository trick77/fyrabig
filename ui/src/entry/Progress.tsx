import { useState } from "react";
import { useTranslation } from "react-i18next";
import { short } from "./format";
import {
  type Answers,
  type Key,
  STATIONS,
  active,
  stationStates,
  visible,
} from "./questions";

interface Props {
  answers: Answers;
  started: boolean;
  editing: Key | null;
  onEdit: (key: Key) => void;
}

// Progress says where the conversation stands and what is still to come:
// a column beside it, a bar on top of it on a narrow screen (index.css).
export function Progress({ answers, started, editing, onEdit }: Props) {
  const { t } = useTranslation();
  // Only the narrow layout folds the list away.
  const [open, setOpen] = useState(false);
  const states = stationStates(answers, started, editing);
  const act = started ? active(answers, editing) : undefined;
  const now = act ? STATIONS.indexOf(act.station) : -1;
  const left = states.filter((s) => s !== "done").length;

  let count = t("progress.fresh");
  let rest = t("progress.freshRest");
  if (editing && act) {
    count = t("progress.editing");
    rest = `${t(`stations.${act.station}`)} · ${t("progress.editingRest")}`;
  } else if (act) {
    count = t("progress.count", { n: now + 1, total: STATIONS.length });
    const time = left >= 6 ? "rest2" : left >= 3 ? "rest1" : "rest0";
    rest = `${t(`stations.${act.station}`)} · ${t(`progress.${time}`)}`;
  } else if (started) {
    count = t("progress.all");
    rest = t("progress.allRest");
  }

  return (
    <aside className={"prog" + (open ? " open" : "")}>
      <button
        className="prog-head"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <div className="prog-label">{t("progress.label")}</div>
        <div className="prog-count">{count}</div>
        <div className="prog-rest">{rest}</div>
        <span className="chev">
          {open ? t("progress.close") : t("progress.open")}
        </span>
        <div className="segs" aria-hidden="true">
          {states.map((s, i) => (
            <i key={STATIONS[i]} className={s === "todo" ? "" : s} />
          ))}
        </div>
      </button>
      <ol>
        {STATIONS.map((s, i) => {
          const state = states[i];
          const title = t(`stations.${s}`);
          if (state !== "done") {
            return (
              <li
                key={s}
                className={state === "now" ? "now" : ""}
                aria-current={state === "now" ? "step" : undefined}
              >
                <span className="n">{i + 1}</span>
                <span className="t">{title}</span>
              </li>
            );
          }
          const first = visible(answers).find((q) => q.station === s)!;
          return (
            <li key={s} className="done">
              <span className="n">✓</span>
              <button
                className="t"
                onClick={() => {
                  setOpen(false);
                  onEdit(first.key);
                }}
              >
                {title}
              </button>
              <span className="v">{short(t, s, answers)}</span>
            </li>
          );
        })}
      </ol>
    </aside>
  );
}
