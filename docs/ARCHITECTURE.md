# Technical documentation

Read with [DATA_MODEL.md](DATA_MODEL.md) for tables and [IMPLEMENTATION_GUIDE.md](IMPLEMENTATION_GUIDE.md) for the order of work.
Sections 1 and 2 describe code that exists at commit `6fa313c` (2026-12-22). From section 3 on, anything not marked **exists** is a design.

## 1. The system today

```mermaid
flowchart LR
  W[Web, Next.js server] --> API
  I[iOS, SwiftUI] --> API
  A[Android, Compose] --> API
  B[Invitee's browser] --> W
  API[Go API, net/http] --> D[agreement: rules]
  API --> C[account: codes, sessions, keys]
  D --> P[(PostgreSQL, schema app)]
  C --> P
```

| Path | What it does |
|---|---|
| `api/openapi.yaml` | The contract. Go, TypeScript, Swift and Kotlin code is generated from it |
| `services/api/internal/agreement` | All agreement rules. Standard library only; knows nothing about HTTP or SQL |
| `services/api/internal/account` | Email codes, sessions, keyed channels, sealed invitee emails |
| `services/api/internal/postgres` | Loads an agreement, runs one command under a row lock, saves the difference |
| `services/api/internal/httpapi` | Handlers, error codes, redacted logs |
| `services/api/internal/signin` | Picks the sign-in provider. A normal build has none |
| `apps/web` | Server-rendered; the browser never calls the API. Works without JavaScript for invitees |
| `apps/ios`, `apps/android` | Native clients. Neither opens invitation links yet |
| `packages/shared` | pt-BR strings, JSON fixtures and the banned-phrase list used by every client |

**How a change runs.** The handler finds the caller's place in the agreement, then `postgres.Agreements.Update` locks the row, loads a `Snapshot`, applies one domain command and saves what changed. A failed command stores nothing except an offer that has expired. New agreement behaviour should follow this path.

**Verified on 2026-12-22** in a Linux container: domain and account tests, the score invariant, migrations `00001`-`00004` on PostgreSQL 16.16, and `make web-check`. The Go store and HTTP tests, iOS and Android were not run there. Their last results are in [HANDOFF.md](HANDOFF.md).

### Gaps in the current code

| Gap | Where | Fix in |
|---|---|---|
| One account can create and send any number of invitations. Only codes and reports are limited | `httpapi.SendVersion`, `postgres.Send` | 3.1 |
| Names are free text, so someone can invite as "Banco do Brasil" | `agreement/terms.go` | 3.1 |
| `Restrict`, `Erase` and `VerifyDigest` have no caller outside tests, so a report leads nowhere | `agreement/commands.go`, `digest.go` | 3.4, 3.5 |
| Only one `AUTH_KEY` is loaded. Changing it cuts accounts off from their emails and makes digests unverifiable | `config.go`, `account.go` | 3.2 |
| The list returns at most 200 agreements without saying so, and loads each in full | `postgres.List` | 3.5 |
| Access logs record the web server's address for web users | `httpapi/middleware.go` | Hosting (D9) |
| Only the invitee can block. A creator cannot stop repeated change proposals | `postgres.SetBlock` | Ask the owner |
| Expired codes, sessions, invitations and sealed emails are never deleted | No jobs exist | 3.3 |

## 2. Rules that new code must keep

1. A sent version never changes. A change is a new version with no acceptances.
2. Only explicit acceptance of one exact version by both people makes it active.
3. History is appended, never edited. It carries no names, amounts or text.
4. Someone who may not see a thing gets the same `not_found` as for a thing that does not exist.
5. Facts such as who, when and which email come from the server, never from the request.
6. Logs hold route patterns and codes, never paths, bodies, tokens or error text.
7. Rules live in the API. Clients show what the server allows.

## 3. The platform specification, mapped to this repository

The specification assumed no code existed. Where it differs, this column decides:

