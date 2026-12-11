import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import { Field } from "../common/Field";
import { useResult } from "../common/useResult";
import { type Profile, joint, paired } from "../entry/questions";
import { locale } from "../i18n";
import { MAX_AMOUNT, francs, parseWhole, whole } from "../pension/model";
import {
  type Asset,
  type Confession,
  type Directory,
  type Kind,
  type Owner,
  type TaxInputs,
  type Taxes as Result,
  type Variant,
  type Year,
  CONFESSIONS,
  KINDS,
  MAX_ASSETS,
  MAX_LABEL,
  NO_INPUTS,
  YEAR,
  added,
} from "./model";

// A change to the entries as they are stored when its turn comes, not as
// this render shows them: two fields left one after the other must not undo
// each other.
type Change = (inputs: TaxInputs) => TaxInputs;

interface Props {
  profile: Profile;
  // False when it was not stored.
  onChange: (change: Change) => Promise<boolean>;
  // The server holds a newer profile than the one shown here. Must keep its
  // identity between renders.
  onNewer: () => void;
}

// The cantons with texts of their own: the source of their tariff.
const SOURCED = [
  "AG",
  "AR",
  "BE",
  "BL",
  "BS",
  "GE",
  "FR",
  "GL",
  "GR",
  "JU",
  "LU",
  "NE",
  "NW",
  "OW",
  "SG",
  "SH",
  "SO",
  "TG",
  "TI",
  "UR",
  "VD",
  "ZH",
];

// The cantons that tax capital benefits at one rate whatever the household:
// the tariff of married couples for a parent holds at the Confederation only.
const ONE_RATE = ["BL", "BS", "GL", "LU", "NW", "OW", "UR"];

// The cantons that give the tariff of married couples to spouses alone, not
// to a parent taxed alone.
const SPOUSES_ONLY = ["NE", "VD"];

// The cantons that tax each person's benefits apart, without adding up those
// of a couple.
const APART = ["BL", "BS"];

// The cantons whose churches levy no tax: no confession is asked for, from
// the first render on and whatever becomes of the result.
const CHURCHLESS = ["GE", "NE", "VD"];

