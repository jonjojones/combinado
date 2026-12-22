# Owner decisions

Approved by the project owner on 2026-12-16. Rationale and evidence: section 7 of the [research report](<../reports/Informal agreements app in Brazil.md>). These do not replace legal review: counsel still answers the schema questions listed there.

| ID | Decision |
|---|---|
| D1 Name | Use neutral internal IDs (bundle ID, package, module, database, schemes). The public name and domains come from configuration and are chosen after trademark clearance. |
| D2 Viewing | No account is needed. A notice screen comes first, and a one-time code to the invited channel is required before full terms are shown. |
| D3 Block | Each invitation is bound to a creator-supplied phone or email. Blocks use a keyed identifier of that channel. Promise to block platform invitations and notifications only. |
| D4 Forwarded links | Anyone holding a link may report privately or say "not me" locally. A state-changing decline or a durable block requires channel control, without an account. |
| D5 Offers | Withdrawn, expired and superseded are explicit states and events, with binding-moment text. A 14-day link and 30-day purge are starting values for counsel to confirm. |
| D6 Deletion | Events contain no personal data. Content is erasable, digests are keyed, and content restriction is separate from versioning. Counsel sets retention periods. |
| D7 Verification | Provider adapters. Email or passkey for returning users, metered and rate-limited SMS for phone-bound invitees. Each vendor needs separate approval. |
| D8 Participants | Two participants in v1. No category or user type: an optional template ID only. |
| D9 Logs | Capture IP and source port at the edge and store access logs apart from product events. Hosting must support this. |
| D10 CPF | None in v1. Reminders are not payment demands. |

Decisions D11-D20 in the report are open, except D19 and the payment-exclusion and gate-order parts of D20, which are applied in [SCORING.md](SCORING.md).

## Identity, score and ownership

Approved by the project owner on 2026-12-16, after the [digital identity, score and ownership research](<../reports/Digital identity score and ownership.md>). Only the decisions below are adopted; that report's other recommendations are not.

| ID | Decision |
|---|---|
| D21 Digital ID | **Superseded by D26.** Becoming a default or established digital ID is not a goal and must not be claimed. |
| D22 Score as a standard | **Superseded by D26.** Becoming a widely accepted trust or score standard is not a goal and must not be claimed. |
| D23 Proof of ownership | **Superseded by D26.** Proving, registering or transferring ownership of things is not a goal and must not be claimed. |
| D24 Own your records | People owning their records is a goal: access and control of their own records, with free export. It does not override the other participant's rights or lawful retention. |
| D25 Score B | Design B stays as approved in [SCORING.md](SCORING.md), including its shareable positive tier and its legal gate. The report's recommendations to park it or replace that tier are not adopted. |

## Platform vision

Approved by the project owner on 2026-12-22, after being shown that the platform specification contradicts D21-D23.

| ID | Decision |
|---|---|
| D26 Platform vision | Combinado's long-term product is a voluntary digital identity, a portable reputation and an ownership record, built on agreements. This reverses D21, D22 and D23 as goals. The specification's own limits still apply: Combinado is not an official identity issuer, credit bureau, property registry or financial intermediary, and must not claim to be one. |
| D27 Four clients | API, web, iOS and Android keep shipping together. The specification's "PWA first, postpone native" is not adopted. |
| D28 Existing stack | Go, Next.js, SwiftUI, Jetpack Compose and PostgreSQL stay. The specification asks for SvelteKit, Workers and Supabase only for a new project, and says to preserve an existing stack. |

D1-D20, D24 and D25 are unchanged. The legal gate in [SCORING.md](SCORING.md) is unchanged.

## Proposed, waiting for the owner

The new documents are written as if these were approved. **An agent must not build a row's work until the owner confirms it.** "Needed before" says when that is.

| ID | Proposal | Why | Needed before |
|---|---|---|---|
| D29 Two scores | The shareable "Combinado Score" is factual history by context: completed agreements, different people, items on time. It is never one number. Design B stays private and separate | The specification asks for facts in context. D25 keeps B. Both can stand if they are different things | Stage 9 |
| D30 Identity check | An approved provider checks the document. Combinado stores only the result, provider, method and dates. Never required to answer an invitation | Level A2 needs a provider, and D10 keeps CPF out of our database. The provider will still see CPF, so counsel must agree | Stage 7, slice 4 |
| D31 Handles | One changeable handle per account. A released handle is never reused. Profiles start private | A reused handle would let someone inherit another person's trust | Stage 7 |
| D32 Serial numbers | Keep a keyed fingerprint and the last 4 characters, never the full serial or IMEI | Finds duplicates without holding a list of people's devices | Stage 8 |
| D33 Kinds of agreement | The "O que vamos combinar?" picker sets the optional template ID. There is no category, and no money-only kind | Keeps D8 and the no-lending rule | Stage 4 |
| D34 Beta order | Later stages may be built behind flags at any time. They open to real users only after the Stage 3 beta meets its response gate | No real invitation has been answered yet, and every pillar depends on that | Opening Stage 7 |
| D35 Completion | An agreement is complete only when both people confirm it. Silence never completes anything | Same rule as acceptance | Stage 4 |
| D36 Database roles | The API connects with a role that owns nothing and cannot disable triggers. Row-level security is not added | No client reaches the database. A weaker role protects history better than policies the owner can bypass | Stage 3 |
