import type { Forecast } from "./ahv/model";
import type { Deadlines } from "./deadlines/model";
import type { Profile } from "./entry/questions";
import type { Comparison } from "./pension/model";
import type { Directory, Taxes } from "./taxes/model";

// Replaceable, so tests answer the API without a server.
type Fetcher = (input: string, init?: RequestInit) => Promise<Response>;
let fetcher: Fetcher = (input, init) => fetch(input, init);
export function setFetcher(f: Fetcher): void {
  fetcher = f;
}

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
  // The server looked at the request and said no: sending it again changes
  // nothing. Anything else (no answer, a 5xx) may pass on a second try.
  get refused(): boolean {
    return this.status >= 400 && this.status < 500;
  }
}

// ConflictError is a save made from an older copy: another browser saved in
// between. It carries what the server holds now.
export class ConflictError extends Error {
  stored: Profile;
  constructor(stored: Profile) {
    super("profile changed elsewhere");
    this.stored = stored;
  }
}

// Who the browser is signed in as, and whether someone without an account
// may open one here.
export interface Session {
  signedIn: boolean;
  email?: string;
  registration: boolean;
}

// Called when the server no longer knows the session a request came with:
// it ran out, or the password was changed on another device.
let signedOut: () => void = () => {};
export function onSignedOut(f: () => void): void {
  signedOut = f;
}

const PROFILE = "/api/profile";

async function send(
  method: string,
  body?: unknown,
  path = PROFILE,
  // A 401 here answers the credentials sent, not a session.
  attempt = false,
): Promise<Response> {
  const res = await fetcher(path, {
    method,
    headers: body === undefined ? {} : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 409 && path === PROFILE)
    throw new ConflictError((await res.json()) as Profile);
  if (res.status === 401 && !attempt) signedOut();
  if (!res.ok) {
    let message = res.statusText;
    try {
      message = ((await res.json()) as { error?: string }).error ?? message;
    } catch {
      // Not JSON (a proxy's page): the status line says what there is to say.
    }
    throw new ApiError(res.status, message);
  }
  return res;
}

const SESSION = "/api/session";
const ACCOUNT = "/api/account";

export const api = {
  session: async (): Promise<Session> =>
    (await (await send("GET", undefined, SESSION)).json()) as Session,
  signIn: async (email: string, password: string): Promise<Session> =>
    (await (
      await send("POST", { email, password }, SESSION, true)
    ).json()) as Session,
  signOut: async (): Promise<void> => {
    await send("DELETE", undefined, SESSION);
  },
  // Ends the account's sessions in every browser, this one's too.
  signOutEverywhere: async (): Promise<void> => {
    await send("DELETE", undefined, "/api/sessions");
  },
  // Opens the account with what the conversation gathered in this browser;
  // the answer is the recovery code, shown this once.
  register: async (
    email: string,
    password: string,
    profile: Profile,
  ): Promise<string> =>
    (
      (await (
        await send("POST", { email, password, profile }, ACCOUNT)
      ).json()) as { recovery: string }
    ).recovery,
  // A new password for the recovery code; the answer is the next code.
  recover: async (
    email: string,
    code: string,
    password: string,
  ): Promise<string> =>
    (
      (await (
        await send(
          "POST",
          { email, code, password },
          `${ACCOUNT}/recover`,
          true,
        )
      ).json()) as { recovery: string }
    ).recovery,
  changePassword: async (current: string, password: string): Promise<void> => {
    await send("POST", { current, password }, `${ACCOUNT}/password`);
  },
  // A new recovery code for the password; the one before it is spent.
  newCode: async (password: string): Promise<string> =>
    (
      (await (await send("POST", { password }, `${ACCOUNT}/code`)).json()) as {
        recovery: string;
      }
    ).recovery,
  deleteAccount: async (password: string): Promise<void> => {
    await send("DELETE", { password }, ACCOUNT);
  },
  // An account without a profile answers an empty one, never a 404.
  profile: async (): Promise<Profile> =>
    (await (await send("GET")).json()) as Profile,
  // The whole document each time, with the revision it was made from; the
  // answer is what the server stored, at its new revision.
  save: async (p: Profile): Promise<Profile> =>
    (await (await send("PUT", p)).json()) as Profile,
  // Starts over; the answer is the empty profile, its revision counted on.
  reset: async (): Promise<Profile> =>
    (await (await send("DELETE")).json()) as Profile,
  // Pension or capital, worked out by the server from the stored profile.
  comparison: async (): Promise<Comparison> =>
    (await (await send("GET", undefined, "/api/pension")).json()) as Comparison,
  // The AHV pensions drawn earlier or later, worked out the same way.
  forecast: async (): Promise<Forecast> =>
    (await (await send("GET", undefined, "/api/ahv")).json()) as Forecast,
  // The tax on the capital withdrawals, in the household's years and at once.
  taxes: async (): Promise<Taxes> =>
    (await (await send("GET", undefined, "/api/taxes")).json()) as Taxes,
  // The official directory's municipalities of one canton.
  municipalities: async (canton: string): Promise<Directory> =>
    (await (
      await send(
        "GET",
        undefined,
        `/api/municipalities?canton=${encodeURIComponent(canton)}`,
      )
    ).json()) as Directory,
  // What is to do by when, read from the stored profile.
  deadlines: async (): Promise<Deadlines> =>
    (await (
      await send("GET", undefined, "/api/deadlines")
    ).json()) as Deadlines,
};
