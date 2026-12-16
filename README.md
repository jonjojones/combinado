# Agreements

Everyday agreements between two adults: both accept the same version, and both can confirm what happened.
The public name is undecided, so internal identifiers are neutral ([decision D1](docs/DECISIONS.md)).

Read [AGENTS.md](AGENTS.md) before changing anything.

## Layout

| Path | Contents |
|---|---|
| `api/openapi.yaml` | Canonical API contract |
| `services/api` | Go API |
| `apps/web` | Web client and installable PWA |
| `packages/api-client` | Generated TypeScript types and client |
| `packages/shared/strings` | The pt-BR copy used by every client |
| `db/migrations` | PostgreSQL migrations (goose) |
| `packages/shared/fixtures` | JSON fixtures that every client must decode |
| `tools/scoring-simulation` | Synthetic evaluation of score design B |

The native clients are the remaining slices of Stage 0.

## Run the API

Requires Go 1.27 (fetches 1.27.5 itself) and Docker.

    cp .env.example .env
    make db
    make migrate
    make api
    curl http://127.0.0.1:18080/v1/health

The API writes application logs to stdout and access logs (IP and source port) to stderr.
Store and retain them separately.

## Run web/PWA

Requires Node 24 and pnpm. Start the API first.

    pnpm install
    make web

The service worker stores one offline page and nothing else.

## Check

    make api-check
    make web-check
    make score-check

`make` alone lists every command.

## Troubleshooting

`go mod tidy` fails with "go.mod file not found" if a stray `go.mod` sits in the GOPATH root
(usually `~/go/go.mod`). Move that file away, or run with another `GOPATH`.
