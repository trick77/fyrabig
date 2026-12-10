import type { Forecast } from "./ahv/model";
import type { Deadlines } from "./deadlines/model";
import type { Profile } from "./entry/questions";
import type { Comparison } from "./pension/model";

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

async function send(
  method: string,
  body?: unknown,
  path = "/api/profile",
): Promise<Response> {
  const res = await fetcher(path, {
    method,
    headers: body === undefined ? {} : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 409)
    throw new ConflictError((await res.json()) as Profile);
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

export const api = {
  // An installation without a profile answers an empty one, never a 404.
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
  // What is to do by when, read from the stored profile.
  deadlines: async (): Promise<Deadlines> =>
    (await (
      await send("GET", undefined, "/api/deadlines")
    ).json()) as Deadlines,
};
