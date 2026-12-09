import type { TFunction } from "i18next";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import { type Profile, joint, paired } from "../entry/questions";
import { locale } from "../i18n";
import {
  type Comparison,
  type PensionInputs,
  type PersonResult,
  type Statement,
  type Total,
  type Variant,
  AGE,
  DEFAULTS,
  MAX_AMOUNT,
  NO_STATEMENT,
  SHARE,
  francs,
  parseReturn,
  parseWhole,
  percent,
  returnText,
  whole,
} from "./model";

interface Props {
  profile: Profile;
  // Stores the figures with the profile; the comparison follows the save.
  // A change to what is stored when its turn comes, not to what this render
  // shows: two fields left one after the other must not undo each other.
  onChange: (change: Patch) => void;
}

type Patch = Partial<Omit<PensionInputs, "me" | "partner">> & {
  me?: Partial<Statement>;
  partner?: Partial<Statement>;
};

// patched is the inputs with a change applied.
export function patched(
  inputs: PensionInputs | undefined,
  { me, partner, ...rest }: Patch,
): PensionInputs {
  const base = inputs ?? DEFAULTS;
  const next: PensionInputs = { ...base, ...rest };
  if (me) next.me = { ...(base.me ?? NO_STATEMENT), ...me };
  if (partner) next.partner = { ...(base.partner ?? NO_STATEMENT), ...partner };
  return next;
}

type Who = "me" | "partner";

// Pension is pension or capital: the figures of the pension fund statement
// per person, what the household assumes, and the three ways side by side.
export function Pension({ profile, onChange }: Props) {
  const { t } = useTranslation();
  const a = profile.answers;
  const inputs = profile.pension ?? DEFAULTS;
  const people: Who[] = paired(a) ? ["me", "partner"] : ["me"];
  const name = (who: Who) => (who === "me" ? a.name : a.partnerName) ?? "";

  const [comparison, setComparison] = useState<Comparison | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let gone = false;
    api
      .comparison()
      .then((c) => {
        if (gone) return;
        setComparison(c);
        setFailed(false);
      })
      .catch(() => {
        if (!gone) setFailed(true);
      });
    return () => {
      gone = true;
    };
    // Worked out anew for every stored state, and on "try again".
  }, [profile.revision, attempt]);
  // The comparison of an older state stays, dimmed, while the new one is on
  // its way: the page does not jump with every figure. Once that failed, it
  // says nothing about the figures shown and goes.
  const pending = comparison?.revision !== profile.revision;
  const current = pending && failed ? null : comparison;

  const setStatement = (who: Who, s: Partial<Statement>) =>
    onChange({ [who]: s });

  return (
    <main className="overview pension">
      <p className="kicker">{t("pension.kicker")}</p>
      <h1>{t("pension.title")}</h1>
      <p className="intro">{t("pension.intro")}</p>

      <h2>{t("pension.figures")}</h2>
      <p className="hint">{t("pension.figuresHint")}</p>
      <div className="people">
        {people.map((who) => (
          <StatementForm
            key={who}
            title={people.length > 1 ? name(who) : ""}
            value={inputs[who] ?? NO_STATEMENT}
            rate={current?.[who]?.rate}
            onChange={(s) => setStatement(who, s)}
          />
        ))}
      </div>

      <h2>{t("pension.assumptions")}</h2>
      <Assumptions inputs={inputs} onChange={onChange} />

      <h2>{t("pension.variants")}</h2>
      {failed && (
        <div className="hint" role="alert">
          {t("pension.failed")}{" "}
          <button onClick={() => setAttempt((n) => n + 1)}>
            {t("status.retry")}
          </button>
        </div>
      )}
      {!failed && current && !current.me && !current.partner && (
        <p className="hint">{t("pension.empty")}</p>
      )}
      <div className={pending ? "pending" : ""} aria-busy={pending}>
        {current &&
          people.map((who) => {
            const result = current[who];
            return (
              result && (
                <Variants
                  key={who}
                  title={people.length > 1 ? name(who) : ""}
                  result={result}
                />
              )
            );
          })}
        {current?.household && people.length > 1 && (
          <Totals totals={current.household} />
        )}
      </div>
      {(current?.me || current?.partner) && (
        <p className="hint">{t("pension.method")}</p>
      )}

      <h2>{t("pension.notes")}</h2>
      <ul className="notes">
        <li>{t("pension.noteQuarter")}</li>
        <li>{t("pension.noteDeadline")}</li>
        {joint(a) && <li>{t("pension.noteConsent")}</li>}
      </ul>
      <p className="hint">{t("pension.source")}</p>
    </main>
  );
}

