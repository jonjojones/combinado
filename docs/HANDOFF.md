# Handoff

State at the end of the working session on 2026-12-22. The work is merged into `main` (pull request #1).

**Later the same day** the owner adopted the platform vision (D26-D28), and the product, technical, data and build documents were rewritten for it. No code changed. The next slice is 3.1 in the [implementation guide](IMPLEMENTATION_GUIDE.md).

[AGENTS.md](../AGENTS.md) and [DECISIONS.md](DECISIONS.md) are the authority; read them and the documents they list first. This file records state and grants no approvals. Update or delete it when it goes stale.

## Where things stand

**Stage 1 is done and the core loop of Stage 2 works on every client.**

| Piece | API | Web | iOS | Android |
|---|---|---|---|---|
| App shell and health check (Stage 0) | Done | Done; PWA install untested | Done | Done |
| Email-code sign-in (test adapter only) | Done | Done | Done | Done |
| Create, edit and list drafts (Stage 1) | Done | Done | Done | Done |
| Send with the author's acceptance, share link | Done | Done | Done | Done |
| Invitee: notice, email code, review, accept, decline | Done | Done, works without JavaScript | Through the web link | Through the web link |
| Withdraw, renew link, propose a change (amendment) | Done | Done | Done | Done |
| Block and unblock (invitee), report (anyone involved) | Done | Done | Done | Done |
| Report and "not me" from a forwarded link | Done | Done | n/a (web link) | n/a (web link) |
| Follow-through, evidence, reminders (Stages 3-4) | Not started | Not started | Not started | Not started |

- No email is sent. No email vendor is approved, and a normal build answers "sign-in unavailable".
- Nothing is deployed. CI has not run (GitHub billing).

## How the loop works

1. The creator writes a draft. Only its author sees a draft.
2. "Aceitar e enviar" sends version 1 and records the creator's acceptance in one transaction. The creator gives the other person's email the first time; the server keeps it sealed (AES-GCM) only to send that person a code, plus a masked hint such as `b•••@example.com`.
3. The server returns a share link `WEB_BASE_URL/c/<token>` once. Only a hash of the token is stored. The creator shares it however they like; the app never sends it.
4. Opening the link moves the token into an httpOnly cookie and redirects, so it leaves the address bar. The notice page shows no terms. "Enviar código" sends a code to the invited email; after the code, the invitee sees the offer and can accept (two affirmations) or decline.
5. Both acceptances of the same version make it active. A change is a new version that the other person must accept; the active version stays in force until then.

The native apps open no invitation links: the invitee uses the web, which needs no install. If an invitee later signs in to a native app with the invited email, their agreements appear there, because invitations are linked to any account that proves that email.

## Decisions taken in this session, for the owner to confirm

| Topic | What was built | Why it may need a look |
|---|---|---|
| D2 "no account is needed" | The invitee proves the invited email with a code. That creates the same lightweight email session as sign-in, with no sign-up form, and links the invitation to it. | Technically it is an account record keyed by the email's keyed identifier. If D2 means no account record at all, the invitee flow needs a separate session type. |
| Send includes acceptance | The author accepts the version they send, with the same two affirmations as the invitee. | Matches "nothing binds until both accept the same version". |
| Link lifetime | An invitation lasts as long as its offer (the version's expiry). Renewing revokes the old link. A decline, withdrawal or expiry closes it. | D5's 14-day starting value applies through the offer expiry. |
| Blocks | Keyed by the invited channel (D3), set by the invitee from an agreement. A blocked creator cannot send new invitations to that email; the existing agreement is unchanged. | D12 (block and report operations) is still open. |
| Reports | Reason codes only (spam, abuse, scam, other), no free text, at most 20 a day per agreement. Anyone holding a link can report (D4). Nobody reviews them yet. | Needs an operations owner before real use. |
| "Not me" | Local only: the web clears the invitation cookie and records nothing. | D4. |
| Health card | Shown only when something is wrong, on all clients. | The healthy "Tudo funcionando" card was noise on the home screen. |

## Waiting on the owner

| Item | State |
|---|---|
| Migrate the local `agreements` database | It is on 00001; 00002 to 00004 are pending. Ask before applying them. The test database `agreements_test` is on 00004. |
| Migration rollback | Never run. Do not run it or route around the block, including through CI. |
| GitHub billing | Every run fails with "recent account payments have failed or your spending limit needs to be increased". |
| Email provider | Needs approval and a privacy assessment. Both sign-in and invitations depend on it. |
| Decisions D11-D20 | Open, except the parts of D19 and D20 noted in DECISIONS.md. D11 (beta gate), D12 (block and report operations) and D13 (18+ method) are due now that Stage 2's loop exists. |
| Decisions D29-D36 | Proposed with the platform vision. Each says which slice needs it. |
| Counsel | Schema questions in the research report, the age-assurance method, retention periods (sealed invitee emails, reports, closed invitations), and written sign-off before the score touches real data. |
| Name, domain, Apple Team ID | Needed for native deep links (universal links and app links) and signed builds. |
| Demo video | AGENTS.md asks for one now that the core loop works. Not recorded in this session. |

## Not built yet

- Jobs that blank sealed invitee emails and delete closed invitations after a reviewed retention period. Today only the newest invitation holds the sealed email; renewing moves it and blanks the old row, but nothing erases it after the agreement ends.
- A review queue for reports.
- Account deletion, privacy policy and data disclosures (release gate).
- Native deep links for `/c/` links.
- An invitee flow inside the native apps.

## Run and test

Setup is in the [README](../README.md). To try the whole loop without touching the development database:

    make db db-test-create db-test
    make api-dev DATABASE_URL='postgres://agreements:local-dev-only@127.0.0.1:55432/agreements_test?sslmode=disable'
    make web                                          # in a second terminal

Sign in with any `@example.com` address and the code `246810`. Invite another `@example.com` address and open the link in a private window.

Last results, all on one Mac, 2026-12-22:

| Check | Result |
|---|---|
| `make api-check`, `make db-test` | Pass, including HTTP tests of the whole loop and of authorization on every endpoint |
| `make web-check` | Pass, 28 tests |
| Browser end to end, invitee with JavaScript off | 17 checks pass (throwaway script, not in the repo) |
| `make ios-check` | Pass, 20 unit tests |
| `make ios-live-test` | Pass, 3 live tests (sign-in, health, create and send then see the answer) on an iPhone 18 Pro simulator |
| `make android-check` | Pass, 25 unit tests, lint and minified release |
| `make android-live-test` | Pass, 4 live tests on an API 36 emulator, including create and send then see the answer |
| CI | Has not run |

Not tested: physical devices, dark mode, PWA install, secure cookies over HTTPS, real email delivery, migration rollback.

## Traps

- **Migrations:** change the schema with a new migration rather than editing an applied one or rolling back.
- **`AUTH_KEY`:** agreements need it as well as sign-in, because the agreement digest key and the invitee-email sealing key are derived from it. `make api` without it serves health only and warns. `make api-dev` sets a development key.
- **`make db-test`:** it adds synthetic rows to `agreements_test` and never removes them. Its randomized test takes over a minute; do not mistake that for a hang.
- **`make ios-check`:** its drift check compares generated Swift with the git index. After a contract change, run `make ios-generate` and stage `apps/ios/Sources/Generated` first.
- **iOS simulator:** override the default with `IOS_DESTINATION`, for example `'platform=iOS Simulator,name=iPhone 18 Pro'`.
- **Live UI tests:** iOS forms are lazy, so tests scroll to a row before tapping it. Android tests scroll with `performScrollTo`.
- **Android client:** never use the generated global `accessToken`. Set `accessTokenProvider` per instance, as `Auth.kt` and `Agreements.kt` do. Use only the `WithHttpInfo` calls and never print their results, which can contain tokens, terms and share links.
- **Outages:** a failed session check means "unknown", never "signed out". All three clients follow this.
- **Web Referrer-Policy:** `/c/<token>` keeps `no-referrer`. `same-origin` covers `/`, `/entrar/*`, `/acordos/*` and `/convite*`, which hold no secrets in their URLs because the token moves to a cookie first. Do not widen it to `/c/`.
- **Web redirects:** build absolute redirects from `WEB_BASE_URL`. Next rewrote relative ones to `localhost`, which dropped the cookie set on `127.0.0.1`.
- **Test sign-in adapter:** keep it behind the `devauth` build tag, loopback-only and limited to reserved test domains.
- **Exit codes:** piping a build into `grep` or `tail` hid a failed build once. Check the build's own exit code.
- **Invisible characters:** agent file writes once turned backslash-u escapes into real characters. Run this before committing; it should print nothing:

```sh
python3 -I - <<'EOF'
import subprocess, unicodedata
names = subprocess.check_output(["git", "ls-files", "-z", "-co", "--exclude-standard"]).decode().split(chr(0))
for name in filter(None, names):
    try:
        text = open(name, encoding="utf-8", newline="").read()
    except (OSError, UnicodeDecodeError):
        continue
    for number, line in enumerate(text.split(chr(10)), 1):
        for c in line:
            if c not in (chr(9), chr(13), chr(0x200d)) and unicodedata.category(c) in ("Cf", "Cc", "Zl", "Zp"):
                print(f"{name}:{number} U+{ord(c):04X}")
EOF
```

## Before real people use it

The list is in the [README's Sign-in section](../README.md#sign-in), plus the "Not built yet" list above. The wider gate is at the end of the [implementation guide](IMPLEMENTATION_GUIDE.md#release-readiness-gate).

## Research and privacy

For any new research, put the limits in the first brief (no name in any form, no description of the whole idea, one topic per query) and require an audit of the queries.

## Local machine

- This session used JDK 17 at `/opt/homebrew/opt/openjdk@17` (pass `JAVA_HOME` to the Android targets) and installed XcodeGen with Homebrew.
- The PostgreSQL container is left running; `make db-stop` stops it. The API and web servers started in this session were stopped.
- The Android emulator in use is `campo_api36`.
