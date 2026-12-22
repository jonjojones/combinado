# Agreements

Everyday agreements between two adults: both accept the same version, and both can confirm what happened.
The public name is undecided, so internal identifiers are neutral ([decision D1](docs/DECISIONS.md)).

Read [AGENTS.md](AGENTS.md) before changing anything.

| Document | Answers |
|---|---|
| [Product](docs/PRODUCT_BRIEF.md) | What we are building, for whom, and what we never say |
| [Technical](docs/ARCHITECTURE.md) | How it works today and how the next parts fit |
| [Data model](docs/DATA_MODEL.md) | Tables that exist and tested SQL for those to come |
| [Build plan](docs/IMPLEMENTATION_GUIDE.md) | What to build next, and when it is done |
| [Decisions](docs/DECISIONS.md) | What the owner has approved, and what is waiting |
| [Handoff](docs/HANDOFF.md) | Where the last session stopped |

## Layout

| Path | Contents |
|---|---|
| `api/openapi.yaml` | Canonical API contract |
| `services/api` | Go API |
| `apps/web` | Web client and installable PWA |
| `apps/ios` | Native SwiftUI app |
| `apps/android` | Native Kotlin / Jetpack Compose app |
| `tools/openapi-swift` | Pinned Swift client generator |
| `packages/api-client` | Generated TypeScript types and client |
| `packages/shared/strings` | The pt-BR copy used by every client |
| `db/migrations` | PostgreSQL migrations (goose) |
| `packages/shared/fixtures` | JSON fixtures that every client must decode |
| `tools/scoring-simulation` | Synthetic evaluation of score design B |

## Run the API

Requires Go 1.27 (fetches 1.27.5 itself) and Docker.

    cp .env.example .env
    make db
    make migrate
    make api
    curl http://127.0.0.1:18080/v1/health

The API writes application logs to stdout and access logs (IP and source port) to stderr.
Store and retain them separately.

Agreements need `AUTH_KEY`: the agreement digest key and the key that seals an invitee's email
are derived from it. Without it the API serves health only and logs a warning. `make api-dev` sets
a development key.

## Sign-in

Sign-in is a code sent to an email address. No email vendor is approved, so nothing sends email yet
and `make api` answers "sign-in unavailable". To try sign-in locally, run this instead:

    make db
    make migrate
    make api-dev

Use any address at a reserved test domain, such as `ana@example.com`, and the code `246810`.
The same works for invitees: invite `bruno@example.com`, open the share link in a private window
and enter `246810`.
This test adapter is compiled only with the `devauth` build tag, listens only on loopback,
refuses real domains and sends or logs nothing.

The server stores a keyed identifier in place of the email, and a hash in place of the session token.
iOS keeps the token in the Keychain, Android encrypts it with a Keystore key, and the web uses an
httpOnly cookie. `make web` allows that cookie over plain HTTP for local use only.

A code proves access to an inbox. It is not identity or age verification.

Before sign-in is used with real people:

- approve an email provider and its privacy assessment;
- create `AUTH_KEY` as a managed, backed-up secret (changing it disconnects accounts from their emails);
- add per-IP rate limits at the hosting edge (the API limits per address and in total);
- add deletion jobs for expired challenges and sessions, with a reviewed retention period;
- ship account deletion, the privacy policy and data disclosures on every client.

## Run web/PWA

Requires Node 24 and pnpm. Start the API first.

    pnpm install
    make web

The service worker stores one offline page and nothing else.

Share links point at `WEB_BASE_URL` (default `http://127.0.0.1:3000`). Set it to the address people
open; redirects are built from it.

## Run iOS

Requires Xcode, an iOS 18+ simulator and XcodeGen (`brew install xcodegen`). Start the API first.

    make ios-project
    open apps/ios/Agreements.xcodeproj

The Xcode project is generated from `apps/ios/project.yml`; edit that file, not the project.
Name, bundle ID, API URL and the web URL used in share links live in `apps/ios/Config`.

## Run Android

Requires JDK 21 and the Android SDK with platform 37.1. Start the API and an emulator first;
the debug app reaches the API at `10.0.2.2:18080`.

    cd apps/android
    ./gradlew :app:installDebug

The Kotlin client is generated from the contract on every build.
Name, application ID, API URLs and the web URLs used in share links live in
`apps/android/gradle.properties`.

## Check

    make android-check
    make android-live-test
    make ios-check
    make ios-live-test
    make api-check
    make db-test-create db-test
    make web-check
    make score-check

The live tests need `make api-dev` running.

`make` alone lists every command.

`make api-check` skips the database tests; `make db-test` runs them. They use a separate
`agreements_test` database, add synthetic rows and never remove any. They cover the store and
the HTTP API, including authorization on every agreement endpoint.

CI runs the API, database and web checks on every push. The iOS and Android workflows are started
by hand, because their minutes add up and paid CI is not approved.

## Troubleshooting

`go mod tidy` fails with "go.mod file not found" if a stray `go.mod` sits in the GOPATH root
(usually `~/go/go.mod`). Move that file away, or run with another `GOPATH`.
