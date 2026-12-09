import { setFetcher } from "../api";
import { type Profile, EMPTY } from "../einstieg/questions";

// A stand-in for the profile API: one document in memory, as the server
// keeps one row.
export interface FakeServer {
  profile: Profile;
  // Every document a PUT carried, in order.
  saved: Profile[];
  // Answer the next requests with this status instead; 0 answers normally.
  fail: number;
}

export function fakeServer(start: Profile = EMPTY): FakeServer {
  const server: FakeServer = { profile: start, saved: [], fail: 0 };
  setFetcher(async (_url, init) => {
    if (server.fail) {
      return new Response(JSON.stringify({ error: "nope" }), {
        status: server.fail,
      });
    }
    switch (init?.method) {
      case "PUT":
        server.profile = JSON.parse(init.body as string) as Profile;
        server.saved.push(server.profile);
        return Response.json(server.profile);
      case "DELETE":
        server.profile = EMPTY;
        return new Response(null, { status: 204 });
      default:
        return Response.json(server.profile);
    }
  });
  return server;
}

// A couple with every question answered.
export const COUPLE: Profile = {
  language: "de",
  started: true,
  completed: true,
  answers: {
    name: "Jan",
    birth: "1968-03-12",
    household: "married",
    partnerName: "Maria",
    partnerBirth: "1970-07-01",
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
