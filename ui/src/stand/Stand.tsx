import { useTranslation } from "react-i18next";
import { stationAnswers } from "../einstieg/format";
import {
  type Answers,
  type DocRow,
  type Key,
  CONCERNS,
  STATIONS,
  docRows,
  visible,
} from "../einstieg/questions";

interface Props {
  answers: Answers;
  onEdit: (key: Key) => void;
}

// Stand is what the conversation left: the answers, the documents at hand and
// missing, and what each topic still waits for.
export function Stand({ answers: a, onEdit }: Props) {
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
    <main className="stand">
      <p className="kicker">{t("stand.kicker")}</p>
      <h1>{t("stand.title", { name: a.name })}</h1>
      <p className="intro">
        {missing.length
          ? t("stand.missing", { count: missing.length })
          : t("stand.complete")}
      </p>

      <h2>{t("stand.answers")}</h2>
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

      <h2>{t("stand.docs")}</h2>
      <ul className="docs">
        {rows.map((r) => (
          <li key={`${r.who}-${r.doc}`} className={r.ok ? "" : "miss"}>
            <span className="s" aria-hidden="true">
              {r.ok ? "✓" : "○"}
            </span>
            <span>{label(r)}</span>
            <span className="h">
              {r.ok
                ? t("stand.present")
                : `${t("stand.absent")} ${t(`opt.docHints.${r.doc}`)}`}
            </span>
          </li>
        ))}
      </ul>

      <h2>{chosen.length ? t("stand.concerns") : t("stand.topics")}</h2>
      <div className="cards">
        {topics.map((c) => {
          const need = missing.filter((r) => c.needs.includes(r.doc));
          return (
            <div key={c.id} className={need.length ? "card" : "card ready"}>
              <b>{t(`opt.concerns.${c.id}`)}</b>
              <span>
                {need.length
                  ? `${t("stand.need")} ${need.map(label).join(", ")}`
                  : t("stand.ready")}
              </span>
            </div>
          );
        })}
      </div>
    </main>
  );
}