| Specification | Here |
|---|---|
| SvelteKit, Cloudflare Workers, Supabase | Go, Next.js, PostgreSQL (D28) |
| PWA first, native later | Four clients together (D27) |
| Row-level security | No client reaches the database. Use a database role with less power (D36) |
| Plain SHA-256 content hash, RFC 8785 | HMAC-SHA-256 over a frozen JSON form (D6). A plain hash of a short text can be guessed after erasure |
| `INVITED`, `ACCEPTED`, `IN_PROGRESS` | `awaiting_acceptance`, `active`. Progress is shown by items, not by a state |
| `DISPUTED`, `RESOLVED` as agreement states | A `contested` mark on one item. The agreement stays active |
| `CANCELLED` before acceptance | `withdrawn` exists. `cancelled` means both agreed to stop an active agreement |
| Agreement types with their own schemas | One form and a template ID (D8, D33) |
| Passkeys | After the beta. Email codes first (D7) |
| `/v1/identity/checks`, `/v1/transfers/*`, `/v1/disputes` | See section 11 |
| `Idempotency-Key` header | Commands are already safe to repeat by version ID. Use the header only for create endpoints and partner calls |
| Trust graph | Queries over existing tables, not a stored graph |

## 4. Target modules

New Go packages under `services/api/internal`. Each owns its rules, uses only the standard library where it can, and is stored through `internal/postgres`.

| Package | Owns | Stage |
|---|---|---|
| `agreement` (extend) | Items, marks, completion, cancellation, asset reference | 4, 8 |
| `jobs` and `cmd/worker` | Outbox, retries, retention | 3 |
| `export` | The person's copy of their records | 3 |
| `review` and `cmd/review` | Reports, restriction, suspension; command line only at first | 3 |
| `evidence` | Upload permission, scan state, deletion | 4 |
| `profile` | Handle, display name, share links | 7 |
| `identity` | Levels and the check-provider adapter | 7 |
| `asset` | Items, holdings, lending, transfer | 8 |
| `history` | The factual counts | 9 |
| `credential` | Issue, revoke, status list, verify | 10 |
| `connect` | OpenID Connect clients and consent | 11 |

One rule crosses modules: completing an agreement can move an asset. That happens in one transaction, through the `also` hook that `postgres.Agreements.update` already has. Everything else that follows a commit goes through the outbox.

### Feature flags

`FEATURES=items,profiles` in the API's environment. `config.Features` holds them. Off means the endpoint answers `not_found`. A public `GET /v1/features` lists what is on, and clients hide the rest. Names: `items`, `reminders`, `evidence`, `profiles`, `identity_checks`, `assets`, `history`, `score_b`, `credentials`, `connect`, `ai_drafts`.

`history` and `score_b` also need `LEGAL_SIGNOFF_HISTORY` or `LEGAL_SIGNOFF_SCORE_B` set to the opinion's reference. The API refuses to start with the flag on and the reference missing.

### Keys

| Secret | Derives | Rule |
|---|---|---|
| `AUTH_KEY` (**exists**) | `channel-id/1`, `sign-in-code/1`, `invited-channel/1`, `agreement-digest/1` | Add a key ring in 3.2: write with the newest, read with any |
| Same key, new labels | `handle/1`, `asset-serial/1` | One label per use |
| Issuer signing key | Credentials | Separate, in a managed key service. Never derived from `AUTH_KEY` |

## 5. Agreements: items, marks, completion (Stage 4)

### Items

```go
type Item struct {
    Key         ID     // stable across versions
    Kind        string // task, delivery, payment, return
    Text        string // up to 300 characters
    Responsible Role   // who does it
    DueDate     string // YYYY-MM-DD, or empty
    AmountCents int64  // payment only
}
```

