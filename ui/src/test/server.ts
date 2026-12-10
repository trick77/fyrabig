import type { Forecast } from "../ahv/model";
import { setFetcher } from "../api";
import type { Deadlines } from "../deadlines/model";
import { type Profile, EMPTY } from "../entry/questions";
import type { Comparison } from "../pension/model";
import type { Municipality, Taxes } from "../taxes/model";

// A stand-in for the profile API: one document in memory, as the server
// keeps one row, with the same revision check.
export interface FakeServer {
  profile: Profile;
  // Every document a PUT carried, in order, refused ones included.
  saved: Profile[];
  // Answer the next requests with this status instead; 0 answers normally.
  fail: number;
  // When set, a PUT or DELETE waits for it before it is answered; a number
  // it resolves to is the status that one request fails with.
  hold: Promise<number | void> | null;
  // Store a PUT, then lose its response.
  lose: boolean;
  // What GET /api/pension answers, stamped with the profile's revision;
  // the fake works nothing out.
  comparison: Omit<Comparison, "revision">;
  // How often it was asked for.
  compared: number;
  // Fail that request alone, while saves go through.
  failCompare: boolean;
  // The same for GET /api/ahv.
  forecast: Omit<Forecast, "revision" | "year" | "maximum">;
  forecasted: number;
  failForecast: boolean;
  // And for GET /api/deadlines.
  deadlines: Omit<Deadlines, "revision" | "today">;
  failDeadlines: boolean;
  // And for GET /api/taxes.
  taxes: Omit<Taxes, "revision">;
  failTaxes: boolean;
  // What GET /api/municipalities answers for each canton; false fails it.
  municipalities: Record<string, Municipality[]> | false;
  // How often they were asked for.
  listed: number;
  // The one account it knows, null for none, and whether this browser holds
  // its session: without it everything but the sign-in answers 401.
  account: { email: string; password: string; code: string } | null;
  signedIn: boolean;
  // Whether the account's sessions were ended in every browser.
  everywhere: boolean;
  // Whether someone without an account may open one.
  registration: boolean;
  // Answer the tries at a password or code with 429.
  throttled: boolean;
  // False for a browser that drops the session cookie (a Secure one over
  // plain HTTP): the sign-in is accepted and the next request has no session.
  keeps: boolean;
}

// The account a signed-in test is signed in as.
export const JAN = {
  email: "jan@example.com",
  password: "correct horse",
  code: "7K2QD-0A1BC-9XYZ8-MN4PQ",
};
// The recovery code the stand-in hands out next.
export const NEXT_CODE = "5T3RS-6W7VH-2J8GF-1E0DC";

