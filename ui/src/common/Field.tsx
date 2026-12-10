import { useId, useState } from "react";

interface FieldProps {
  label: string;
  // The stored value as the field shows it.
  shown: string;
  // parse answers the value to store, or null when the text is none.
  parse: (text: string) => number | null;
  invalid: string;
  // False when the value was not stored.
  onCommit: (n: number) => Promise<boolean>;
  suffix?: string;
  // Another figure the check depends on: when it changes, a refusal made
  // against the old one no longer stands.
  against?: number;
}

// Field is one number, stored when the field is left or Enter is pressed.
export function Field(props: FieldProps) {
  const { label, shown, parse, invalid, onCommit, suffix, against } = props;
  const id = useId();
  const [text, setText] = useState(shown);
  const [seen, setSeen] = useState(shown);
  const [bad, setBad] = useState(false);
  // Typed in since it was last stored: what is being typed stays.
  const [dirty, setDirty] = useState(false);
  // Saves of this field still on their way, and whether one just came back.
  const [pending, setPending] = useState(0);
  const [settled, setSettled] = useState(false);
  const [checked, setChecked] = useState(against);
  // The field follows the stored value (a save came back, stored or not, or
  // another browser's copy arrived), but not while someone types in it and
  // not while a save of its own is out: an earlier one coming back must not
  // put its figure over the later one. A save that failed thus leaves the
  // field showing what is stored, not a figure that only looks entered.
  if (shown !== seen || settled) {
    setSeen(shown);
    setSettled(false);
    if (!dirty && pending === 0) {
      setText(shown);
      setBad(false);
    }
  }
  if (against !== checked) {
    setChecked(against);
    if (bad) {
      setBad(false);
      setDirty(false);
      setText(shown);
    }
  }
  const commit = () => {
    const n = parse(text);
    setBad(n === null);
    if (n === null) return;
    setDirty(false);
    // Nothing to store, unless a save is out that this one has to follow.
    if (parse(shown) === n && pending === 0) {
      setText(shown);
      return;
    }
    setPending((k) => k + 1);
    void onCommit(n).then(() => {
      setPending((k) => k - 1);
      setSettled(true);
    });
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