- `Terms` gains `Items []Item`, at most 24. The existing `amount_cents` stays as the agreement's overall amount.
- `Terms` is compared with `==` in `Send`. A slice makes that a compile error, so add `func (t Terms) equal(Terms) bool`.
- `canonicalVersion` is frozen. Terms with no items and no asset keep the format `agreement-version/1`, so existing digests still verify. Anything else uses `agreement-version/2`, which adds `items` and `asset`. Choose the format from the content, so no column is needed. Include `asset` as `null` from the start, so Stage 8 needs no third format.
- A change may not remove or edit an item that is already confirmed (`item_settled`). An item keeps its marks only if its content is unchanged. An edited item gets a new key.

### Marks

One mechanism covers items, completion and cancellation.

| Last mark | Who | Can add | Result |
|---|---|---|---|
| none, `retracted` or `contested` | Either | `reported` | Aguardando confirmação |
| `reported` | The other person | `confirmed` | Final |
| `reported` | The other person | `contested` | Em divergência, shown neutrally |
| `reported` | The reporter | `retracted` | Open again |
| `confirmed` | Nobody | nothing | Final |

- `completion` and `cancellation` use the same table with no item. Confirming either ends the agreement.
- Refuse both while a change proposal is open (`change_pending`).
- An agreement can complete with open items. The screen lists them first.
- Silence never confirms. There is no automatic confirmation job.
- `State()` gains `completed` and `cancelled`, derived from marks. `closed()` must include both.
- Marks are open: the second person sees the first answer. Design B needs sealed answers, so it cannot be computed from this history. That is intended, because Stage 4 history must not be collected for a later score.

### Payments, evidence, reminders

- A payment item records what people say. The app never says a payment was verified, and a receipt never confirms one.
- Evidence uses a short-lived upload permission, then a scan, then `available`. JPEG, PNG and PDF up to 10 MB. Remove image location data. Off until retention, deletion and the Google Play question (D15) are settled.
- Reminders are opt-in per person and per agreement, with fixed text and no amount. Send at most one per item, between 9h and 19h. Stop on `reported`, `contested`, completion, cancellation, block or closed account.

## 6. Combinado ID (Stage 7)

| Level | Means | Where it comes from |
|---|---|---|
| A0 | The person said so | `profiles.display_name` |
| A1 | They control an email or phone | `account_channels` (**exists**) |
| A2 | A provider checked a document and matched the person | `identity_checks` |
| A3 | A2 plus a check tied to one transaction | `identity_checks`, later |

A0 and A1 are worked out, not stored. A2 expires, and an expired check shows as absent.

**Provider adapter.** `Start(ctx, accountRef) (redirectURL, providerRef, error)` and a signed webhook that updates `status`. Verify the signature, refuse timestamps older than 5 minutes, and make repeats harmless through `UNIQUE (provider, provider_ref)`. Never store the response body. If the provider is down, the check stays `pending`.

**Share links.** `WEB_BASE_URL/p/<token>`, 256 random bits, stored as a hash, 7 days by default and 90 at most. The page shows only the chosen scopes, sends `noindex`, `no-store` and `no-referrer`, and answers the same for revoked, expired and unknown links. Revoking takes effect on the next request because nothing is cached.

**QR code.** A QR is a link, and a screenshot of it works for anyone. For meeting in person, "Mostrar agora" makes a two-minute link after a fresh code check. The viewer sees "Confirmado agora por quem tem esta conta".

**Fresh check (step-up).** Sensitive actions need `session.VerifiedAt` within 10 minutes. Otherwise the API answers `403 step_up_required`, and the client runs the existing email-code flow again. No new table is needed. Required for share links, handle changes, export, closing an account, completing a transfer and issuing a credential.

**Handles.** Lowercase, 3 to 30 characters, at most one change every 30 days. Refuse names of banks, public bodies and the product, using the same list as 3.1. Search by handle is exact only, for public profiles, and rate-limited. There is no people search.

## 7. Combinado Assets (Stage 8)

**8A, inventory and lending.** Create, edit, archive, and link a `return` item to an asset. The asset shows as lent from the moment the agreement is active until the return is confirmed.

**8B, transfer.** A transfer is a sale agreement whose accepted terms name the asset. There is no separate transfer endpoint.

