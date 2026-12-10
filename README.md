# fyrabig

A self-hosted tool for planning the transition into retirement in Switzerland. It starts with a short conversation
about your situation and keeps a list of the documents the calculations will need. German, French, Italian and
English.

Early stage: the entry conversation and the overview exist, the calculations do not yet.

## Running it

```sh
mkdir data && sudo chown 65532:65532 data
docker compose up -d --build
```

Then open <http://127.0.0.1:8080>. Everything is stored in `./data/app.db`. There is no released image yet, hence
`--build`.

The conversation needs no account; its answers stay in the browser. At its end you create an account with an email
address and a password, and from then on everything is stored on the server, behind the sign-in. No mail is ever
sent: a forgotten password is reset with the recovery code shown once at registration. Without that code there is
no way back into an account.

`compose.yaml` publishes the port on the loopback interface only, and the server speaks plain HTTP. To reach it
from other devices, put a reverse proxy with TLS in front that passes the `Host` header on, name it in
`BACKEND_HOSTS` and set `BACKEND_TRUSTED_PROXIES=1`. `BACKEND_REGISTRATION=closed` stops new accounts once yours exists.

## Development

```sh
cd backend && go run ./cmd/server   # 127.0.0.1:8080, data in backend/data
cd ui && npm install && npm run dev # UI with hot reload, proxies /api
make check                          # the gate
```

`.env.example` lists the variables the server reads.

## License

MIT
