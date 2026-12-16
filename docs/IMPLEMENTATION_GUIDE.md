# Implementation guide for follow-on agents

This document turns the architecture into bounded work packages. It is not authorization to provision paid services or deploy production infrastructure.

## Working rules

- Check [AGENTS.md](../AGENTS.md) and the [architecture](ARCHITECTURE.md) before implementation.
- Build all platforms together (owner decision, 2026-12-16): each stage's user-facing work ships on the API, web, iOS, and Android, and is verified on each before the stage is complete.
- Work in small, reviewable increments. Do not build every stage in a single change.
- Maintain a runnable local development path and document exact commands.
- Commit each requested, validated unit of work as directed by the project owner.
- Ask before introducing paid providers, cloud resources, identity-document collection, AI processing, financial features, or public reputation features.

## Stage 0 — Repository foundation

**Deliver:** workspace, tooling, local development, CI checks, and API contract skeleton.

Acceptance:

- The web shell is installable as a PWA.
- Web, iOS, and Android shells each build, launch, and display the result of the local API health check; verify iOS and Android on a simulator/emulator.
- Add the layout in `ARCHITECTURE.md` with TypeScript workspace, Xcode project, Gradle build, and Go module.
- Add a local PostgreSQL setup and migration command; no cloud credentials required.
- Add `api/openapi.yaml` with health check and initial error conventions.
- Add format, lint, test, and build commands for web, iOS, Android, and Go.
- Add `.env.example`, ignore local secrets, and make clean-checkout setup reproducible.
- CI validates formatting, type checks, tests, and builds without deploying.

## Stage 1 — Agreement domain, API, and drafting on all clients

**Deliver:** tested domain model and persistence for drafts, versions, participants, acceptance, and amendments, plus account access and draft screens on web, iOS, and Android.

Acceptance:

- Create, edit, and list drafts for any everyday agreement, through one flow without a personal/professional split, on web, iOS, and Android against the same API.
- Use platform secure storage for native credentials from the first authenticated build.
- Add migrations and repository tests for core entities.
- Enforce immutable sent versions and explicit state transitions in domain services.
- Acceptance records refer to one exact agreement version; no mutation can alter what a participant accepted.
- A proposed amendment is not active until the required parties accept its resulting version.
- Add participant-level authorization tests for read, write, accept, and amendment endpoints.
- Use OpenAPI as the source contract and return consistent, non-sensitive error responses.

## Stage 2 — Invitation and acceptance on all clients

**Deliver:** creator and invitee flows on web, iOS, and Android, including the no-install mobile-web path.

Acceptance:

- Create/edit a draft and show a plain-language review summary before sending.
- Decline, block, and report work on web/PWA, iOS, and Android, including for an invitee without an account. Test that a blocked sender cannot invite or notify that person again.
- Send, review, accept, decline, and propose changes in both native apps; universal links/App Links open the app when installed and web otherwise.
- Share an opaque invitation URL; do not encode personal information in it.
- A recipient can review the terms in mobile web without installing the app.
- The recipient must take an explicit accept, decline, or propose-change action; link opening is not consent.
- Exercise expired/revoked invitations, replay attempts, unauthorized agreement IDs, and version changes.
- Add an accessible, localized status display for draft, waiting, active, changed, and complete states.

## Stage 3 — Account lifecycle and internal distribution

**Deliver:** account lifecycle on all clients, and SwiftUI and Jetpack Compose applications distributed to internal testers.

Acceptance:

- Build and install real iOS and Android binaries; verify behavior on both platforms.
- Verify invitation deep links and the web fallback on signed builds and physical devices.
- Use platform secure storage for credentials; never persist invite secrets in analytics or logs.
- Provide discoverable account deletion in both apps and a deletion-request page on web.
- Verify privacy disclosures, permissions, and data collection are minimal and consistent.
- Keep the invitee flow available without a mobile app install.

## Stage 4 — Obligations, evidence, and notifications

**Deliver:** optional follow-through for tasks/milestones/payments, evidence, and reminders on web, iOS, and Android.

Acceptance:

- Payment records are evidence/confirmation only and do not initiate or custody transfers.
- Evidence objects are private, size/type limited, authorized per participant, and governed by retention rules.
- Reminders are opt-in, idempotent, respectful, and suppressible; no payment-shaming language.
- Add deletion/export behavior and retention tests before enabling evidence uploads.
- Use provider adapters; keep external credentials out of source and tests.

## Stage 5 — AI-assisted drafting (optional, after core validation)

**Deliver:** reviewed draft suggestions only, behind a feature flag.

Acceptance:

- User-provided content is not sent to an external model until privacy/provider review and disclosure are approved.
- AI returns a structured proposal and flags missing/ambiguous terms rather than guessing.
- The person reviews and confirms every extracted term before the draft can be sent.
- AI cannot accept, sign, amend, or send an agreement autonomously.
- Tests cover malformed responses, uncertainty, missing terms, provider failure, and prompt/version traceability.

## Stage 6 — Reputation score (behind a flag, after Stage 4)

**Deliver:** design B from [SCORING.md](SCORING.md) in the API, with owner-only and share-by-link views on web, iOS, and Android.

Acceptance:

- The flag is off by default; with it off, no score signals are collected or computed.
- Tests prove that declines, disputes, blocks, reports, agreed cancellations, silence, amounts, and subscription status cannot change a score.
- The attack suite in `tools/scoring-simulation` passes against the production implementation, with known failures documented.
- Switching it on for real users requires counsel's written sign-off and the owner's approval.

## Release readiness gate

Before public release, owners must resolve:

- trademark and product-name clearance;
- privacy notice, data inventory, data-subject workflows, retention, and deletion;
- Brazilian legal review of agreement language, assent evidence, signature claims, and financial-regulatory boundaries;
- Apple/Google privacy forms and account-deletion requirements;
- provider/subprocessor terms, breach response, backups, restore test, monitoring, rate limits, and support process;
- usability and acceptance testing with real creators and invitees, including people who do not install the app.

Do not report a stage complete based only on screenshots or mocks; meet its acceptance criteria on the actual API/client flow.
