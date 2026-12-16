# Proposed architecture

**Status:** Recommended starting point; validate vendor choices before production
**Decision date:** 2026-12-16 (mobile revised the same day by the project owner: separate native clients replace Expo/React Native)

## Recommendation

Build a small, API-first monorepo with a Go modular-monolith backend, a React/TypeScript web client, a Swift/SwiftUI iOS app, and a Kotlin/Jetpack Compose Android app. Use a managed relational database and private object storage; defer the cloud-vendor decision until cost, contracts, region, data-transfer, and legal requirements are reviewed.

This keeps the team small and the domain auditable, while supporting web invitations and first-class native apps from the same API.

## Client strategy

### Web

- Installable as a PWA (manifest and service worker). Never cache invitation tokens, agreement contents, or evidence in the service worker.
- React + TypeScript, using a framework with server rendering for public landing pages and shareable agreement routes (recommended: Next.js).
- The agreement invitation page must work well on mobile browsers and not require an account just to view the invitation.
- Require appropriate authentication/verification before sensitive actions such as accepting, proposing changes, or accessing private evidence.
- The web client is also the route for the public deletion-request page required for Google Play account-deletion compliance.

### iOS and Android

- iOS: Swift and SwiftUI, using Apple platform APIs directly (for example Keychain, universal links, APNs).
- Android: Kotlin and Jetpack Compose, using Android platform APIs directly (for example Keystore, App Links, FCM).
- Follow each platform's navigation, accessibility, and design conventions; do not force identical UI across platforms.
- Build and distribute through the App Store and Google Play; use internal test builds before store submission.
- Keep the clients consistent through the OpenAPI contract and shared language-neutral test fixtures. Enforce domain rules in the API rather than reimplementing them in each client.
- Support universal links/app links so an invite opens the native app when installed and the web flow otherwise. The invite should still work if the user declines installation.
- Account creation must have an in-app deletion path. Provide a working web deletion-request resource for Google Play and keep privacy disclosures consistent across stores and products.

Accepted trade-off: each mobile feature is implemented and tested twice in exchange for direct use of each platform's APIs and conventions.

## Backend and API

- Go API as a modular monolith; start with the standard `net/http` stack and add only narrowly justified libraries.
- REST/JSON API with a versioned OpenAPI document as the contract. Generate or validate both server/client types from the contract rather than hand-maintaining duplicate request models.
- Keep business rules in domain/service packages, separate from HTTP handlers, database access, and notification/storage adapters.
- Use managed PostgreSQL for users, agreements, immutable versions, participants, acceptances, obligations, and audit events.
- Store evidence files in private object storage, not as database blobs. Persist metadata, ownership, content type, size, checksum, and retention state in PostgreSQL.
- Use a small asynchronous job mechanism for reminders, email/SMS delivery, and cleanup. Jobs must be retry-safe and idempotent.
- Put OTP, email/SMS, object storage, and optional identity-verification integrations behind interfaces. Do not choose or wire a paid provider until approved.

## Logical request flow

```text
Web (React) ─────┐
                 ├── HTTPS / OpenAPI API ── Go modular monolith ── PostgreSQL
iOS (SwiftUI) ───┤                              │
Android (Compose)┘                              ├── Private object storage (evidence)
                                                └── Job queue/worker ── notification adapters
```

The invitee experience is web-first and app-optional. Apps and web must call the same API and follow the same domain rules.

## Suggested repository layout

```text
apps/
  web/                 # React web app and public/share routes
  ios/                 # Swift / SwiftUI app
  android/             # Kotlin / Jetpack Compose app (Gradle)
packages/
  api-client/          # generated TypeScript client (web)
  shared/              # language-neutral test fixtures and shared assets
api/
  openapi.yaml         # canonical HTTP API contract
services/
  api/                 # Go API, domain, persistence, adapters
  worker/              # optional Go worker; may begin in the API process
db/
  migrations/
infra/                 # reviewed deployment definitions; no live resources by default
docs/
```

Use a TypeScript workspace for web, an Xcode project for iOS, a Gradle build for Android, and a Go module for the backend. Generate each client's API types from the OpenAPI contract. Do not add a second database or microservice before a measured need exists.

## Domain model and invariants

Recommended initial records:

- `User`: account identity and minimum profile fields.
- `Agreement`: stable ID, optional template ID, creator, state, current version, timestamps.
- `AgreementVersion`: immutable terms snapshot, author, creation time, canonical content hash.
- `Participant`: user or invited party, role, invitation state, and verification level.
- `Acceptance`: participant, exact version ID/hash, action, server timestamp, and authentication context.
- `Amendment`: proposed change, proposer, target version, and status; accepted changes create a new agreement version.
- `Obligation`: payment/task/milestone description, amount if applicable, currency, due date, and status.
- `Evidence`: private object metadata and participant access policy.
- `Block`: who blocked whom; stops new invitations and notifications from that party. Changes or cancellations of an existing agreement remain passively visible in its record.
- `Report`: reporter, reported party or agreement, reason, and review state; visible only to authorized reviewers.
- `AuditEvent`: append-only application event with actor, agreement/version reference, and timestamp.

Keep acceptance separate from account verification. Store the exact version each participant accepted. A changed version must not inherit prior acceptances. A hash can help detect accidental inconsistency; it does not by itself prove identity, prevent privileged tampering, or make a record legally enforceable.

Prefer explicit state transitions, for example:

```text
draft -> awaiting_acceptance -> active -> completed
                    |             |
                    +-> declined  +-> cancelled
                    +-> withdrawn
                    +-> expired
                    +-> superseded (by a newer proposed version)
```

Model amendments as a separate proposal/approval process rather than mutating an active version. Keep legal state names provisional until reviewed by counsel.

## Identity, invites, and authorization

- Treat OTP as evidence of control of a phone number or email address only; do not describe it as identity verification.
- Generate opaque, high-entropy invite credentials. Scope them to one agreement and permitted actions, support revocation/expiry, and never put participant personal data in the URL.
- Store only a verifier/hash for invitation credentials where feasible. Redact invite tokens from access logs, analytics, crash reports, and referrer propagation.
- Apply participant authorization at every endpoint and object-store operation. Return the least data needed for the action.
- Offer stronger identity checks only through an approved provider and only after user notice, cost, retention, and legal review.

## Privacy, audit, and evidence

- Minimize collection; no CPF, document images, biometrics, contact-book access, or location in the initial scope.
- Separate legally required application access logs from agreement activity/audit records. Restrict access, retain only the necessary fields, and apply reviewed retention/deletion rules.
- Use append-only agreement versions/events at the application level, with controlled administrative access and protected backups. Do not promise “immutable” or “tamper-proof” storage.
- Encrypt transport and managed storage; use least-privilege service identities, managed secrets, backups, tested restoration, and explicit deletion/retention jobs.
- Evidence upload should use a short-lived, narrowly scoped upload authorization, enforce size/type limits, scan or quarantine as appropriate, and never make an object public.
- Provide export, access, correction, and deletion workflows that account for participants' shared records, legal holds, and retention obligations. Obtain Brazilian privacy/legal review before setting final retention periods.

## AI boundary

Do not make AI a dependency of the first end-to-end agreement flow. First ship deterministic structured forms and transparent summaries. A later AI drafting service can propose a structured draft from user-provided text, but must:

- show extracted terms and uncertainties for confirmation;
- never invent amounts, dates, parties, or assent;
- require explicit user edits/confirmation before sending;
- disclose third-party processing and avoid training on user content by default;
- retain provider, model, prompt/template version, and user-confirmed output metadata without unnecessarily retaining raw prompts.

## Infrastructure and operations

For local development, use a documented one-command setup (for example Docker Compose with PostgreSQL and a local object-store emulator). For production, select a provider with an appropriate Brazil-region option, managed PostgreSQL, private object storage, secrets management, backups, logs/metrics, and a container runtime. Keep the Go service stateless so the deployment can scale horizontally.

Before deploying production infrastructure, write an ADR comparing providers, Brazilian-region availability, data-transfer/subprocessor terms, recovery objectives, expected load, and cost. Do not deploy cloud resources as part of documentation or an unapproved implementation task.

Baseline operational requirements:

- health/readiness endpoints and graceful shutdown;
- structured, redacted logs and request correlation IDs;
- rate limits on OTP, invite, and acceptance endpoints;
- database migrations with backup/restore procedure;
- idempotent job handling and bounded retries;
- error monitoring that excludes agreement bodies and credentials;
- documented retention, incident response, and account deletion.

## Decisions intentionally deferred

- Cloud/vendor and hosting region.
- Authentication/OTP and identity-verification vendors.
- Notification providers (push, email, SMS).
- E-signature-provider integration and legal acceptance claims.
- AI provider and use of agreement content.
- Pricing and paid plan implementation.
- Exact retention periods and legally required records.