1. The seller drafts an agreement with `asset.purpose = "transfer"`. The terms carry the item's name and last 4 serial characters, so the buyer accepts a specific thing.
2. On activation, lock the asset. Check that the seller is the current holder and that it is neither reserved nor frozen, then set `reserved_by`. Otherwise answer `asset_unavailable`, and the agreement does not become active.
3. When the second person confirms completion, in the same transaction: lock the asset, end the seller's holding, insert the buyer's with claim `received_by_agreement`, clear the reservation, and append `transferred`.
4. The buyer's record starts with the name, kind and serial hint only. Notes, receipts and the seller's identity stay behind.
5. Cancelling clears the reservation.

Two database rules back this up: one current holding per asset, and one holding per asset and agreement. A repeated request therefore cannot transfer twice.

**Serials.** Normalize (uppercase, letters and digits only), fingerprint with `asset-serial/1`, keep the last 4 characters and discard the rest. A match with someone else's asset creates a review signal. It is not shown to either person, and nothing is decided automatically.

**Wording.** Show the claim: "Informado por você", "Com comprovante", "Recebido em um combinado". Never "proprietário". Vehicles and real estate are refused with a pointer to the official route.

## 8. Combinado Score: factual history (Stage 9)

Method `history/1`. Contexts come from the template and the person's part in it.

| Context | Completed agreements counted | Timed items |
|---|---|---|
| `service` | `servico`, where the person is responsible for a task or delivery | Their tasks and deliveries |
| `sale` | `venda`, where they deliver | Their deliveries |
| `purchase` | `venda`, where they receive | None: a buyer's only duty is to pay |
| `return` | `objeto`, where they give back | Their returns |

**Completed:** agreements accepted after the person opted in, with a confirmed completion in the last 365 days, plus the number of different people.

**On time:**

1. Take confirmed items with a due date, in an agreement version accepted after the person opted in, confirmed within the last 365 days.
2. Drop every payment item. Payments never count, kept or missed (SCORING).
3. Sort by confirmation time, newest first, then by item key. Keep at most 3 per other person.
4. An item is on time if it was reported on or before its due date in `America/Sao_Paulo`. Use the report that was confirmed.
5. Show "9 de 10 no prazo" only with at least 10 items and 5 people. Below that, show completed counts only. With none, show "Novo por aqui".

**Always shown with it:** context, period, counts, method version, last update, and "Mostra só o que foi concluído e confirmado pelos dois. Não prevê o futuro."

A contested item is never confirmed, so a dispute, decline, block or report cannot change any number. A confirmed mark is final, so nobody can take a count away later.

Test vectors, computed from a reference implementation of these rules. All use one context, a due date of 2027-03-10 and `now` = 2027-06-30:

| Case | Timed | People | On time | Shown |
|---|---|---|---|---|
| A. 5 people, 2 items each, one late | 10 | 5 | 9 | Yes |
| B. A plus one contested item with a sixth person | 10 | 5 | 9 | Yes |
| C. A plus one late payment with a sixth person | 10 | 5 | 9 | Yes |
| D. 4 people, 3 items each | 12 | 4 | 12 | No |
| E. 10 items with one person, 1 each with five others | 8 | 6 | 8 | No |
| F. A, but one on-time item was accepted before opting in | 9 | 5 | 8 | No |
| G. A plus one reported at 23:30 in São Paulo on the due date (02:30 UTC next day) | 11 | 6 | 10 | Yes |

**Manipulation.** The repeat limit, the minimum of five people and the review queue raise the cost of faking. They do not stop real people paid to lie. Say so in the partner documents.

**Design B** (Stage 6) is separate, private and unchanged. Do not mix its number into this view.

## 9. Credentials (Stage 10)

A credential is a signed statement by Combinado about something in its records. It proves that Combinado said it, not that it is true.

