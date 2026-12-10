import type { TFunction } from "i18next";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import { Field } from "../common/Field";
import { useResult } from "../common/useResult";
import { type Profile, joint, paired } from "../entry/questions";
import { locale } from "../i18n";
import { francs, parseWhole, whole } from "../pension/model";
import {
  type Age,
  type AhvPatch,
  type AhvPerson,
  type Forecast,
  type Kind,
  type PersonResult,
  EARLY,
  LATE,
  MAX_MONTHLY,
  NO_PERSON,
  monthName,
  rateText,
} from "./model";

interface Props {
  profile: Profile;
  // Stores the entries with the profile; the calculation follows the save.
  // A change to what is stored when its turn comes (see Pension). False when
  // it was not stored.
  onChange: (change: AhvPatch) => Promise<boolean>;
  // The server holds a newer profile than the one shown here. Must keep its
  // identity between renders.
  onNewer: () => void;
}

type Who = "me" | "partner";

const ageText = (t: TFunction, age: Age): string =>
  age.months
    ? t("ahv.ageMonths", { years: age.years, count: age.months })
    : t("ahv.age", { years: age.years });

// Ahv is the AHV pension drawn earlier or later: the forecast's pension per
// person, the three times to start side by side, and what the household
// draws in all with the ones it picks.
export function Ahv({ profile, onChange, onNewer }: Props) {
  const { t } = useTranslation();
  const a = profile.answers;
  const people: Who[] = paired(a) ? ["me", "partner"] : ["me"];
  const name = (who: Who) => (who === "me" ? a.name : a.partnerName) ?? "";
  const title = (who: Who) => (people.length > 1 ? name(who) : "");
  const entered = (who: Who) => profile.ahv?.[who] ?? NO_PERSON;

  const { current, pending, failed, retry } = useResult(
    api.forecast,
    profile.revision,
    onNewer,
  );
  const results = people.map((who) => current?.[who]);
  const transition = results.some((r) => r?.reason === "transition");

  return (
    <main className="overview pension">
      <p className="kicker">{t("ahv.kicker")}</p>
      <h1>{t("ahv.title")}</h1>
      <p className="intro">{t("ahv.intro")}</p>

      <h2>{t("ahv.figures")}</h2>
      <p className="hint">{t("ahv.figuresHint")}</p>
      <div className="people">
        {people.map((who) => (
          <PersonForm
            key={who}
            title={title(who)}
            value={entered(who)}
            result={current?.[who]}
            forecast={current}
            onChange={(p) => onChange({ [who]: p })}
          />
        ))}
      </div>

      <h2>{t("ahv.variants")}</h2>
      {failed && (
        <div className="hint" role="alert">
          {t("ahv.failed")} <button onClick={retry}>{t("status.retry")}</button>
        </div>
      )}
      {!failed && current && results.every((r) => !r?.variants) && (
        <p className="hint">{t("ahv.empty")}</p>
      )}
      <div className={pending ? "pending" : ""} aria-busy={pending}>
        {current &&
          people.map((who) => {
            const result = current[who];
            return (
              result?.variants && (
                <Variants
                  key={who}
                  title={title(who)}
                  result={result}
                  choice={entered(who).choice ?? "reference"}
                  onChoose={(choice) => void onChange({ [who]: { choice } })}
                />
              )
            );
          })}
        {results.some((r) => r?.variants) && (
          <p className="hint">{t("ahv.method")}</p>
        )}

        {current && results.some((r) => r?.variants) && (
          <Sum forecast={current} names={people.map(name)} couple={joint(a)} />
        )}
      </div>

      <h2>{t("ahv.notes")}</h2>
      <ul className="notes">
        <li>{t("ahv.noteEarly")}</li>
        <li>{t("ahv.noteContrib")}</li>
        <li>{t("ahv.noteDefer")}</li>
        <li>{t("ahv.noteLow")}</li>
        {joint(a) && <li>{t("ahv.noteCouple")}</li>}
        {transition && <li>{t("ahv.noteTransition")}</li>}
        <li>{t("ahv.noteRates")}</li>
      </ul>
      {current && (
        <p className="hint">{t("ahv.source", { year: current.year })}</p>
      )}
    </main>
  );
}

interface PersonProps {
  title: string;
  value: AhvPerson;
  result?: PersonResult;
  // For the highest pension of the year: more than that is no one person's.
  forecast: Forecast | null;
  onChange: (p: Partial<AhvPerson>) => Promise<boolean>;
}

