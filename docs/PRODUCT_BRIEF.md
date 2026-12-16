# Product brief

**Status:** Product direction for discovery and implementation planning
**Working name:** Combinado (not cleared for public branding)
**Primary market:** Brazil
**Primary language:** Brazilian Portuguese (`pt-BR`)

## Product in one sentence

Help people turn informal promises into shared, understandable agreements that both sides can review, accept, track, and update without making the process feel adversarial.

## Problem and positioning

People already negotiate through messaging apps and transfer money through Pix, but a payment receipt or chat thread may not clearly capture what was promised, by whom, and when. Combinado should make the agreement and its follow-through easy to understand while helping preserve trust.

Position around clarity, convenience, and avoiding misunderstandings—not suspicion, debt collection, or legal threats. The product is not an electronic-signature vendor and must not imply that every record is automatically enforceable.

Possible positioning from the supplied brief: “A palavra continua tendo valor.” Treat this as a direction, not approved brand copy.

## Initial users and use cases

1. **Any adult (18+) making an everyday agreement with someone else:** favors, tasks, jobs, shared responsibilities, borrowed items, events, shared costs, or anything else two people agree on.
2. **Invitees:** review and respond to an agreement through a mobile web link, without paying or installing an app.

Owner decision (2026-12-16): the product is social agreements between any people. It is not a lending or borrowing app, moves no money, and does not separate individual from professional use. Demand remains a hypothesis, not independently validated.

## Core user journey

1. A creator describes the arrangement using a guided form.
2. The creator reviews a clear summary and sends an invitation link.
3. The other participant opens a mobile-friendly page, reviews the exact terms, and accepts, declines, or proposes a change, and can block or report the sender.
4. The creator reviews any proposed change. Both sides explicitly accept the same version before it becomes active.
5. Participants record agreed milestones, payment evidence, and completion.
6. Any later change is proposed as a new version; the original terms and history remain available to authorized participants.

## Product principles

- **Friendly by default:** plain language, respectful reminders, no adversarial or intimidating framing.
- **Shared understanding:** show the same current version and status to every authorized participant.
- **Low friction:** an invitee can participate on the web without installing an app or subscribing.
- **Explicit consent:** no inferred acceptance, hidden term changes, or automatic agreement creation from AI.
- **Privacy by default:** private agreements stay private; identity and evidence collection are proportionate to the use case.
- **Native mobile is a first-class product:** ship usable iOS and Android apps, not only a website in a webview.

## Scope boundaries

### Initial product scope

- Account access and profile basics.
- Create, review, share, and accept a structured agreement.
- Agreement versions, proposed amendments, and participant activity history.
- Simple obligations such as a payment, task, or milestone.
- Mobile web invitation and acceptance flow.
- Decline, block, and report, with or without an account.
- Responsive web app installable as a PWA, plus native iOS and Android clients.
- Basic notification/reminder capability behind provider interfaces.
- Export and account/data deletion flows designed with legal review.

### Explicitly out of scope until separately approved

- Holding or moving funds, Pix initiation, repayment guarantees, lending, borrower matching, or credit underwriting.
- Public trust scores, debtor blacklists, social feeds, or public agreement histories.
- Proprietary facial recognition, blockchain, or native wallet.
- Claims that a phone number proves legal identity, or that an in-app acceptance is always an enforceable title.
- AI acceptance or automatic modification of terms.
- WhatsApp Business features or any WhatsApp messaging integration, official or unofficial.

## Monetization direction

Owner decision (2026-12-16): subscriptions, documentation, and other professional tools. Invitees can always review and respond for free. Prices, plan contents, and billing providers are not yet decided.

## Open decision: reputation

The owner wants a proprietary reputation score. The [proposed design](SCORING.md) awaits owner approval and legal review. Until the owner decides, the existing prohibitions on public trust scores, credit scores, debtor lists, and default public ratings apply.

## Validation hypotheses

The supplied strategy suggests targets such as agreement creation in under 60 seconds, strong invitee acceptance, repeat usage among professionals, and willingness to pay. These are experiment hypotheses, not established benchmarks. Validate the specific cohort, denominator, measurement window, and privacy impact before using them as launch gates.

## Naming

The supplied brief flags an existing Brazilian product with a similar name. Do not use the name in public app-store listings, domains, or paid marketing until trademark, company-name, and domain clearance has been completed.