- Format: W3C Verifiable Credentials Data Model 2.0. The data model and its securing specifications became W3C Recommendations on 15 May 2025.
- Proposed securing method: JOSE (`vc+jwt`) with ES256, because mobile platforms and managed key services support it widely. Confirm with an independent verifier before choosing.
- Status: Bitstring Status List, fetched by list and not by credential, so Combinado cannot see who is being checked.
- Subject: a new random identifier per credential. No account ID, handle, CPF or name of the other person.
- Issuer: a URL from configuration. **Blocked until the name and domain are cleared (D1)**, because a changed issuer invalidates every credential already issued.

```json
{
  "@context": ["https://www.w3.org/ns/credentials/v2"],
  "type": ["VerifiableCredential", "ServiceDeliveredCredential"],
  "issuer": "https://issuer.example.invalid",
  "validFrom": "2027-09-01T12:00:00Z",
  "validUntil": "2028-09-01T12:00:00Z",
  "credentialSubject": {
    "id": "urn:uuid:5e0c…",
    "context": "service",
    "completedOn": "2027-08-30",
    "confirmedBy": "both_participants",
    "assurance": "A1"
  },
  "credentialStatus": {
    "type": "BitstringStatusListEntry",
    "statusPurpose": "revocation",
    "statusListIndex": "48213",
    "statusListCredential": "https://issuer.example.invalid/status/0"
  }
}
```

The example needs a published `@context` for the custom terms before it is valid in practice.

| Type | Needs |
|---|---|
| `IdentityVerifiedCredential` | A current A2 check |
| `AgreementCompletedCredential`, `ServiceDeliveredCredential` | Confirmed completion |
| `AssetRegistrationCredential` | A holding; states its claim level |
| `AssetTransferCredential` | A transfer by agreement |
| `ProfessionalReferenceCredential` | A reference written and approved by the other person |

A verifier checks the signature, issuer, dates, status and audience, and asks the holder to prove possession. A public page at `/verificar` does this for people without software.

## 10. Combinado Connect (Stage 11)

- OpenID Connect with authorization code and PKCE. Exact redirect addresses, `state` and `nonce` required, a different subject ID for each partner.
- Scopes match share-link scopes. Consent names the partner, the data and the end date.
- Use a maintained, certified implementation. Do not write a token server.
- Partners sign terms that forbid credit, employment, housing and insurance decisions.
- Credential exchange (OpenID4VCI and OpenID4VP) only if a partner's wallet needs it.

## 11. API

Existing endpoints are in `api/openapi.yaml`. Keep to OpenAPI 3.0.3 without `oneOf`, `anyOf`, `allOf` or discriminators, because all four generators must accept it.

| Stage | Method and path | Purpose |
|---|---|---|
| 3 | `GET /v1/features` | What is switched on |
| 3 | `GET /v1/agreements?cursor=` | Paged list; add `next_cursor` |
| 3 | `GET /v1/agreements/{id}/export` | One agreement, as JSON |
| 3 | `POST /v1/me/exports`, `GET /v1/me/exports/{id}` | Everything about me |
| 3 | `GET /v1/me/closure`, `POST /v1/me/closure` | Preview what happens, then close |
| 4 | `POST /v1/agreements/{id}/items/{key}/marks` | `{ "step": "reported" }` |
| 4 | `POST /v1/agreements/{id}/completion/marks` | Same body |
| 4 | `POST /v1/agreements/{id}/cancellation/marks` | Same body |
| 4 | `PUT /v1/agreements/{id}/reminders` | `{ "enabled": true }` |
| 4 | `POST /v1/agreements/{id}/evidence`, `GET` and `DELETE …/evidence/{eid}` | Upload permission, download link, removal |
| 7 | `GET` and `PUT /v1/me/profile` | Name, handle, visibility |
| 7 | `GET` and `POST /v1/me/share-links`, `DELETE …/{id}` | Token shown once |
| 7 | `GET /v1/shared/{token}`, `GET /v1/profiles/{handle}` | What a viewer sees |
| 7 | `POST /v1/me/identity-checks`, `POST /v1/webhooks/identity` | Start a check, receive the result |
| 8 | `GET` and `POST /v1/me/assets`, `GET`, `PUT` and `DELETE …/{id}` | Items; delete archives |
| 9 | `GET /v1/me/history`, `PUT` and `DELETE /v1/me/history/{context}` | See, turn on, turn off |
| 10 | `POST /v1/me/credentials`, `DELETE …/{id}`, `GET /v1/status/{list}` | Issue, revoke, status |

