import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { useTranslation } from "react-i18next";
import { locale } from "../i18n";
import { groupTitle, optionName } from "./format";
import {
  type Answers,
  type Groups,
  type Question,
  type Value,
  groups,
  options,
} from "./questions";

// Input sanity, not pension law: the server holds the same bounds.
const MIN_YEAR = 1930;
const MAX_YEAR = 2010;

interface Props {
  q: Question;
  answers: Answers;
  // Never disabled while a save runs: a button that stays grey after a hiccup
  // is a dead end. The caller stores answers one after the other.
  onAnswer: (v: Value) => void;
}

// Input is the control that answers q.
export function Input(props: Props) {
  switch (props.q.kind) {
    case "date":
      return <DateInput {...props} />;
    case "text":
    case "select":
      return <LineInput {...props} />;
    case "single":
      return <Single {...props} />;
    default:
      return <Multi {...props} />;
  }
}

// Focus without scrolling: where the question sits is the conversation's.
function useFocus<T extends HTMLElement>() {
  const ref = useRef<T>(null);
  useEffect(() => ref.current?.focus({ preventScroll: true }), []);
  return ref;
}

// clean is a name as stored: pasted tabs and line breaks become spaces (the
// server refuses control characters), runs of space one, none at the ends.
export const clean = (s: string): string =>
  // eslint-disable-next-line no-control-regex -- control characters are the point
  s.replace(/[\u0000-\u001f\u007f\s]+/g, " ").trim();

function LineInput({ q, answers, onAnswer }: Props) {
  const { t, i18n } = useTranslation();
  const [value, setValue] = useState((answers[q.key] as string) ?? "");
  const text = useFocus<HTMLInputElement>();
  const select = useFocus<HTMLSelectElement>();
  const send = () => {
    if (clean(value)) onAnswer(clean(value));
    else (text.current ?? select.current)?.focus();
  };
  const onKey = (e: KeyboardEvent) => {
    // Enter that confirms an input method's candidate is not the answer yet.
    if (e.key === "Enter" && !e.nativeEvent.isComposing) send();
  };
  const label = t(`q.${q.key}.placeholder`);
  // Sorted by name in the language shown: "Genf" and "Genève" sit elsewhere.
  const options = (q.options ?? [])
    .map((code) => ({ code, name: optionName(t, q, code) }))
    .sort((a, b) => a.name.localeCompare(b.name, locale(i18n.language)));
  return (
    <div className="ctl">
      <div className="row">
        {q.kind === "select" ? (
          <select
            ref={select}
            value={value}
            aria-label={label}
            onChange={(e) => setValue(e.target.value)}
            onKeyDown={onKey}
          >
            <option value="">{label}</option>
            {options.map((o) => (
              <option key={o.code} value={o.code}>
                {o.name}
              </option>
            ))}
          </select>
        ) : (
          <input
            ref={text}
            type="text"
            value={value}
            maxLength={80}
            placeholder={label}
            aria-label={label}
            onChange={(e) => setValue(e.target.value)}
            onKeyDown={onKey}
          />
        )}
        <button className="go" onClick={send}>
          {t("common.next")}
        </button>
      </div>
    </div>
  );
}

// parseDate reads day, month and year as typed; null unless they name a real
// day in the years the form takes.
export function parseDate(d: string, m: string, y: string): string | null {
  const [day, month, year] = [d, m, y].map((s) => parseInt(s, 10));
  const dt = new Date(Date.UTC(year, month - 1, day));
  const real =
    dt.getUTCFullYear() === year &&
    dt.getUTCMonth() === month - 1 &&
    dt.getUTCDate() === day;
  if (!real || year < MIN_YEAR || year > MAX_YEAR) return null;
  const two = (n: number) => String(n).padStart(2, "0");
  return `${year}-${two(month)}-${two(day)}`;
}