// fakeServer answers as the server does for a browser signed in as JAN;
// guest starts it without an account and without a session.
export function fakeServer(start: Profile = EMPTY, guest = false): FakeServer {
  const json = (init?: RequestInit) =>
    JSON.parse(init?.body as string) as Record<string, string>;
  const server: FakeServer = {
    account: guest ? null : { ...JAN },
    signedIn: !guest,
    everywhere: false,
    registration: true,
    throttled: false,
    keeps: true,
    profile: start,
    saved: [],
    fail: 0,
    hold: null,
    lose: false,
    comparison: {},
    compared: 0,
    failCompare: false,
    forecast: {},
    forecasted: 0,
    failForecast: false,
    deadlines: {},
    failDeadlines: false,
    taxes: {
      cantonal: false,
      municipal: false,
      church: false,
      editions: { federal: 2027 },
    },
    failTaxes: false,
    municipalities: {},
    listed: 0,
  };
  const failed = (status: number) =>
    new Response(JSON.stringify({ error: "nope" }), { status });
  setFetcher(async (url, init) => {
    if (server.fail) return failed(server.fail);
    const method = init?.method ?? "GET";
    const none = () => new Response(null, { status: 204 });
    const acc = server.account;
    if (url === "/api/session") {
      if (method === "DELETE") {
        server.signedIn = false;
        return none();
      }
      if (method === "POST") {
        if (server.throttled) return failed(429);
        const sent = json(init);
        if (acc?.email !== sent.email || acc.password !== sent.password)
          return failed(401);
        server.signedIn = server.keeps;
      }
      return Response.json({
        signedIn: server.signedIn,
        email: server.signedIn ? acc?.email : undefined,
        registration: server.registration,
      });
    }
    if (url === "/api/account" && method === "POST") {
      if (!server.registration) return failed(403);
      const sent = JSON.parse(init?.body as string) as {
        email: string;
        password: string;
        profile: Profile;
      };
      if (acc?.email === sent.email) return failed(409);
      server.account = {
        email: sent.email,
        password: sent.password,
        code: NEXT_CODE,
      };
      server.profile = { ...sent.profile, revision: 1 };
      server.signedIn = server.keeps;
      return Response.json({ recovery: NEXT_CODE }, { status: 201 });
    }
    if (url === "/api/account/recover") {
      if (server.throttled) return failed(429);
      const sent = json(init);
      if (acc?.email !== sent.email || acc.code !== sent.code)
        return failed(401);
      server.account = { ...acc, password: sent.password, code: NEXT_CODE };
      server.signedIn = server.keeps;
      return Response.json({ recovery: NEXT_CODE });
    }
    if (!server.signedIn || !acc) return failed(401);
    if (url === "/api/sessions") {
      server.signedIn = false;
      server.everywhere = true;
      return none();
    }
    if (url === "/api/account/code") {
      if (acc.password !== json(init).password) return failed(403);
      acc.code = NEXT_CODE;
      return Response.json({ recovery: NEXT_CODE });
    }
    if (url === "/api/account/password") {
      const sent = json(init);
      if (acc.password !== sent.current) return failed(403);
      acc.password = sent.password;
      return none();
    }
    if (url === "/api/account") {
      if (acc.password !== json(init).password) return failed(403);
      server.account = null;
      server.signedIn = false;
      server.profile = EMPTY;
      return none();
    }
    if (url === "/api/pension") {
      server.compared++;
      if (server.failCompare) return failed(500);
      return Response.json({
        revision: server.profile.revision,
        ...server.comparison,
      });
    }
    if (url === "/api/ahv") {
      server.forecasted++;
      if (server.failForecast) return failed(500);
      return Response.json({
        revision: server.profile.revision,
        year: 2026,
        maximum: 2520,
        ...server.forecast,
      });
    }
    if (url === "/api/deadlines") {
      if (server.failDeadlines) return failed(500);
      return Response.json({
        revision: server.profile.revision,
        today: "2026-12",
        ...server.deadlines,
      });
    }
    if (url === "/api/taxes") {
      if (server.failTaxes) return failed(500);
      return Response.json({
        revision: server.profile.revision,
        ...server.taxes,
      });
    }
    if (url.startsWith("/api/municipalities?canton=")) {
      server.listed++;
      if (!server.municipalities) return failed(500);
      return Response.json({
        asOf: "2026-01-01",
        municipalities: server.municipalities[url.split("=")[1]] ?? [],
      });
    }
    switch (init?.method) {
      case "PUT": {
        const sent = JSON.parse(init.body as string) as Profile;
        server.saved.push(sent);
        const status = server.hold && (await server.hold);
        if (status) return failed(status);
        if (sent.revision !== server.profile.revision) {
          return Response.json(server.profile, { status: 409 });
        }
        server.profile = { ...sent, revision: sent.revision + 1 };
        if (server.lose) return failed(502);
        return Response.json(server.profile);
      }
      case "DELETE":
        if (server.hold) await server.hold;
        // The count goes on, as the server's does.
        server.profile = { ...EMPTY, revision: server.profile.revision + 1 };
        return Response.json(server.profile);
      default:
        return Response.json(server.profile);
    }
  });
  return server;
}

// A couple with every question answered.
export const COUPLE: Profile = {
  revision: 7,
  language: "de",
  started: true,
  completed: true,
  answers: {
    name: "Jan",
    birth: "1968-03-12",
    sex: "male",
    household: "married",
    partnerName: "Maria",
    partnerBirth: "1970-07-01",
    partnerSex: "female",
    canton: "BE",
    work: "employed",
    pensum: "100",
    work2: "self_employed",
    pensum2: "50-70",
    when: "regular",
    when2: "unknown",
    inventory: { me: ["pk", "3a"], partner: ["life"], shared: ["home"] },
    docs: { me: ["pk_statement"], partner: [], shared: ["tax_return"] },
    concerns: ["form"],
  },
};
