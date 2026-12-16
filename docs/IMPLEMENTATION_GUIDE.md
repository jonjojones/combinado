# Implementation guide for follow-on agents

This document turns the architecture into bounded work packages. It is not authorization to provision paid services or deploy production infrastructure.

## Working rules

- Check [AGENTS.md](../AGENTS.md) and the [architecture](ARCHITECTURE.md) before implementation.
- Work in small, reviewable increments. Do not build every stage in a single change.
- Maintain a runnable local development path and document exact commands.
- Commit each requested, validated unit of work as directed by the project owner.
- Ask before introducing paid providers, cloud resources, identity-document collection, AI processing, financial features, or public reputation features.

## Stage 0 — Repository foundation

**Deliver:** workspace, tooling, local development, CI checks, and API contract skeleton.

Acceptance:

- Add the layout in `ARCHITECTURE.md` with TypeScript workspace, Xcode project, Gradle build, and Go module.
- Add a local PostgreSQL setup and migration command; no cloud credentials required.
- Add `api/openapi.yaml` with health check and initial error conventions.
- Add format, lint, test, and build commands for web, iOS, Android, and Go.
- Add `.env.example`, ignore local secrets, and make clean-checkout setup reproducible.
- CI validates formatting, type checks, tests, and builds without deploying.

## Stage 1 — Agreement domain and API

**Deliver:** tested domain model and persistence for drafts, versions, participants, acceptance, and amendments.

Acceptance:

- Add migrations and repository tests for core entities.
- Enforce immutable sent versions and explicit state transitions in domain services.
- Acceptance records refer to one exact agreement version; no mutation can alter what a participant accepted.
- A proposed amendment is not active until the required parties accept its resulting version.
- Add participant-level authorization tests for read, write, accept, and amendment endpoints.
- Use OpenAPI as the source contract and return consistent, non-sensitive error responses.

## Stage 2 — Web invitation and acceptance

**Deliver:** creator flow and invitee mobile-web flow.

Acceptance:

- Create/edit a draft and show a plain-language review summary before sending.
- Share an opaque invitation URL; do not encode personal information in it.
- A recipient can review the terms in mobile web without installing the app.
- The recipient must take an explicit acceptance or propose-change action; link opening is not consent.
- Exercise expired/revoked invitations, replay attempts, unauthorized agreement IDs, and version changes.
- Add an accessible, localized status display for draft, waiting, active, changed, and complete states.

## Stage 3 — Native iOS and Android clients

**Deliver:** SwiftUI and Jetpack Compose applications distributed to internal testers.

Acceptance:

- Build and install real iOS and Android binaries; verify behavior on both platforms.
- Add navigation and deep links for invitations, with a web fallback when the app is absent.
- Use platform secure storage for credentials; never persist invite secrets in analytics or logs.
- Support account creation and a discoverable in-app account deletion request.
- Verify privacy disclosures, permissions, and data collection are minimal and consistent.
- Keep the invitee flow available without a mobile app install.

## Stage 4 — Obligations, evidence, and notifications

**Deliver:** optional follow-through for tasks/milestones/payments, evidence, and reminders.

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

## Release readiness gate

Before public release, owners must resolve:

- trademark and product-name clearance;
- privacy notice, data inventory, data-subject workflows, retention, and deletion;
- Brazilian legal review of agreement language, assent evidence, signature claims, and financial-regulatory boundaries;
- Apple/Google privacy forms and account-deletion requirements;
- provider/subprocessor terms, breach response, backups, restore test, monitoring, rate limits, and support process;
- usability and acceptance testing with real creators and invitees, including people who do not install the app.

Do not report a stage complete based only on screenshots or mocks; meet its acceptance criteria on the actual API/client flow.