// Taxes is what drawing pension assets as capital costs in tax: where the
// household lives, what it draws when, and its plan next to drawing
// everything in one year.
export function Taxes({ profile, onChange, onNewer }: Props) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  const a = profile.answers;
  const inputs = profile.tax ?? NO_INPUTS;
  const people: Owner[] = paired(a) ? ["me", "partner"] : ["me"];
  const name = (who: Owner) => (who === "me" ? a.name : a.partnerName) ?? "";
  const title = (who: Owner) => (people.length > 1 ? name(who) : "");
  const canton = a.canton ?? "";

  const { current, pending, failed, retry } = useResult(
    api.taxes,
    profile.revision,
    onNewer,
  );
  const places = useDirectory(canton);
  const directory = places.list;
  const churchless = CHURCHLESS.includes(canton);
  // Whoever is taxed alone is asked for children: spouses have the tariff
  // a parent gets anyway.
  const alone = !joint(a);
  // What pension or capital has as the part drawn as capital, to take over.
  const funds = useResult(api.comparison, profile.revision, onNewer);

  // By the pot's own number, not its place: the list a change meets when
  // its turn comes may have lost or gained pots since this render.
  const setAsset = (id: number, change: Partial<Asset>) =>
    onChange((s) => ({
      ...s,
      assets: s.assets.map((x) => (x.id === id ? { ...x, ...change } : x)),
    }));
  const remove = (id: number) =>
    onChange((s) => ({ ...s, assets: s.assets.filter((x) => x.id !== id) }));
  const hasFund = (s: TaxInputs, who: Owner) =>
    s.assets.some((x) => x.owner === who && x.kind === "pk");
  // The server stores no more pots than this.
  const full = (s: TaxInputs) => s.assets.length >= MAX_ASSETS;
  const add = (who: Owner) =>
    onChange((s) =>
      full(s)
        ? s
        : added(s, {
            owner: who,
            // Most have one pension fund, and then pots of the third pillar.
            kind: hasFund(s, who) ? "3a" : "pk",
            amount: 0,
            year: 0,
          }),
    );
  // Once: a second click finds the pension fund's pot there.
  const takeOver = (who: Owner, amount: number) =>
    onChange((s) =>
      hasFund(s, who) || full(s)
        ? s
        : added(s, { owner: who, kind: "pk", amount, year: 0 }),
    );
  // By name, as the household looks for its own: the directory comes by
  // number.
  const listed = [...(directory?.municipalities ?? [])].sort((x, y) =>
    x.name.localeCompare(y.name, loc),
  );

  return (
    <main className="overview pension taxes">
      <p className="kicker">{t("taxes.kicker")}</p>
      <h1>{t("taxes.title")}</h1>
      <p className="intro">
        {t(churchless ? "taxes.introOnly" : "taxes.intro")}
      </p>

      <h2>{t(churchless ? "taxes.whereOnly" : "taxes.where")}</h2>
      <p className="hint">
        {t(churchless ? "taxes.whereOnlyHint" : "taxes.whereHint", {
          canton: t(`opt.canton.${canton}`),
        })}{" "}
        {alone && t("taxes.childrenHint")}
      </p>
      <div className="person">
        <Choice
          label={t("taxes.municipality")}
          value={inputs.municipality ? String(inputs.municipality) : ""}
          empty={t("taxes.choose")}
          loading={!directory}
          options={listed.map((m) => ({
            value: String(m.number),
            text: m.name,
          }))}
          onChange={(v) =>
            onChange((s) => ({ ...s, municipality: Number(v) || undefined }))
          }
        />
        {places.failed && (
          <div className="hint" role="alert">
            {t("taxes.noDirectory")}{" "}
            <button onClick={places.retry}>{t("status.retry")}</button>
          </div>
        )}
      </div>
      <div className="people">
        {(churchless && !alone ? [] : people).map((who) => {
          const key = who === "me" ? "confession" : "partnerConfession";
          const parent = who === "me" ? "parent" : "partnerParent";
          return (
            <div className="person" key={who}>
              {alone && (
                <Choice
                  label={
                    title(who)
                      ? t("taxes.childrenOf", { name: name(who) })
                      : t("taxes.children")
                  }
                  value={inputs[parent] ? "yes" : "no"}
                  options={[
                    { value: "no", text: t("taxes.childrenNo") },
                    { value: "yes", text: t("taxes.childrenYes") },
                  ]}
                  onChange={(v) =>
                    onChange((s) => ({
                      ...s,
                      [parent]: v === "yes" || undefined,
                    }))
                  }
                />
              )}
              {churchless || (
                <Choice
                  label={
                    title(who)
                      ? t("taxes.confessionOf", { name: name(who) })
                      : t("taxes.confession")
                  }
                  value={inputs[key] ?? ""}
                  empty={t("taxes.choose")}
                  options={CONFESSIONS.map((c) => ({
                    value: c,
                    text: t(`taxes.confessions.${c}`),
                  }))}
                  onChange={(v) =>
                    onChange((s) => ({
                      ...s,
                      [key]: (v || undefined) as Confession | undefined,
                    }))
                  }
                />
              )}
            </div>
          );
        })}
      </div>
      {alone && inputs.parent && inputs.partnerParent && (
        <p className="hint">{t("taxes.childrenBoth")}</p>
      )}

      <h2>{t("taxes.assets")}</h2>
      <p className="hint">{t("taxes.assetsHint")}</p>
      <div className="people">
        {people.map((who) => {
          const own = inputs.assets.filter((x) => x.owner === who);
          const capital = funds.current?.[who]?.variants[1]?.capital ?? 0;
          return (
            <fieldset className="person" key={who}>
              {title(who) && <legend>{title(who)}</legend>}
              {own.map((asset, n) => (
                <AssetForm
                  key={asset.id}
                  name={t("taxes.asset", { n: n + 1 })}
                  asset={asset}
                  onChange={(change) => setAsset(asset.id, change)}
                  onRemove={() => void remove(asset.id)}
                />
              ))}
              <p className="more">
                <button
                  className="pick"
                  disabled={full(inputs)}
                  onClick={() => void add(who)}
                >
                  {t("taxes.add")}
                </button>
                {capital > 0 && !hasFund(inputs, who) && !full(inputs) && (
                  <button
                    className="pick"
                    onClick={() => void takeOver(who, capital)}
                  >
                    {t("taxes.takeOver", { amount: francs(loc, capital) })}
                  </button>
                )}
              </p>
            </fieldset>
          );
        })}
      </div>

      <h2>{t("taxes.compare")}</h2>
      {failed && (
        <div className="hint" role="alert">
          {t("taxes.failed")}{" "}
          <button onClick={retry}>{t("status.retry")}</button>
        </div>
      )}
      {!failed && current && !current.plan && (
        <p className="hint">{t("taxes.empty")}</p>
      )}
      {current && !current.cantonal && (
        <p className="hint" role="note">
          {current.needsBirth
            ? t("taxes.needsBirth")
            : t("taxes.noCanton", { canton: t(`opt.canton.${canton}`) })}
        </p>
      )}
      {current?.cantonal && !current.municipal && (
        <p className="hint" role="note">
          {t(churchless ? "taxes.noCommune" : "taxes.noMunicipality")}
        </p>
      )}
      {current?.plan && current.municipal && !current.church && (
        <p className="hint" role="note">
          {t(current.unrecorded ? "taxes.unrecorded" : "taxes.noConfession")}
        </p>
      )}
      <div className={pending ? "pending" : ""} aria-busy={pending}>
        {current?.plan && current.together && (
          <>
            <section className="ways" aria-label={t("taxes.compare")}>
              <div className="cols two">
                <Way
                  title={t("taxes.plan")}
                  variant={current.plan}
                  result={current}
                />
                <Way
                  title={t("taxes.together")}
                  variant={current.together}
                  result={current}
                />
              </div>
            </section>
            <p className="diff">{difference(current)}</p>
          </>
        )}
      </div>

      <h2>{t("taxes.notes")}</h2>
      <ul className="notes">
        <li>
          {t(
            !joint(a)
              ? "taxes.noteYear"
              : APART.includes(canton)
                ? "taxes.noteYearApart"
                : "taxes.noteYearJoint",
            { canton: t(`opt.canton.${canton}`) },
          )}
        </li>
        {alone && (
          <li>
            {SPOUSES_ONLY.includes(canton)
              ? t("taxes.noteParentSpousesOnly", {
                  canton: t(`opt.canton.${canton}`),
                })
              : ONE_RATE.includes(canton)
                ? t("taxes.noteParentOneRate", {
                    canton: t(`opt.canton.${canton}`),
                  })
                : t("taxes.noteParent")}
          </li>
        )}
        {canton === "TI" && <li>{t("taxes.noteAge")}</li>}
        {canton === "TG" && <li>{t("taxes.noteThurgau")}</li>}
        <li>{t("taxes.noteToday")}</li>
        {current?.varies && (
          <li>
            {t(canton === "VD" ? "taxes.noteFractions" : "taxes.noteVaries")}
          </li>
        )}
        <li>{t("taxes.noteEstimate")}</li>
      </ul>
      {current && (
        <p className="hint">
          {t("taxes.source", { year: current.editions.federal })}
          {current.cantonal && SOURCED.includes(canton) && (
            <>
              {" "}
              {t(`taxes.sourceCanton.${canton}`, {
                year: current.editions.canton,
              })}
            </>
          )}
          {current.municipal && SOURCED.includes(canton) && (
            <>
              {" "}
              {t(`taxes.sourceMultipliers.${canton}`, {
                year: current.editions.multipliers,
              })}
            </>
          )}
          {directory && (
            <>
              {" "}
              {t("taxes.sourceDirectory", {
                date: new Intl.DateTimeFormat(loc, {
                  dateStyle: "long",
                  timeZone: "UTC",
                }).format(new Date(directory.asOf)),
              })}
            </>
          )}
        </p>
      )}
    </main>
  );

  function difference(r: Result): string {
    const saved = (r.together?.total ?? 0) - (r.plan?.total ?? 0);
    // Equal sums are not one year: people taxed apart, or amounts at the
    // top of the tariff, cost the same however they are spread.
    if (r.plan?.years.length === 1) return t("taxes.same");
    if (saved === 0) return t("taxes.equal");
    return t(saved > 0 ? "taxes.less" : "taxes.more", {
      amount: francs(loc, Math.abs(saved)),
    });
  }
}

