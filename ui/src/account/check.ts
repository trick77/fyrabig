import { useState } from "react";
import { ApiError } from "../api";

// What can be wrong with a form of this folder, as a key of the catalog's
// account.err texts.
export type Problem =
  | "email"
  | "short"
  | "long"
  | "mismatch"
  | "invalid"
  | "taken"
  | "draft"
  | "credentials"
  | "code"
  | "wrong"
  | "throttled"
  | "closed"
  | "failed";

// The server's rule (backend/internal/account): ten characters or more, and
// no more than the 72 bytes bcrypt reads.
const MIN_PASSWORD = 10;
const MAX_PASSWORD_BYTES = 72;

// emailProblem is a first look only; what counts as an address is the
// server's to say.
export function emailProblem(email: string): Problem | null {
  return /^\S+@\S+\.\S+$/.test(email.trim()) ? null : "email";
}

export function passwordProblem(
  password: string,
  repeat: string,
): Problem | null {
  if ([...password].length < MIN_PASSWORD) return "short";
  if (new TextEncoder().encode(password).length > MAX_PASSWORD_BYTES)
    return "long";
  return password === repeat ? null : "mismatch";
}

// problemOf reads a refusal; denied is what a 401 or 403 means for the form
// that asked.
function problemOf(err: unknown, denied: Problem): Problem {
  if (!(err instanceof ApiError)) return "failed";
  switch (err.status) {
    case 400:
      return "invalid";
    case 401:
    case 403:
      return denied;
    case 409:
      return "taken";
    case 422:
      // Email and password were fine; what the browser kept of the
      // conversation was not.
      return "draft";
    case 429:
      return "throttled";
    default:
      return "failed";
  }
}

interface Attempt {
  busy: boolean;
  problem: Problem | null;
  // run sends the form unless check found something; true when it went
  // through.
  run: (check: Problem | null, action: () => Promise<void>) => Promise<boolean>;
}

// useAttempt is one form's sending: one request at a time, and what went
// wrong with the last.
export function useAttempt(denied: Problem): Attempt {
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<Problem | null>(null);
  const run = async (check: Problem | null, action: () => Promise<void>) => {
    if (busy) return false;
    setProblem(check);
    if (check) return false;
    setBusy(true);
    try {
      await action();
      return true;
    } catch (err) {
      setProblem(problemOf(err, denied));
      return false;
    } finally {
      setBusy(false);
    }
  };
  return { busy, problem, run };
}
