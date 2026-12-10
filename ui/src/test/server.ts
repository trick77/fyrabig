import type { Forecast } from "../ahv/model";
import { setFetcher } from "../api";
import type { Deadlines } from "../deadlines/model";
import { type Profile, EMPTY } from "../entry/questions";
import type { Comparison } from "../pension/model";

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
}

export function fakeServer(start: Profile = EMPTY): FakeServer {
  const server: FakeServer = {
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
  };
  const failed = (status: number) =>
    new Response(JSON.stringify({ error: "nope" }), { status });
  setFetcher(async (url, init) => {
    if (server.fail) return failed(server.fail);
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