// useDirectory loads the municipalities of the canton: list is null until
// they are here, and when they cannot be had. The rest of the page stands
// without them.
function useDirectory(canton: string): {
  list: Directory | null;
  failed: boolean;
  retry: () => void;
} {
  const [loaded, setLoaded] = useState<{ canton: string; d: Directory } | null>(
    null,
  );
  const [attempt, setAttempt] = useState(0);
  // A failure belongs to the load it happened in.
  const load = `${canton}-${attempt}`;
  const [failedLoad, setFailedLoad] = useState("");
  useEffect(() => {
    if (!canton) return;
    let gone = false;
    api
      .municipalities(canton)
      .then((d) => {
        if (!gone) setLoaded({ canton, d });
      })
      .catch(() => {
        if (!gone) setFailedLoad(load);
      });
    return () => {
      gone = true;
    };
  }, [canton, load]);
  return {
    list: loaded?.canton === canton ? loaded.d : null,
    failed: failedLoad === load,
    retry: () => setAttempt((n) => n + 1),
  };
}

interface ChoiceProps {
  label: string;
  value: string;
  // The option that stands for nothing chosen.
  empty?: string;
  // The options are not here yet.
  loading?: boolean;
  options: { value: string; text: string }[];
  onChange: (value: string) => void;
}

// Choice is one of a list, stored as it is chosen.
function Choice(props: ChoiceProps) {
  const { label, value, empty, loading, options, onChange } = props;
  const id = useId();
  // A stored value stays what it is while the list is loading, rather than
  // reading as nothing chosen. One the loaded list does not hold (the
  // municipality of a canton left since) is nothing chosen.
  const known = !value || options.some((o) => o.value === value);
  const waiting = !known && !!loading;
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <span className="in">
        <select
          id={id}
          value={known || waiting ? value : ""}
          onChange={(e) => onChange(e.target.value)}
        >
          {empty !== undefined && <option value="">{empty}</option>}
          {waiting && <option value={value}>…</option>}
          {options.map((o) => (
            <option key={o.value} value={o.value}>
              {o.text}
            </option>
          ))}
        </select>
      </span>
    </div>
  );
}

