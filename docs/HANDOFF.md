# Handoff

State at the end of the working session on 2026-12-16. The last code commit is `99a655f` on `main`.

[AGENTS.md](../AGENTS.md) and [DECISIONS.md](DECISIONS.md) are the authority; read them and the documents they list first. This file records state and grants no approvals. Update or delete it when it goes stale.

## Where things stand

The owner paused work after sign-in was merged. **Stage 1 is in progress.**

| Piece | API | Web | iOS | Android |
|---|---|---|---|---|
| App shell and health check (Stage 0) | Done | Done; PWA install untested | Done | Done |
| Email-code sign-in (test adapter only) | Done | Done | Done, known bug below | Done, known bug below |
| Agreement rules and persistence | Done, no endpoints | n/a | n/a | n/a |
| Create, edit and list drafts | Not started | Not started | Not started | Not started |
| Invite, accept, decline, block, report (Stage 2) | Domain has accept and decline only | Not started | Not started | Not started |

- No email is sent. No email vendor is approved, and a normal build answers "sign-in unavailable".
- Nothing is deployed.
- Stage 0's CI criterion is unmet: GitHub has not started the CI jobs because of account billing.

## Start here

### 1. Fix the Cancel bug in both native apps

Cancelling while a code is being checked still signs the person in. This was found by reading the code and has not been reproduced.

- **Android:** [AuthModel.kt](../apps/android/app/src/main/kotlin/dev/local/agreements/AuthModel.kt). `cancelSignIn()` does not invalidate an `enterCode` in flight. A late `sendCode` result can also set `pending` after a cancel.
- **iOS:** [SignInView.swift](../apps/ios/Sources/App/SignInView.swift) Cancel only sets `showingSignIn = false`, and [AuthModel.swift](../apps/ios/Sources/App/AuthModel.swift) `enter(code:)` carries on. Cover swipe-to-dismiss as well.
- **Expected:** a result arriving after cancel stores nothing, leaves the person signed out and revokes any token it received. Write the failing tests first.

### 2. Finish Stage 1

The acceptance criteria are in the [implementation guide](IMPLEMENTATION_GUIDE.md).

1. Link accounts to participants. `app.participants` is append-only and has no account column, and an invitee gets an account later, so a separate link table is likely simpler (a suggestion, not a decision).
2. Add create, edit and list to [openapi.yaml](../api/openapi.yaml), then the handlers, with participant-level authorization tests. [The store](../services/api/internal/postgres/agreements.go) has `Create`, `View` and `Update`, but no list.
3. Build the draft screens on web, iOS and Android in the same milestone, with copy in [pt-BR.json](../packages/shared/strings/pt-BR.json).

## Waiting on the owner

| Item | State |
|---|---|
| Migrate the local `agreements` database | It is on 00001; 00002 and 00003 are pending. The owner was asked and has not answered, so ask before applying them. |
| Migration rollback | Never run. A safety check blocked the attempt and said a deleting command needs the user. It was left to the owner: do not run it or route around the block, including through CI. |
| GitHub billing | Every run fails with "The job was not started because recent account payments have failed or your spending limit needs to be increased". |
| Email provider | Needs approval and a privacy assessment. A comparison was offered, not requested. |
| Decisions D11-D20 | Open, except the parts of D19 and D20 noted in DECISIONS.md. D11 (beta gate), D12 (block and report operations) and D13 (18+ method) are due by Stage 2. See the [research report](<../reports/Informal agreements app in Brazil.md>). |
| Counsel | The schema questions in the research report, the age-assurance method, retention periods, and written sign-off before the score touches real data. |
| Name | Trademark and domain clearance. Identifiers stay neutral until then (D1). |
| Store setup | Apple Team ID, bundle ID prefix and store accounts, needed before signed device builds. |
| Stray `~/go/go.mod` | The owner's file, left untouched. See Troubleshooting in the [README](../README.md). |

## Run and test

Setup is in the [README](../README.md). To use sign-in without touching the development database, run the API on the test database:

    make db db-test-create db-test
    make api-dev DATABASE_URL='postgres://agreements:local-dev-only@127.0.0.1:55432/agreements_test?sslmode=disable'
    make web                                          # in a second terminal