interface FieldProps {
  label: string;
  // The stored value as the field shows it.
  shown: string;
  // parse answers the value to store, or null when the text is none.
  parse: (text: string) => number | null;
  invalid: string;
  onCommit: (n: number) => void;
  suffix?: string;
}

// Field is one number, stored when the field is left or Enter is pressed.
function Field({ label, shown, parse, invalid, onCommit, suffix }: FieldProps) {
  const id = useId();
  const [text, setText] = useState(shown);
  const [seen, setSeen] = useState(shown);
  const [bad, setBad] = useState(false);
  // Typed in since it was last stored: what is being typed stays.
  const [dirty, setDirty] = useState(false);
  // The stored value changed under the field (saved, or another browser's
  // copy): show it, unless someone is typing here right now.
  if (shown !== seen) {
    setSeen(shown);
    if (!dirty) {
      setText(shown);
      setBad(false);
    }
  }
  const commit = () => {
    const n = parse(text);
    setBad(n === null);
    if (n === null) return;
    setDirty(false);
    if (parse(shown) !== n) onCommit(n);
    else setText(shown);
  };
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <span className="in">
        <input
          id={id}
          inputMode="decimal"
          autoComplete="off"
          value={text}
          aria-invalid={bad || undefined}
          aria-describedby={bad ? `${id}-e` : undefined}
          onChange={(e) => {
            setText(e.target.value);
            setDirty(true);
          }}
          onBlur={commit}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.nativeEvent.isComposing) commit();
          }}
        />
        {suffix && <span aria-hidden="true">{suffix}</span>}
      </span>
      {bad && (
        <p id={`${id}-e`} className="err" role="alert">
          {invalid}
        </p>
      )}
    </div>
  );
}

interface StatementProps {
  title: string;
  value: Statement;
  rate?: number;
  onChange: (s: Partial<Statement>) => void;
}

function StatementForm({ title, value, rate, onChange }: StatementProps) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  // A yearly pension above the savings is two fields mixed up; the server
  // refuses it too.
  const pensionOf = (text: string) => {
    const n = parseWhole(text, MAX_AMOUNT);
    return n !== null && value.capital && n > value.capital ? null : n;
  };
  const capitalOf = (text: string) => {
    const n = parseWhole(text, MAX_AMOUNT);
    return n !== null && n && value.pension > n ? null : n;
  };
  return (
    <fieldset className="person">
      {title && <legend>{title}</legend>}
      <Field
        label={t("pension.age")}
        shown={value.age ? String(value.age) : ""}
        parse={(s) => (s.trim() ? parseWhole(s, AGE.max, AGE.min) : 0)}
        invalid={t("pension.invalid.age", AGE)}
        onCommit={(age) => onChange({ age })}
      />
      <Field
        label={t("pension.capital")}
        shown={whole(loc, value.capital)}
        parse={capitalOf}
        invalid={t("pension.invalid.amount")}
        onCommit={(capital) => onChange({ capital })}
      />
      <Field
        label={t("pension.yearly")}
        shown={whole(loc, value.pension)}
        parse={pensionOf}
        invalid={t("pension.invalid.amount")}
        onCommit={(pension) => onChange({ pension })}
      />
      {rate !== undefined && (
        <p className="hint">
          {t("pension.rate", { rate: percent(loc, rate) })}
        </p>
      )}
    </fieldset>
  );
}

