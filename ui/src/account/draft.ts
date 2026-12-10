import { type Profile, EMPTY } from "../entry/questions";

// Until there is an account, the conversation's answers live here: the
// server learns nothing of someone who never registers.
const STORAGE_KEY = "draft";

// loadDraft is the conversation as this browser left it, the empty profile
// when there is none or it cannot be read.
export function loadDraft(): Profile {
  try {
    const stored = JSON.parse(
      localStorage.getItem(STORAGE_KEY) ?? "null",
    ) as Partial<Profile> | null;
    if (
      stored &&
      typeof stored === "object" &&
      stored.answers &&
      typeof stored.answers === "object"
    ) {
      // Never saved by a server: whatever was stored, the revision is none.
      return { ...EMPTY, ...stored, revision: 0 };
    }
  } catch {
    // No storage, or not what was written: the conversation starts anew.
  }
  return EMPTY;
}

export function storeDraft(p: Profile): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(p));
  } catch {
    // The answers still stand on this page, until it is closed.
  }
}

// Written when this tab signs in or out. The cookie is the browser's, what a
// tab shows is its own: another tab still showing the account from before
// would save that account's profile into the one signed in now.
export const SESSION_SIGNAL = "session-changed";

// announceSession tells the browser's other tabs to ask who is signed in.
export function announceSession(): void {
  try {
    localStorage.setItem(SESSION_SIGNAL, String(Date.now()));
  } catch {
    // Without storage there is nothing the tabs share but the cookie.
  }
}

export function clearDraft(): void {
  try {
    localStorage.removeItem(STORAGE_KEY);
  } catch {
    // Nothing was stored then.
  }
}