Sign in with any `@example.com` address and the code `246810`.

Last results, all on one Mac:

| Check | Result on 2026-12-16 |
|---|---|
| `make api-check`, `make db-test` | Pass |
| `make web-check` | Pass, 15 tests |
| Browser end to end, with and without JavaScript | 29 checks pass (throwaway script, not in the repo) |
| `make ios-check`, `make ios-live-test` | Pass on iOS 18.0: 13 unit and 2 live tests |
| iOS Release build for a generic device, unsigned | Succeeds |
| `make android-check`, `make android-live-test` | Pass on an API 36 emulator, including 3 live tests |
| Minified Android release sign-in | Passes, using a throwaway copy that allowed HTTP to the local API |
| CI | Has not run |

Not tested:

- iOS 27.3: the runtime download was stopped at about 56%. Restart it with `xcodebuild -downloadPlatform iOS`.
- The [iOS workflow](../.github/workflows/ios.yml), which expects an iPhone 17 simulator on iOS 27.0.
- Physical devices, dark mode, PWA install and offline use in a browser.
- Secure cookies over HTTPS and real email delivery.
- Migration rollback. The agreement tables' delete and truncate guards were checked through the database catalog only, never by attempting a delete or truncate.

## Traps

- **Migrations:** 00002 and 00003 are applied to the test database. Change the schema with a new migration rather than editing those or rolling back.
- **`make db-test`:** it adds synthetic rows to `agreements_test` and never removes them.
- **`make ios-check`:** its drift check compares generated Swift with the git index. After a contract change, run `make ios-generate` and stage `apps/ios/Sources/Generated` first.
- **iOS simulator:** the default is iPhone 16 Pro. Override it with `IOS_DESTINATION`.
- **Android client:** never use the generated global `accessToken`. Set `accessTokenProvider` per instance, as `Auth.kt` does. Use only the `WithHttpInfo` calls and never print their results, which can contain tokens.
- **Outages:** a failed session check means "unknown", never "signed out". All three clients follow this.
- **Web Referrer-Policy:** server actions fail without JavaScript under `no-referrer`, so only `/` and `/entrar/*` use `same-origin`. Do not allow null origins or widen this to invitation routes, whose URLs hold secrets. Invitation forms will need another approach.
- **Test sign-in adapter:** keep it behind the `devauth` build tag, loopback-only and limited to reserved test domains.
- **Exit codes:** piping a build into `grep` or `tail` hid a failed build once. Check the build's own exit code.
- **Invisible characters:** agent file writes turned backslash-u escapes into real characters, including a text-direction override, and they reached `main` (fixed in `72eede8`). Run this before committing; it should print nothing:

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

## Before sign-in is used with real people

The list is in the [README's Sign-in section](../README.md#sign-in): provider, managed key, per-IP limits, deletion jobs, account deletion and disclosures. The wider gate is at the end of the [implementation guide](IMPLEMENTATION_GUIDE.md#release-readiness-gate).

## Research and privacy

Research agents broke the search privacy brief in both rounds:

- In the first, queries described the product idea and included forms of the provisional name.
- In the second, 10 of 76 queries combined two topics and one named two people unnecessarily.

By the agents' own audits, no owner details or repository text were sent. For any new research, put the limits in the first brief (no name in any form, no description of the whole idea, one topic per query) and require an audit of the queries.

## Demo video

The owner rejected the foundation video (`demos/` is local and git-ignored) as uninformative. They want the real app with fictional data showing its value: at the end of Stage 2 and again after Stage 4, as AGENTS.md describes. A labeled concept video was offered and never requested.

## Local machine

- The API, web server, emulator, iOS download and PostgreSQL container from this session were stopped. The database volume was kept; `make db` starts it again.
- The Android emulator is named `pixel_api36`. It has a throwaway app, `dev.local.agreements.smoke`, left from release testing.
- JDK 21, the Android SDK and Studio, and XcodeGen were installed with the owner's approval, and an Android block was added to `~/.zshrc`.
