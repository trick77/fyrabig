# fyrabig

A self-hosted tool for planning the transition into retirement in Switzerland. It starts with a short conversation
about your situation and keeps a list of the documents the calculations will need. German, French, Italian and
English.

Early stage: the entry conversation and the overview exist, the calculations do not yet.

## Running it

`compose.yaml` runs the released image behind an existing Traefik: entrypoint `websecure` with TLS, external network
`traefik`. Set the hostname in `.env` (`PUBLIC_FQDN=plan.example.com`), then:

```sh
mkdir data && sudo chown 65532:65532 data
docker compose pull && docker compose up -d --remove-orphans
```

Everything is stored in `./data`: `app.db` and `session.key`, which signs the session cookies. Back up both.

The conversation needs no account; its answers stay in the browser. At its end you create an account with an email
address and a password, and from then on everything is stored on the server, behind the sign-in. No mail is ever
sent: a forgotten password is reset with the recovery code shown once at registration. Without that code there is
no way back into an account.

Registration is open to anyone who reaches the host. Once your account exists, `BACKEND_REGISTRATION=closed` in
`.env` stops new ones.

The server speaks plain HTTP and publishes no port. Behind another proxy than Traefik: terminate TLS there, pass
the `Host` header on, name the host in `BACKEND_HOSTS` and set `BACKEND_TRUSTED_PROXIES=1`.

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
