import type { Profile } from "./einstieg/questions";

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
}

async function send(method: string, body?: unknown): Promise<Response> {
  const res = await fetcher("/api/profile", {
    method,
    headers: body === undefined ? {} : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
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
  // The whole document each time; the answer is what the server stored.
  save: async (p: Profile): Promise<Profile> =>
    (await (await send("PUT", p)).json()) as Profile,
  reset: async (): Promise<void> => {
    await send("DELETE");
  },
};
