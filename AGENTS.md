# fyrabig

Self-hosted planning tool for the transition into retirement in Switzerland. One account = one household. Product name in the UI: fyrabig, as the repo.

## Domain

- **The idea thread this started from is not a source, and neither is memory.** Every figure and rule of pension or tax law in code needs its primary source (fedlex.admin.ch, AHV/IV leaflets, BSV, ESTV) and the year it holds for, next to it. Known wrong in the idea notes: "25 % of the mandatory part must be drawn as a pension" (BVG Art. 37 says the reverse), "3-year lock after opening a 3a account" (the 3 years concern pension fund buy-ins), "the IK statement gives the pension forecast" (that is the separate forecast, Rentenvorausberechnung).
- For people with a pension fund. Someone without one is not the audience: pension fund documents are listed for everyone, on purpose.
- Deterministic calculation; a model may explain, never compute. Variants side by side, no recommendation.
- Married couples and registered partners are planned as one household (joint taxation, AHV cap for couples, survivor cover). Pension assets and their documents belong to one person; home, savings and the tax return to the household.
- The municipality matters for the tax on a lump-sum withdrawal; it is asked in the tax step, not in the entry conversation: it needs the official directory of municipalities, a postcode does not name one.
- Taxes on capital withdrawals: one canton is code (`backend/internal/tax/canton_xx.go`), not a row of a shared table: they differ in how they tax (own tariff, a fraction of the income tariff, the rate of a notional pension, a floor), not only in the figures. A canton not in yet shows the federal tax alone and says so. No official machine-readable source holds all cantonal tariffs: each is read from its tax act.
- Tariffs and multipliers change every year: tariffs are tables by tax year, a later year is worked out with the last one known. `backend/internal/tax/data/*.csv` are written by `cmd/taxdata` from the official downloads named there, never by hand.
- Public repo: invented example data only.

## Product

- Entry conversation first: no menu until it is finished, the checklist of what is needed comes before the first question, progress is always visible, and it resumes where it was left.
- No bot persona and no typing simulation: text appears at once.
- Languages: German (source), French, Italian, English. No dialect. German copy in Swiss spelling (ss, never ß), generic masculine.
- Design "Papier": light, serif headings, green accent. Tokens in `ui/src/index.css`; deliberately not the dark token set of the sibling apps.
- The profile stores codes (`married`, `BE`), never display text: it stays independent of the language.

## Conventions

- Stored names (database file, env vars, tables, localStorage keys) never carry the product's name.
- Whatever `ship/kit` provides comes from kit. stdlib `net/http`, pure-Go SQLite, `CGO_ENABLED=0`.
- Migrations: never edit an applied one, next number, DDL only. Schema: `docs/schema.md`, generated (`SCHEMADOC_UPDATE=1 go test ./... -run TestSchemaDoc` in `backend/`).
- Account: one partner of the household signs in; the other has no access of their own, on purpose. The entry conversation runs without an account, its answers in the browser only; the account is created after the last question and takes them along. Signing in drops a draft left in the browser: the account's profile wins.
- No mail is ever sent: the email is an unverified sign-in name, a forgotten password is reset with the recovery code shown once. So registration cannot hide whether an address has an account; it is only metered.
- Custom sign-in on `kit/auth` (cookie, bcrypt), not Authelia or OIDC: owner's choice. No session table: the account's epoch travels in the cookie, a changed password raises it.
- The session cookie is Secure under every name but loopback: another name without TLS in front cannot sign in. A request under a name outside `BACKEND_HOSTS` is still refused.
- A save carries the revision it was made from and gets 409 when another browser saved in between: a couple uses two devices, and the UI sends the whole document each time.
- `mocks/` holds the approved design mocks, for reference only.
- Gate: `make check`. Dev: `go run ./cmd/server` in `backend/`, `npm run dev` in `ui/`.
- Commit subjects + PR titles: Go style `area: what` (`backend: …`, `ui: …`, `deploy: …`, `repo: …`), gated by ship; release notes list them by area.
- Fresh clone: `make hooks` before the first push (no Makefile: `go run github.com/trick77/ship@master hooks`; check, conform and init install it too); without the pre-push hook a push skips the gate.