// Three plain fields instead of the browser's date picker: that one differs
// per browser and is slow for a birth year.
function DateInput({ q, answers, onAnswer }: Props) {
  const { t } = useTranslation();
  const before = (answers[q.key] as string | undefined)?.split("-").reverse();
  const [parts, setParts] = useState<string[]>(before ?? ["", "", ""]);
  const [invalid, setInvalid] = useState(false);
  const fields = useRef<(HTMLInputElement | null)[]>([]);
  useEffect(() => fields.current[0]?.focus({ preventScroll: true }), []);
  const spec = [
    { name: "day", holder: "dd", len: 2 },
    { name: "month", holder: "mm", len: 2 },
    { name: "year", holder: "yyyy", len: 4 },
  ];
  const send = () => {
    const v = parseDate(parts[0], parts[1], parts[2]);
    if (v) onAnswer(v);
    else setInvalid(true);
  };
  return (
    <div className="ctl">
      <div className="row">
        {spec.map((f, i) => (
          <input
            key={f.name}
            ref={(el) => {
              fields.current[i] = el;
            }}
            className={f.len === 4 ? "part year" : "part"}
            type="text"
            inputMode="numeric"
            maxLength={f.len}
            placeholder={t(`date.${f.holder}`)}
            aria-label={t(`date.${f.name}`)}
            value={parts[i]}
            onChange={(e) => {
              const v = e.target.value.replace(/\D/g, "");
              setParts(parts.map((p, j) => (j === i ? v : p)));
              setInvalid(false);
              // A full field hands on to the next: a date is typed in one go.
              if (v.length === f.len) fields.current[i + 1]?.focus();
            }}
            onKeyDown={(e) => {
              // Enter that confirms an input method's candidate is not the answer yet.
              if (e.key === "Enter" && !e.nativeEvent.isComposing) send();
              if (e.key === "Backspace" && !parts[i])
                fields.current[i - 1]?.focus();
            }}
          />
        ))}
        <button className="go" onClick={send}>
          {t("common.next")}
        </button>
      </div>
      {invalid && (
        <p className="small" role="alert">
          {t("date.invalid")}
        </p>
      )}
    </div>
  );
}

function Single({ q, answers, onAnswer }: Props) {
  const { t } = useTranslation();
  const current = answers[q.key];
  const chip = (code: string, quiet: boolean) => (
    <button
      key={code}
      className={
        "chip" + (quiet ? " quiet" : "") + (current === code ? " on" : "")
      }
      onClick={() => onAnswer(code)}
    >
      {optionName(t, q, code)}
    </button>
  );
  return (
    <div className="ctl">
      <div className="chips">
        {options(q, answers).map((code) => chip(code, false))}
        {q.quiet && chip(q.quiet, true)}
      </div>
    </div>
  );
}

// Several ticks, for a couple per person: a multi question is one group
// without a title, a groups question one per person plus what they share.
function Multi({ q, answers, onAnswer }: Props) {
  const { t } = useTranslation();
  const asked =
    q.kind === "groups"
      ? groups(q, answers)
      : [{ id: "me" as const, options: q.options ?? [] }];
  const [sets, setSets] = useState<Record<string, string[]>>(() => {
    const before =
      q.kind === "groups"
        ? ((answers[q.key] as Groups | undefined) ?? { me: [] })
        : { me: (answers[q.key] as string[] | undefined) ?? [] };
    return Object.fromEntries(
      asked.map((g) => [g.id, before[g.id] ?? []] as const),
    );
  });
  // A group that was not asked when this mounted has no ticks yet: who is
  // asked can change under it, when another browser's answers come in.
  const ticks = (group: string): string[] => sets[group] ?? [];
  const count = asked.reduce((n, g) => n + ticks(g.id).length, 0);
  const toggle = (group: string, code: string) =>
    setSets((s) => {
      const before = s[group] ?? [];
      return {
        ...s,
        [group]: before.includes(code)
          ? before.filter((c) => c !== code)
          : [...before, code],
      };
    });
  const send = () => {
    // In the order offered, whatever order they were ticked in.
    const picked = Object.fromEntries(
      asked.map(
        (g) =>
          [g.id, g.options.filter((o) => ticks(g.id).includes(o))] as const,
      ),
    );
    onAnswer(q.kind === "groups" ? (picked as unknown as Groups) : picked.me);
  };
  return (
    <div className="ctl">
      <p className="small many">{t("common.many")}</p>
      {asked.map((g) => {
        const title = q.kind === "groups" ? groupTitle(t, answers, g.id) : "";
        return (
          <div key={g.id} role="group" aria-label={title || undefined}>
            {title && <div className="grp">{title}</div>}
            <div className="chips">
              {g.options.map((code) => {
                const on = ticks(g.id).includes(code);
                return (
                  <button
                    key={code}
                    className={"chip tick" + (on ? " on" : "")}
                    aria-pressed={on}
                    onClick={() => toggle(g.id, code)}
                  >
                    {optionName(t, q, code)}
                  </button>
                );
              })}
            </div>
          </div>
        );
      })}
      <button className="go multi-go" onClick={send}>
        {count ? t("common.next") : t("common.noneNext")}
      </button>
    </div>
  );
}