New error codes: `step_up_required` (403), `quota_exceeded` (429), `reserved_name` (as a field problem), `item_settled`, `change_pending`, `mark_refused`, `asset_unavailable` and `handle_taken` (409).

Errors keep the current shape: `code`, `message`, `request_id` and optional `fields`. Clients translate from `code`.

## 12. Clients

### Web

- Server-rendered, with server actions for every write. The browser never holds the session token.
- The invitee path must keep working without JavaScript.
- The service worker stores one offline page and nothing else.
- The public pages for closing an account and for verifying a credential live here.

### iOS and Android

- Keychain and Keystore for tokens. Follow each platform's own conventions; the two apps need not look the same.
- Universal links and App Links for `/c/` in 3.8, once the domain is cleared.
- Before the first store release, make both apps tolerate unknown states, event types and codes. The generated decoders may reject new enum values, which would break installed apps each time the API grows.

## 13. Security, privacy and operations

| Threat | Control |
|---|---|
| Guessed ID | Membership check on every read and write; same `not_found` |
| Stolen session | Fresh check for sensitive actions; signing out ends the session on the server |
| Leaked link | Hashed, expiring, revocable; terms need the invited email |
| Fake or repeated webhook | Signature, time limit, unique provider reference |
| Harassment by invitation | Caps, block, report, reserved names, no free-text reminders |
| Fake history | Repeat limit, minimum people, review |
| Stolen goods | Serial match goes to review; wording never says "owner" |
| Staff access | Separate command-line tool, named operator, logged reason |
| AI input | Off. When on, text is data, output is a draft, and a person approves each term |

- **Personal data.** Collect no CPF, document images, face data, contacts or location. Phone support needs a vendor decision.
- **Deletion.** Closing an account removes channels, sessions, profile, private drafts, holdings' contents and share links. Shared agreements stay for the other person until counsel sets a period. Say this before the person confirms.
- **Access logs** stay outside the product database (D9).
- **Before hosting:** write a decision record comparing providers on Brazil region, real client IP and port, backups, cost and data-transfer terms.
- **Baseline:** restore test, redacted structured logs, alerts on error rate and outbox age, and an incident runbook.

## 14. Traps

These will catch new work. More are in [HANDOFF.md](HANDOFF.md#traps).

| If you | Then |
|---|---|
| Name a column `category`, `on_time_rate` or `generated_at` | `TestSchemaHasNoDebtTypeOrEventTextColumns` fails. It matches parts of words |
| Add a column to `app.events` | The same test fails. Use a new table |
| Write "empréstimo de objeto" or "identidade verificada" in the app | String tests fail on web, iOS and Android |
| Add a field to `canonicalVersion` | Every stored digest stops matching. Add a format instead |
| Add an agreement state | Update `State()`, `closed()`, `Invitation()`, the contract, and the status display in all three clients |
| Add a route | Add it to the `Allow` map in `server.go` as well |
| Add a web page with a secret in its address | Keep `no-referrer`. Do not add it to the `same-origin` list in `next.config.ts` |
| Change `accept.adult` or `accept.method` text | Raise its version constant in `httpapi/agreements.go` |
| Delete a `participant_accounts` row | The creator can invite that person again |
| Commit iOS changes after a contract change | Stage the generated Swift first, or `make ios-check` fails |

## 15. Not decided

- Hosting, email, SMS, storage, push, identity-check and AI vendors.
- Retention periods.
- Whether the other person must agree before their confirmation counts in someone's history.
- The credential format, after an interoperability test.
- Prices.
