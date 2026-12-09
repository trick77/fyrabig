import { useTranslation } from "react-i18next";
import { stationAnswers } from "../entry/format";
import {
  type Answers,
  type DocRow,
  type Key,
  CONCERNS,
  STATIONS,
  docRows,
  visible,
} from "../entry/questions";

interface Props {
  answers: Answers;
  onEdit: (key: Key) => void;
  // Opens pension or capital, the one topic with a page so far.
  onPension: () => void;
}

// Overview is what the conversation left: the answers, the documents at hand and
// missing, and what each topic still waits for.
export function Overview({ answers: a, onEdit, onPension }: Props) {
  const { t } = useTranslation();
  const rows = docRows(a);
  const missing = rows.filter((r) => !r.ok);
  const label = (r: DocRow) => {
    const who = r.who === "me" ? a.name : r.who ? a.partnerName : "";
    const name = t(`opt.docs.${r.doc}`);
    return who ? `${name} (${who})` : name;
  };
  const chosen = a.concerns ?? [];
  const topics = chosen.length
    ? CONCERNS.filter((c) => chosen.includes(c.id))
    : CONCERNS;

  return (
    <main className="overview">
      <p className="kicker">{t("overview.kicker")}</p>
      <h1>{t("overview.title", { name: a.name })}</h1>
      <p className="intro">
        {missing.length
          ? t("overview.missing", { count: missing.length })
          : t("overview.complete")}
      </p>

      <h2>{t("overview.answers")}</h2>
      <dl>
        {STATIONS.map((s) => (
          <div key={s} className="line">
            <dt>{t(`stations.${s}`)}</dt>
            <dd>{stationAnswers(t, s, a)}</dd>
            <button
              aria-label={`${t(`stations.${s}`)}: ${t("common.change")}`}
              onClick={() =>
                onEdit(visible(a).find((q) => q.station === s)!.key)
              }
            >
              {t("common.change")}
            </button>
          </div>
        ))}
      </dl>

      <h2>{t("overview.docs")}</h2>
      <ul className="docs">
        {rows.map((r) => (
          <li key={`${r.who}-${r.doc}`} className={r.ok ? "" : "miss"}>
            <span className="s" aria-hidden="true">
              {r.ok ? "✓" : "○"}
            </span>
            <span>{label(r)}</span>
            <span className="h">
              {r.ok
                ? t("overview.present")
                : `${t("overview.absent")} ${t(`opt.docHints.${r.doc}`)}`}
            </span>
          </li>
        ))}
      </ul>

      <h2>{chosen.length ? t("overview.concerns") : t("overview.topics")}</h2>
      <div className="cards">
        {topics.map((c) => {
          const need = missing.filter((r) => c.needs.includes(r.doc));
          return (
            <div key={c.id} className={need.length ? "card" : "card ready"}>
              <b>{t(`opt.concerns.${c.id}`)}</b>
              <span>
                {need.length
                  ? `${t("overview.need")} ${need.map(label).join(", ")}`
                  : t("overview.ready")}
              </span>
              {c.id === "form" && (
                <button onClick={onPension}>{t("overview.compare")}</button>
              )}
            </div>
          );
        })}
      </div>
    </main>
  );
}