interface TextProps {
  label: string;
  shown: string;
  // False when it was not stored.
  onCommit: (text: string) => Promise<boolean>;
}

// Text is a short free text, stored when the field is left or Enter is
// pressed.
function Text({ label, shown, onCommit }: TextProps) {
  const id = useId();
  const [text, setText] = useState(shown);
  const [seen, setSeen] = useState(shown);
  if (shown !== seen) {
    setSeen(shown);
    setText(shown);
  }
  const commit = () => {
    const next = text.trim();
    if (next === shown) {
      setText(shown);
      return;
    }
    // Not stored: the field must not read as if it were.
    void onCommit(next).then((ok) => {
      if (!ok) setText(shown);
    });
  };
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <span className="in">
        <input
          id={id}
          type="text"
          autoComplete="off"
          maxLength={MAX_LABEL}
          value={text}
          onChange={(e) => setText(e.target.value)}
          onBlur={commit}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.nativeEvent.isComposing) commit();
          }}
        />
      </span>
    </div>
  );
}

interface AssetProps {
  // What the group of fields is called: several of them stand on the page.
  name: string;
  asset: Asset;
  onChange: (change: Partial<Asset>) => Promise<boolean>;
  onRemove: () => void;
}

function AssetForm({ name, asset, onChange, onRemove }: AssetProps) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  return (
    <div className="asset" role="group" aria-label={name}>
      <Choice
        label={t("taxes.kind")}
        value={asset.kind}
        options={KINDS.map((k) => ({
          value: k,
          text: t(`taxes.kinds.${k}`),
        }))}
        onChange={(kind) => void onChange({ kind: kind as Kind })}
      />
      <Text
        label={t("taxes.label")}
        shown={asset.label ?? ""}
        onCommit={(label) => onChange({ label: label || undefined })}
      />
      <Field
        label={t("taxes.amount")}
        shown={whole(loc, asset.amount)}
        parse={(s) => parseWhole(s, MAX_AMOUNT)}
        invalid={t("pension.invalid.amount")}
        onCommit={(amount) => onChange({ amount })}
      />
      <Field
        label={t("taxes.year")}
        shown={asset.year ? String(asset.year) : ""}
        parse={(s) => (s.trim() ? parseWhole(s, YEAR.max, YEAR.min) : 0)}
        invalid={t("taxes.invalidYear", YEAR)}
        onCommit={(year) => onChange({ year })}
      />
      <button className="pick" onClick={onRemove}>
        {t("taxes.remove")}
      </button>
    </div>
  );
}

interface WayProps {
  title: string;
  variant: Variant;
  result: Result;
}

function Way({ title, variant, result }: WayProps) {
  const { t } = useTranslation();
  return (
    <div className="way">
      <h4>{title}</h4>
      {variant.years.map((y) => (
        <Lines key={y.year} title={String(y.year)} of={y} result={result} />
      ))}
      {variant.years.length > 1 && (
        <Lines title={t("taxes.sum")} of={variant} result={result} sum />
      )}
    </div>
  );
}

interface LinesProps {
  title: string;
  of: Year | Variant;
  result: Result;
  sum?: boolean;
}

// Lines is one tax year, or the sum over them: what is drawn and who
// levies how much on it.
function Lines({ title, of, result, sum }: LinesProps) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  // A tax that is not in the sums is said to be open, not shown as nothing.
  const local = (n: number) =>
    result.municipal ? francs(loc, n) : t("taxes.open");
  return (
    <section className={sum ? "year sum" : "year"} aria-label={title}>
      <h5>{title}</h5>
      <dl>
        <dt>{t("taxes.drawn")}</dt>
        <dd>{francs(loc, of.amount)}</dd>
        <dt>{t("taxes.federal")}</dt>
        <dd>{francs(loc, of.federal)}</dd>
        <dt>{t("taxes.canton")}</dt>
        <dd>{result.cantonal ? francs(loc, of.canton) : t("taxes.open")}</dd>
        <dt>{t("taxes.municipal")}</dt>
        <dd>{local(of.municipality)}</dd>
        {!result.churchless && (
          <>
            <dt>{t("taxes.church")}</dt>
            <dd>{result.church ? francs(loc, of.church) : t("taxes.open")}</dd>
          </>
        )}
        <dt className="total">{t("taxes.total")}</dt>
        <dd className="total">{francs(loc, of.total)}</dd>
      </dl>
    </section>
  );
}
