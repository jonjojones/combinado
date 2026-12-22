# Implementation guide

What to build, in what order, and how to know a slice is done.
Read [AGENTS.md](../AGENTS.md) first. This guide does not authorize paid services, vendors or deployment.

## Start here

**The next slice is 3.1.** It needs no owner decision and no vendor.

```text
Read AGENTS.md and every document it lists, then docs/HANDOFF.md.
Build slice 3.1 from docs/IMPLEMENTATION_GUIDE.md and nothing else.
First show me: the files you will change, the contract changes, the tests you will add,
and anything in the docs that the code contradicts. Wait for my go-ahead.
Then build it on the API, web, iOS and Android, run the checks, and commit to a branch.
Report each command you ran and its result. Say plainly what you could not test.
```

For any other slice, change the number. If a slice lists an owner decision that is not approved in [DECISIONS.md](DECISIONS.md), stop and ask.

## Rules for every slice

1. One slice, one branch, one pull request.
2. Order: contract, domain rule and its tests, migration and store, handler and authorization test, web, iOS, Android.
3. All four clients, unless the slice says "API only".
4. New features sit behind a server flag that is off by default ([ARCHITECTURE.md, section 4](ARCHITECTURE.md#4-target-modules)).
5. Copy goes in `packages/shared/strings/pt-BR.json`, then `Copy.swift` and `Copy.kt`.
6. Every new endpoint has a test in which a stranger with a valid ID gets `not_found`.
7. Never edit an applied migration. Never run a migration rollback. Ask before migrating the owner's local `agreements` database.
8. Update [HANDOFF.md](HANDOFF.md) when the state changes.

A slice is done when its acceptance tests pass on the real API and clients, not on mocks or screenshots.

| Area | Command |
|---|---|
| API and rules | `make api-check` |
| Store and HTTP tests | `make db db-test-create db-test` |
| Web | `make web-check` |
| iOS | `make ios-check`, then `make ios-live-test` with `make api-dev` running |
| Android | `make android-check`, then `make android-live-test` with `make api-dev` running |
| Score | `make score-check` |

## Order

```text
Stages 0-2 (done) -> 3 -> beta -> 4 -> 7 -> 8A -> 8B -> 9 -> 10 -> 11
                                      5 and 6 are optional and separate
```

| Stage | Specification phase | Opens to real people after |
|---|---|---|
| 3 Account lifecycle | 0 and 1 | Email vendor, hosting, privacy documents |
| 4 Follow-through | 1 | Stage 3 beta |
| 7 Combinado ID | 1 | Beta response gate (D34) |
| 8A Items and lending | 1 | Stage 7 |
| 8B Transfers | 2 | Stages 4 and 8A |
| 9 History | 2 | Written legal opinion |
| 10 Credentials | 2 | Name and domain cleared, verifier test |
| 11 Connect | 3 | A signed partner |

## Stages 0-2: done

The core loop works on every client: draft, send, invite, accept, decline, withdraw, change, block, report. [HANDOFF.md](HANDOFF.md) has the detail. Leftovers moved to Stage 3: invitation caps, a readable copy, native invitation links and report review.

## Stage 3: ready for a first beta

| Slice | Build | Done when | Needs |
|---|---|---|---|
| **3.1 Safer invitations** | Caps per creator and per creator-and-email. Reserved names for banks, public bodies, police, courts and the product. Proposed starting values: 20 invitations a day per account, 3 a day to one email | The caps hold when requests run in parallel and after cancelling and recreating. `Banco do Brasil`, `B4nco do Brasil` and accented forms are refused; `Bruno Banks` is not. The limit appears before the form is filled in | Nothing |
| **3.2 Key ring** (API only) | `AUTH_KEYS` with several keys. Write with the newest, read with any. Move a channel to the newest key at the next sign-in | After adding a key, old accounts sign in, old invitations open, blocks still hold and old digests verify | Nothing |
| **3.3 Jobs** (API only) | `app.outbox`, `cmd/worker`, retries, dead letters. Jobs: expire offers, delete old codes and sessions, blank sealed emails, delete closed invitations | Two workers never run one job twice. A crash in the middle is retried. The outbox holds no personal data | Retention periods; use test values until set |
| **3.4 Report review** (API only) | `cmd/review`: list, read, restrict content, suspend, close with an outcome. Every action records an operator | A restriction hides the text on all clients and keeps the history true. A suspended account cannot send | D12: a named person |
| **3.5 Copy and export** | Paged list. Export one agreement and everything about me, as JSON and a printable page. Mark unaccepted versions "NÃO ACEITO" | Both people get the same content. The export says what it does not prove. A stranger gets `not_found`. More than 200 agreements work. The digest is checked and a mismatch is reported | Nothing |
| **3.6 Close account** | Preview, fresh check, close. A web page for people without the app. Fresh-check rule for later stages | The preview matches what happens. The other person keeps the agreement. A closed account cannot be invited again through an old agreement. The same email later starts a new, empty account | Counsel on what is kept |
| **3.7 Email** | A real provider behind `account.Provider` | Codes arrive within 2 minutes in 95% of tries. No address or code in any log. An outage says "unavailable" and never "signed in" | Vendor and privacy assessment |
| **3.8 Invitation links in the apps** | Universal links and App Links for `/c/`, with the web as fallback. Unknown enum values no longer break the apps | Works on a physical iPhone and a low-end Android, signed in, signed out and as the wrong person | Name, domain, Apple team |
| **3.9 Weaker database role** (API only) | Separate roles for migrating and for running | The API's role cannot disable a trigger, alter a table or truncate | D36 |
| **3.10 Privacy pages and hosting** | Policy, data inventory, store forms, decision record for hosting, restore test | One inventory matches the policy and both store forms. A restore has been done | Hosting, counsel |

**Beta gate:** on 200 consented invitations, at least 65% are answered within 72 hours and 35% are accepted by both. If not, fix the invitation before adding anything.

## Stage 4: follow-through

Design: [ARCHITECTURE.md, section 5](ARCHITECTURE.md#5-agreements-items-marks-completion-stage-4).

| Slice | Build | Done when | Needs |
|---|---|---|---|
| **4.1 Items** | Items in the terms, digest format 2, the picker "O que vamos combinar?" | Old agreements still verify with format 1. A change shows items added, removed and edited. A confirmed item cannot be edited away | D33 |
| **4.2 Marks** | Report, confirm, contest, retract | Every row of the marks table is tested in the domain and refused by the database. Two answers at once leave one result | Nothing |
| **4.3 Complete and cancel** | Both endings, new states, list filters | Silence never completes. An open change proposal blocks both. All three clients show the new states | D35 |
| **4.4 Reminders** | Opt-in, fixed text, quiet hours | No reminder after a report, contest, ending, block or closed account. No amount or name on the lock screen. A retry sends one | Email or push vendor |
| **4.5 Evidence** | Upload, scan, view, remove | A stranger cannot fetch a file, even with its address. Location data is removed. Deleting removes the object | D15, storage vendor |
| **4.6 Demo video** | As AGENTS.md describes | It shows only what is built | Nothing |

## Stage 7: Combinado ID

Design: [ARCHITECTURE.md, section 6](ARCHITECTURE.md#6-combinado-id-stage-7).

| Slice | Build | Done when | Needs |
|---|---|---|---|
| **7.1 Profile** | Name, handle, private by default | A released handle is never given out again. Reserved names are refused. A new profile is visible to nobody | D31 |
| **7.2 Share link and QR** | Choose what to show, for how long, and turn it off | A turned-off link fails on the next request. The page shows only the chosen items, is not indexed, and never reveals the email, other people or the person's items | Nothing |
| **7.3 "Mostrar agora"** | A two-minute link after a fresh check | A screenshot stops working after two minutes | Nothing |
| **7.4 Document check** | Adapter, webhook, expiry | A repeated or forged webhook changes nothing. An outage never shows "conferido". Only the result is stored. Invitees are never asked for it | D30, vendor, counsel, impact report |

## Stage 8: Combinado Assets

Design: [ARCHITECTURE.md, section 7](ARCHITECTURE.md#7-combinado-assets-stage-8). Stage 8A is slices 8.1 and 8.2. Stage 8B is 8.3 and 8.4.

| Slice | Build | Done when | Needs |
|---|---|---|---|
| **8.1 My items** | Add, edit, archive | Nobody else can see an item. The full serial is not in the database, logs or export | D32 |
| **8.2 Lend** | Link a return item to an asset | It shows as lent until the return is confirmed, and cannot be sold meanwhile | Stage 4 |
| **8.3 Transfer** | Sale agreement that moves the item on completion | Two sales of one item: one wins. A repeated confirmation moves it once. The buyer sees none of the seller's notes or files. Cancelling frees it | Stage 4 |
| **8.4 Serial match** (API only) | Review signal and freeze | A match shows nothing to either person. A frozen item cannot move | D12 |

## Stage 9: factual history

Design: [ARCHITECTURE.md, section 8](ARCHITECTURE.md#8-combinado-score-factual-history-stage-9). Build on synthetic data only.

| Slice | Build | Done when | Needs |
|---|---|---|---|
| **9.1 Method** (API only) | `history/1` as a pure function | Test vectors A-G pass. Adding any contest, decline, block, report or payment changes nothing, over random histories. Same input, same output | D29 |
| **9.2 See and turn on** | Private view, explanation, turn on, turn off, ask for a correction | Nothing from before turning on is counted. Turning off deletes the snapshot | Legal gate for real data |
| **9.3 Share** | History scopes on share links | A new person shows "Novo por aqui". Percentages and rankings do not exist | Legal gate |

## Stage 10: credentials

Design: [ARCHITECTURE.md, section 9](ARCHITECTURE.md#9-credentials-stage-10).

| Slice | Build | Done when | Needs |
|---|---|---|---|
| **10.1 Format test** (API only) | Issue one test credential and check it with software we did not write | An independent verifier accepts a good one and refuses changed, expired and revoked ones | D1 cleared before any real one |
| **10.2 Issue and revoke** | From confirmed records, after a fresh check | A credential holds no name of the other person, no terms and no account ID. Closing the account revokes it | Key service |
| **10.3 Verification page** | `/verificar` | It says what the credential does and does not prove. It does not record who checked whom | Nothing |

## Stage 11: Combinado Connect

Do not start without a signed partner that has said in writing what the integration replaces. Then: partner registration, consent screen, login, revocation, and a security review by someone outside the project.

## Stage 5: AI drafting (optional)

- Off until a privacy assessment, a vendor, a disclosure and the child-safety law review (D18) are approved.
- Text in, a structured draft out, with missing and unclear parts listed. It never fills a gap by guessing.
- A person confirms each term. AI cannot send, accept or change an agreement.
- Amounts and dates are checked by ordinary code.
- Pasted text is data. Tests include text that tries to give the model instructions.
- Record the provider, model and prompt version, not the raw prompt.
- Writing a draft by hand works when AI is down.

## Stage 6: design B (optional)

- As in [SCORING.md](SCORING.md). Off by default. With it off, nothing is collected or computed.
- It needs sealed answers, which Stage 4 does not collect.
- Tests prove that declines, disputes, blocks, reports, agreed cancellations, silence, amounts and subscriptions cannot change it.
- The attack suite in `tools/scoring-simulation` passes, with known failures documented.
- Turning it on needs counsel's written opinion and the owner's approval.

## Release readiness gate

Before a public release, the owner must settle:

- the name, trademark and domain;
- privacy notice, data inventory, rights requests, retention and deletion;
- Brazilian legal review of agreement wording, acceptance evidence and financial rules;
- store privacy forms, account deletion and Google Play's loan policy question;
- vendor terms, incident response, backups, restore test, monitoring, limits and support;
- usability tests with real creators and invitees, including people who do not install the app.