function PersonForm(props: PersonProps) {
  const { title, value, result, forecast, onChange } = props;
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  // A number of months within the span; an empty field is none.
  const months = (span: { min: number; max: number }) => (text: string) =>
    parseWhole(text, span.max, span.min) || null;
  return (
    <fieldset className="person">
      {title && <legend>{title}</legend>}
      <Field
        label={t("ahv.pension")}
        shown={whole(loc, value.pension)}
        parse={(s) => parseWhole(s, MAX_MONTHLY)}
        invalid={t("ahv.invalid.pension", {
          max: whole(loc, MAX_MONTHLY),
        })}
        onCommit={(pension) => onChange({ pension })}
      />
      {forecast && value.pension > forecast.maximum && (
        <p className="hint">
          {t("ahv.aboveMaximum", {
            max: francs(loc, forecast.maximum),
            year: forecast.year,
          })}
        </p>
      )}
      {result && (
        <p className="hint">
          {t("ahv.reference", {
            age: ageText(t, result.reference),
            from: monthName(loc, result.from),
          })}
        </p>
      )}
      {result?.flexible && (
        <>
          <Field
            label={t("ahv.early")}
            shown={String(value.early)}
            parse={months(EARLY)}
            invalid={t("ahv.invalid.months", EARLY)}
            onCommit={(early) => onChange({ early })}
          />
          <Field
            label={t("ahv.late")}
            shown={String(value.late)}
            parse={months(LATE)}
            invalid={t("ahv.invalid.months", LATE)}
            onCommit={(late) => onChange({ late })}
          />
        </>
      )}
      {result?.reason && <p className="hint">{t(`ahv.${result.reason}`)}</p>}
    </fieldset>
  );
}

interface VariantsProps {
  title: string;
  result: PersonResult;
  choice: Kind;
  onChoose: (kind: Kind) => void;
}

function Variants({ title, result, choice, onChoose }: VariantsProps) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  const variants = result.variants ?? [];
  return (
    <section className="ways" aria-label={title || t("ahv.variants")}>
      {title && <h3>{title}</h3>}
      <div className={variants.length > 1 ? "cols" : "cols one"}>
        {variants.map((v) => (
          <div key={v.kind} className="way">
            <h4>{t(`ahv.kind.${v.kind}`)}</h4>
            <dl>
              <dt>{t("ahv.from")}</dt>
              <dd>
                {monthName(loc, v.from)}
                <small>{t("ahv.atAge", { age: ageText(t, v.age) })}</small>
              </dd>
              <dt>{t(v.rate > 0 ? "ahv.supplement" : "ahv.reduction")}</dt>
              <dd>{v.rate ? rateText(loc, v.rate) : t("pension.none")}</dd>
              <dt>{t("ahv.monthly")}</dt>
              <dd>{francs(loc, v.monthly)}</dd>
              <dt>{t("ahv.yearly")}</dt>
              <dd>{francs(loc, v.yearly)}</dd>
              <dt>{t("ahv.even")}</dt>
              <dd>
                {v.even
                  ? t("ahv.atAge", { age: ageText(t, v.even) })
                  : t("pension.none")}
              </dd>
            </dl>
            {variants.length > 1 && (
              <button
                className="pick"
                aria-pressed={v.kind === choice}
                onClick={() => onChoose(v.kind)}
              >
                {t(v.kind === choice ? "ahv.used" : "ahv.use")}
              </button>
            )}
          </div>
        ))}
      </div>
    </section>
  );
}

interface SumProps {
  forecast: Forecast;
  names: string[];
  couple: boolean;
}

// Sum is what everyone draws together, each as picked: month by month until
// nothing changes any more, and what that comes to a year.
function Sum({ forecast, names, couple }: SumProps) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  const house = forecast.household;
  const amount = (n: number) => (n ? francs(loc, n) : t("pension.none"));
  const pair = names.length > 1;
  return (
    <section className="ways" aria-label={t("ahv.sum")}>
      <h3>{t("ahv.sum")}</h3>
      {!house && <p className="hint">{t("ahv.sumEmpty")}</p>}
      {house && (
        <>
          <p className="hint">{t(pair ? "ahv.sumHintPair" : "ahv.sumHint")}</p>
          <table className="phases">
            <thead>
              <tr>
                <th scope="col">{t("ahv.from")}</th>
                {pair ? (
                  <>
                    {names.map((n, i) => (
                      <th key={i} scope="col">
                        {n}
                      </th>
                    ))}
                    <th scope="col">{t("ahv.together")}</th>
                  </>
                ) : (
                  <th scope="col">{t("ahv.monthly")}</th>
                )}
              </tr>
            </thead>
            <tbody>
              {house.phases.map((p) => (
                <tr key={p.from}>
                  <th scope="row">{monthName(loc, p.from)}</th>
                  <td>{amount(p.me)}</td>
                  {pair && (
                    <>
                      <td>{amount(p.partner)}</td>
                      <td>{amount(p.sum)}</td>
                    </>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
          {couple && pair && (
            <p className="hint">
              {t(house.capped ? "ahv.capped" : "ahv.uncapped", {
                ceiling: francs(loc, house.ceiling),
                year: forecast.year,
              })}
            </p>
          )}
          <dl className="sum">
            <dt>{t("ahv.sumAhv")}</dt>
            <dd>{francs(loc, house.yearly)}</dd>
            {forecast.fund !== undefined && forecast.total !== undefined && (
              <>
                <dt>{t("ahv.sumFund")}</dt>
                <dd>{francs(loc, forecast.fund)}</dd>
                <dt>{t("ahv.sumTotal")}</dt>
                <dd>{francs(loc, forecast.total)}</dd>
              </>
            )}
          </dl>
          {forecast.fund === undefined && (
            <p className="hint">{t("ahv.fundMissing")}</p>
          )}
        </>
      )}
    </section>
  );
}
