# Instructions for agents working on Combinado

## Read first

Before changing code or product behavior, read:

1. [Product brief](docs/PRODUCT_BRIEF.md)
2. [Architecture](docs/ARCHITECTURE.md)
3. [Implementation guide](docs/IMPLEMENTATION_GUIDE.md)
4. [Owner decisions](docs/DECISIONS.md), which take precedence where the other documents are less specific. Rows under "Proposed" are not approved
5. [Data model](docs/DATA_MODEL.md) before any migration
6. [Research notes](docs/RESEARCH.md) for legal, privacy, and platform constraints
7. [Score design](docs/SCORING.md) before any work touching reputation

These are the current product and technical decisions. If a task conflicts with them, explain the conflict and ask the project owner before expanding scope.

## Product and platform

- Build a Brazilian Portuguese-first product for recording and managing agreements, not a document-signing service. Agreements are how people arrive. Identity, history and ownership records built from them are the long-term product (D26).
- Combinado is not an official identity issuer, credit bureau, property registry or financial intermediary. Never say or imply that it is.
- Identity checks, public profiles, item records and shared history are optional. Nobody needs them to answer an invitation, and not having them must never look like a warning.
- The product is for everyday agreements between any people. It is not a lending or borrowing app: no loan category, loan templates, interest calculation, or lending language in product and store copy.
- The product is for adults only (18+), including invitees who respond. Do not collect CPF or documents to enforce this; the age-assurance method requires legal review.
- Use one product and one flow for everyone; do not split individual and professional users. Professional tools are optional features, not a separate mode.
- The product includes a responsive web client that is also an installable PWA, plus native iOS and Android clients. The PWA is an addition and not a substitute for the mobile apps. Replace the Android app with the PWA only if the project owner confirms Google Play distribution is not viable.
- Decline, block, and report are essential MVP features on every client, including for invitees without an account.
- Do not build WhatsApp Business features or integrations. Users may share links through the operating system's share sheet.
- Use Go for the API, React with TypeScript for web, Swift/SwiftUI for iOS, and Kotlin/Jetpack Compose for Android. The mobile apps are two separate native codebases; do not introduce React Native, Expo, Flutter, or another cross-platform UI layer.
- Keep agreement participation accessible by mobile web link; invitees must not need to install an app or pay to review and respond.
- Treat the project name as provisional until trademark and domain checks are completed.

## Non-negotiable domain rules

- A sent agreement version is immutable. Any change is a new version/amendment and requires the affected participants' explicit acceptance.
- Record who accepted which exact version and when. Do not silently interpret a draft, invitation, view, or phone verification as acceptance or legal identity verification.
- Agreement and acceptance history must be append-only at the application level. Do not describe a hash, audit log, or generated document as “tamper-proof” or legally enforceable by itself.
- Record payment evidence and confirmations only. Do not custody, transfer, guarantee, intermediate, or lend money unless the product owner obtains legal advice and explicitly changes the scope.
- The reputation score follows design B in `docs/SCORING.md` (owner approved 2026-12-16): disputes, declines, blocks, and reports never count, and it is never public by default. It may be built behind a feature flag that is off by default and tested on synthetic data. Do not collect signals for it or compute it on real user data until counsel has signed off in writing.
- A shared history shows facts in one context, with counts and dates. It is off until its owner turns it on, and follows the same legal gate as the score.
- An item record says what its holder or two people stated. It is never title or proof of lawful ownership.
- Never create public debtor lists, credit scores, or default public ratings.
- AI output is a proposal only. A person must review and explicitly approve every term; AI must never accept or amend an agreement on anyone's behalf.

## Privacy and security

- Minimize personal data. Do not collect CPF, identity-document images, biometrics, contacts, or location for the initial product unless a separately approved feature requires it.
- Enforce authorization on every agreement read and write; being able to guess or receive an agreement ID is not authorization.
- Keep invitation credentials high entropy, revocable, scoped to the intended action, and excluded from logs and analytics.
- Never log agreement text, evidence contents, OTPs, access tokens, invitation secrets, or unnecessary personal data.
- Keep application access logs separate from product audit events and use a retention policy reviewed for LGPD and Marco Civil requirements.
- Use private object storage for evidence, short-lived upload/download authorization, TLS, managed secrets, least privilege, backups, and tested deletion/retention workflows.
- Account deletion, privacy policy, and data disclosures must be included in both mobile clients and the web experience before public release. Preserve only data that has a documented legal basis and retention rationale.
- Do not send agreement contents to an AI or other third party without an approved privacy assessment, user disclosure, and appropriate provider terms.

## Engineering workflow

- Build each user-facing feature across the API, web, iOS, and Android in the same milestone. A milestone is not complete while one of those is missing.
- Keep changes small and within the requested milestone. Do not add a vendor, paid service, or cloud resource without approval.
- Treat `api/openapi.yaml` as the API contract once it is introduced. Keep generated clients and server handlers consistent with it.
- Add focused tests for new behavior, including authorization and agreement-version acceptance rules. Run the smallest relevant test suite, then report commands and results.
- Do not commit credentials, real customer data, or local environment files. Provide `.env.example` with placeholders instead.
- After completing and validating a requested unit of work, create a focused git commit as requested by the project owner. Do not rewrite existing history.
- The GitHub repository is `jonjojones/combinado`. Keep it private.
- Push after every commit and after every merge (standing authorization from the project owner, 2026-12-16).
- A branch may be deleted, locally and on GitHub, once it is merged into `main` and that merge is pushed. Do not delete unmerged work.
- Demo videos show the product's value to a viewer who has never seen it (project owner, 2026-12-16). Record one with a background agent once the core loop works (create, invite, review or change, accept; normally end of Stage 2) and again when Stage 4 adds follow-through. Use the actual running apps seeded with realistic, fictional pt-BR data and tell one relatable story from both people's sides. Do not make videos of foundations or health screens, do not use real people's data, and do not present features that are not built as working. Save under `demos/`.