function Assumptions({
  inputs,
  onChange,
}: {
  inputs: PensionInputs;
  onChange: (change: Patch) => void;
}) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  const id = useId();
  // The slider moves freely; the value is stored when it is let go.
  const [share, setShare] = useState(inputs.share);
  const [seen, setSeen] = useState(inputs.share);
  const [moved, setMoved] = useState(false);
  if (inputs.share !== seen) {
    setSeen(inputs.share);
    // Moved on since: an earlier position coming back from the server must
    // not pull the slider with it.
    if (!moved) setShare(inputs.share);
  }
  const commit = () => {
    setMoved(false);
    if (share !== inputs.share) onChange({ share });
  };
  return (
    <div className="person">
      <div className="field">
        <label htmlFor={id}>{t("pension.share")}</label>
        <span className="in">
          <input
            id={id}
            type="range"
            min={SHARE.min}
            max={SHARE.max}
            step={SHARE.step}
            value={share}
            aria-valuetext={t("pension.shareValue", { share })}
            onChange={(e) => {
              setShare(Number(e.target.value));
              setMoved(true);
            }}
            onPointerUp={commit}
            onKeyUp={commit}
            onBlur={commit}
          />
          <output htmlFor={id}>{t("pension.shareValue", { share })}</output>
        </span>
      </div>
      <Field
        label={t("pension.ret")}
        shown={returnText(loc, inputs.return)}
        parse={parseReturn}
        invalid={t("pension.invalid.ret")}
        onCommit={(ret) => onChange({ return: ret })}
        suffix="%"
      />
      <p className="hint">{t("pension.retHint")}</p>
    </div>
  );
}

function variantTitle(t: TFunction, share: number): string {
  if (share === 0) return t("pension.allPension");
  if (share === 100) return t("pension.allCapital");
  return t("pension.mix", { share });
}

function Variants({ title, result }: { title: string; result: PersonResult }) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  const lasts = (v: Variant) => {
    if (v.forever) return t("pension.forever");
    // The last age with a full year paid is the one before it falls short.
    return v.lasts ? String(v.lasts - 1) : t("pension.none");
  };
  return (
    <section className="ways" aria-label={title || t("pension.variants")}>
      {title && <h3>{title}</h3>}
      <div className="cols">
        {result.variants.map((v, i) => (
          <div key={i} className="way">
            <h4>{variantTitle(t, v.share)}</h4>
            <dl>
              <dt>{t("pension.perYear")}</dt>
              <dd>{v.pension ? francs(loc, v.pension) : t("pension.none")}</dd>
              <dt>{t("pension.once")}</dt>
              <dd>{v.capital ? francs(loc, v.capital) : t("pension.none")}</dd>
              <dt>{t("pension.lasts")}</dt>
              <dd>{lasts(v)}</dd>
            </dl>
          </div>
        ))}
      </div>
    </section>
  );
}

function Totals({ totals }: { totals: Total[] }) {
  const { t, i18n } = useTranslation();
  const loc = locale(i18n.language);
  return (
    <section className="ways" aria-label={t("pension.household")}>
      <h3>{t("pension.household")}</h3>
      <div className="cols">
        {totals.map((v, i) => (
          <div key={i} className="way">
            <h4>{variantTitle(t, v.share)}</h4>
            <dl>
              <dt>{t("pension.perYear")}</dt>
              <dd>{v.pension ? francs(loc, v.pension) : t("pension.none")}</dd>
              <dt>{t("pension.once")}</dt>
              <dd>{v.capital ? francs(loc, v.capital) : t("pension.none")}</dd>
            </dl>
          </div>
        ))}
      </div>
    </section>
  );
}
