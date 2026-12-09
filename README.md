# fyrabeplan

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

There is no sign-in yet. `compose.yaml` publishes the port on the loopback interface only; keep it that way. The
server answers only when called as `localhost` or a loopback address, plus the names in `BACKEND_HOSTS`.

## Development

```sh
cd backend && go run ./cmd/server   # 127.0.0.1:8080, data in backend/data
cd ui && npm install && npm run dev # UI with hot reload, proxies /api
make check                          # the gate
```

`.env.example` lists the variables the server reads.

## License

MIT
