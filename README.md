# fyrabig

A self-hosted tool for planning the transition into retirement in Switzerland. It starts with a short conversation
about your situation and keeps a list of the documents the calculations will need. German, French, Italian and
English.

Early stage: the entry conversation and the overview exist, the calculations do not yet.

## Running it

`compose.yaml` runs the released image behind an existing Traefik. It expects of that Traefik:

- an entrypoint `websecure` and the external Docker network `traefik`;
- a certificate it picks itself for the hostname (a default or wildcard one): the router names no certresolver;
- its own redirect from `web` to `websecure`: there is no http router.

Set the hostname in `.env` (`PUBLIC_FQDN=plan.example.com`), then:

```sh
mkdir data && sudo chown 65532:65532 data
docker compose pull && docker compose up -d --remove-orphans
```

Everything is stored in `./data`: `app.db` and `session.key`, which signs the session cookies. Back up both.

The conversation needs no account; its answers stay in the browser. At its end you create an account with an email
address and a password, and from then on everything is stored on the server, behind the sign-in. No mail is ever
sent: a forgotten password is reset with the recovery code shown once at registration. Whoever is signed in gets a
new one on the account page; with neither password nor code there is no way back into an account.

Registration is open to anyone who reaches the host. Once your account exists, `BACKEND_REGISTRATION=closed` in
`.env` stops new ones.

The server speaks plain HTTP and `compose.yaml` publishes no port. Another proxy than Traefik needs that file
edited: a way to reach port 8080 (its own network or a port published on loopback) in place of the `traefik`
network and labels. It has to terminate TLS and pass the `Host` header on; `PUBLIC_FQDN` stays the hostname.

## Development

```sh
cd backend && go run ./cmd/server   # 127.0.0.1:8080, data in backend/data
cd ui && npm install && npm run dev # UI with hot reload, proxies /api
make check                          # the gate
```

The image as it ships, built from the checkout, on <http://localhost:8080>:

```sh
docker compose -f compose.dev.yaml up --build --remove-orphans
```

`.env.example` lists the variables the server reads.

## License

MIT
