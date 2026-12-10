import { useTranslation } from "react-i18next";
import { monthName } from "../ahv/model";
import { api } from "../api";
import { useResult } from "../common/useResult";
import { type Profile, paired } from "../entry/questions";
import { locale } from "../i18n";
import { type DatedEntry, type PersonDeadlines, known, stateOf } from "./model";

interface Props {
  profile: Profile;
  // Opens the page the time of the AHV pension is chosen on.
  onAhv: () => void;
  // The server holds a newer profile than the one shown here. Must keep its
  // identity between renders.
  onNewer: () => void;
}

type Who = "me" | "partner";

// Deadlines lists per person what is to do by when: the months the server
// works out from the date of birth and the time chosen for the AHV pension,
// and what only the pension fund's rules can date. Nothing is entered here.
export function Deadlines({ profile, onAhv, onNewer }: Props) {
  const { t } = useTranslation();
  const a = profile.answers;
  const people: Who[] = paired(a) ? ["me", "partner"] : ["me"];
  const name = (who: Who) => (who === "me" ? a.name : a.partnerName) ?? "";

  const { current, pending, failed, retry } = useResult(
    api.deadlines,
    profile.revision,
    onNewer,
  );

  return (
    <main className="overview pension">
      <p className="kicker">{t("deadlines.kicker")}</p>
      <h1>{t("deadlines.title")}</h1>
      <p className="intro">{t("deadlines.intro")}</p>

      {failed && (
        <div className="hint" role="alert">
          {t("deadlines.failed")}{" "}
          <button onClick={retry}>{t("status.retry")}</button>
        </div>
      )}
      <div className={pending ? "pending" : ""} aria-busy={pending}>
        {current &&
          people.map((who) => (
            <Person
              key={who}
              title={people.length > 1 ? name(who) : ""}
              list={current[who]}
              onAhv={onAhv}
            />
          ))}
      </div>

      <h2>{t("deadlines.notes")}</h2>
      <ul className="notes">
        <li>{t("deadlines.noteMonth")}</li>
        <li>{t("deadlines.noteRules")}</li>
        <li>{t("deadlines.noteTied")}</li>
        <li>{t("deadlines.noteMissing")}</li>
      </ul>
      <p className="hint">{t("deadlines.source")}</p>
    </main>
  );
}

interface PersonProps {
  // The person's name when there are two; empty for one.
  title: string;
  list?: PersonDeadlines;
  onAhv: () => void;
}

function Person({ title, list, onAhv }: PersonProps) {
  const { t } = useTranslation();
  const heading = title
    ? t("deadlines.datesOf", { name: title })
    : t("deadlines.dates");
  if (!list) {
    return (
      <section>
        <h2>{heading}</h2>
        <p className="hint">{t("deadlines.unknown")}</p>
      </section>
    );
  }
  const dates = list.dates.filter((e) => known(e.code));
  const open = list.open.filter(known);
  return (
    <section>
      <h2>{heading}</h2>
      <p className="hint">
        {t(`deadlines.draw.${list.draw}`)}{" "}
        {list.flexible ? (
          <button onClick={onAhv}>{t("deadlines.change")}</button>
        ) : (
          t("deadlines.fixed")
        )}
      </p>
      <ol className="dates">
        {dates.map((e) => (
          <Dated key={e.code} entry={e} />
        ))}
      </ol>
      {open.length > 0 && (
        <>
          <h3>{t("deadlines.open")}</h3>
          <ul className="dates open">
            {open.map((code) => (
              <li key={code}>
                <div>
                  <strong>{t(`deadlines.item.${code}.title`)}</strong>
                  <p>{t(`deadlines.item.${code}.text`)}</p>
                  <small>{t(`deadlines.item.${code}.source`)}</small>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}

function Dated({ entry }: { entry: DatedEntry }) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  const code = entry.code;
  const state = stateOf(entry);
  return (
    // What is still possible stays as legible as what lies ahead.
    <li className={state && state !== "since" ? "past" : ""}>
      <time dateTime={entry.month}>
        {entry.until
          ? t("deadlines.span", {
              from: monthName(loc, entry.month),
              until: monthName(loc, entry.until),
            })
          : monthName(loc, entry.month)}
        {state && <em>{t(`deadlines.state.${state}`)}</em>}
      </time>
      <div>
        <strong>{t(`deadlines.item.${code}.title`)}</strong>
        <p>{t(`deadlines.item.${code}.text`)}</p>
        <small>{t(`deadlines.item.${code}.source`)}</small>
      </div>
    </li>
  );
}
