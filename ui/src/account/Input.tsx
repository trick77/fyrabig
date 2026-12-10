import { type FormEvent, type ReactNode, useId } from "react";
import { useTranslation } from "react-i18next";
import type { Problem } from "./check";

interface InputProps {
  label: string;
  type: "email" | "password" | "text";
  // What the browser's password manager is told the field is.
  autoComplete: string;
  value: string;
  onChange: (value: string) => void;
  hint?: string;
}

export function Input(props: InputProps) {
  const id = useId();
  return (
    <div className="line">
      <label htmlFor={id}>{props.label}</label>
      <input
        id={id}
        type={props.type}
        autoComplete={props.autoComplete}
        autoCapitalize="none"
        spellCheck={false}
        required
        value={props.value}
        aria-describedby={props.hint ? `${id}-h` : undefined}
        onChange={(e) => props.onChange(e.target.value)}
      />
      {props.hint && (
        <p id={`${id}-h`} className="small">
          {props.hint}
        </p>
      )}
    </div>
  );
}

interface FormProps {
  label: string;
  problem: Problem | null;
  busy: boolean;
  go: string;
  // Deletes something: the button says so by its colour.
  grave?: boolean;
  onSubmit: () => void;
  children: ReactNode;
}

// Form is the fields, what was wrong with the last try, and the one button.
export function Form(props: FormProps) {
  const { t } = useTranslation();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    props.onSubmit();
  };
  return (
    // The checks are ours, in the page's language, not the browser's bubbles.
    <form
      className="form"
      aria-label={props.label}
      noValidate
      onSubmit={submit}
    >
      {props.children}
      {props.problem && (
        <p className="err" role="alert">
          {t(`account.err.${props.problem}`)}
        </p>
      )}
      <button
        type="submit"
        className={props.grave ? "go grave" : "go"}
        disabled={props.busy}
      >
        {props.go}
      </button>
    </form>
  );
}
