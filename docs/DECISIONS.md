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
| D21 Digital ID | Becoming a default or established digital ID is not a goal and must not be claimed. |
| D22 Score as a standard | Becoming a widely accepted trust or score standard is not a goal and must not be claimed. |
| D23 Proof of ownership | Proving, registering or transferring ownership of things is not a goal and must not be claimed. |
| D24 Own your records | People owning their records is a goal: access and control of their own records, with free export. It does not override the other participant's rights or lawful retention. |
| D25 Score B | Design B stays as approved in [SCORING.md](SCORING.md), including its shareable positive tier and its legal gate. The report's recommendations to park it or replace that tier are not adopted. |
