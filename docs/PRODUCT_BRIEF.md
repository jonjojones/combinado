# Product documentation

**Working name:** Combinado, not cleared for public use (D1)
**Market and language:** Brazil, `pt-BR`
**Updated:** 2026-12-22, for the platform vision (D26)

## The product

Combinado helps two people turn what they agreed into a record both can read, accept, follow and change.

Each finished agreement leaves something useful behind: a confirmed contact, a completed job, an item that changed hands. Over time those records become a digital identity, a reputation and an ownership history that the person controls and can take elsewhere.

**Agreements are why people arrive. The records they build are why they stay.**

## The four parts

| Part | Question it answers | First useful version | Long-term goal | Never |
|---|---|---|---|---|
| **Agreements** | What did we agree? | Works today: draft, invite, accept, change | Track, complete and close any everyday agreement | Lend, move or hold money |
| **Combinado ID** | Who are you? | A private profile you can share by link | A reusable login that other services accept | Claim to be an official ID |
| **Combinado Score** | What have you done? | Counts of what both people confirmed | A portable reputation, by context | One number that judges a person |
| **Combinado Assets** | What do you have? | A private list of your things | Item history that follows the item when it is sold | Claim to prove legal title |

One account covers all four. Nobody chooses between a "personal" and a "professional" account.

## Why agreements come first

People will not set up a digital identity with nothing to use it for. An agreement gives them a reason today, and it involves a second person who can confirm what happened. Without that second person, every record is only a claim.

This also sets the order of work. If invited people do not answer, none of the other parts has anything to build on.

## Risks taken on with this vision

The repository's own research ([identity, score and ownership report](<../reports/Digital identity score and ownership.md>)) advised against these three goals. The owner chose them on 2026-12-22 with that known. The objections still shape the design:

| Objection in the research | How the plan responds |
|---|---|
| The government already runs gov.br for over 180 million people and does not let private companies use its login | Complement it. Offer a private profile and confirmed history, which gov.br does not |
| Reputation that moves between platforms has mostly failed, because nobody relied on it | Stage 11 needs a named partner that will use it before it is built |
| If lenders, employers or landlords use a score, credit-bureau and consumer law may apply | No single number. Terms forbid those uses. Nothing runs on real data before counsel signs |
| A record in an app does not transfer ownership | Every item record says what it is: something stated, documented or confirmed by two people |
| Real people paid to lie can beat any reputation method | Show counts and different people, not a verdict. Limit repeated partners |

## Who it is for

1. **Someone making an everyday agreement (18+).** A repair, a sale between neighbours, a borrowed tool, a shared cost, a favour.
2. **The person they invite.** Answers on the phone's browser. No install, no payment, no profile.
3. **Independent workers.** The first group to recruit, because they make agreements often and may pay for tools. They use the same product as everyone else.

Demand is not proven yet. No real invitation has been sent.

## Main journeys

### 1. Make an agreement (built)

1. Ana writes what was agreed, how they will know it is done, a date and an optional amount.
2. She reviews it, accepts it and gets a link to share however she likes.
3. Bruno opens the link. A notice explains that opening is not accepting. He confirms his email with a code.
4. He reads the terms and accepts, declines, proposes a change, blocks or reports.
5. The agreement is active when both have accepted the same version.

### 2. Follow it through (Stage 4)

1. The agreement lists items: a task, a delivery, a payment, something to give back.
2. Either person says an item is done. It counts only when the other confirms.
3. If they disagree, the app shows both sides neutrally and stops reminders.
4. Both confirm the agreement is complete, or both agree to cancel it.

### 3. Share who you are (Stage 7)

1. Ana chooses what a link shows, for example her name and "contato confirmado".
2. She shares the link or a QR code before meeting a buyer.
3. The link expires, and she can turn it off at any time.

### 4. Sell a used phone (Stages 7 and 8)

1. Rafael adds his phone to his items, with the receipt.
2. He creates a sale agreement that names the phone. The buyer accepts.
3. After handover and payment, both confirm the agreement is complete.
4. The phone moves to the buyer's items. Rafael keeps a record of the sale. His notes and receipt do not go with it.
5. If either turned on their history, the sale can count there.

### 5. Show your work (Stage 9)

1. Maria turns on her service history.
2. From then on, services both people confirm are counted.
3. She shares: "48 serviços concluídos com 32 pessoas".

## Principles

- **Friendly first.** Plain words, no threats, no suspicion.
- **Both sides see the same thing.** Same version, same status.
- **Nothing is assumed.** Silence is never acceptance, completion or confirmation.
- **Say how we know.** Every fact is labelled as stated, confirmed by the other person, or checked by a provider.
- **Private until shared.** Each share says what it shows, to whom and until when.
- **No record is not a bad record.** New people are "novo por aqui", never zero.
- **Free where it matters.** Answering, your own records, export, corrections, blocking and reporting are always free.

## What each stage adds

| Stage | People can | Status |
|---|---|---|
| 0-2 | Create, invite, accept, change, decline, block, report | Built; not deployed |
| 3 | Export, close their account, get help with reports. First beta | Next |
| 4 | Track items, confirm completion, get reminders, attach evidence | Planned |
| 7 | Have a profile and share it; optionally have a document checked | Planned |
| 8 | List items, lend them, transfer them through an agreement | Planned |
| 9 | Turn on and share their history | Planned, after legal sign-off |
| 10 | Take a signed credential elsewhere | Planned |
| 11 | Log in to other services with Combinado | Planned, needs a partner |
| 5 | Get help from AI to write a draft | Optional |
| 6 | See their private reliability estimate (design B) | Optional, after legal sign-off |

Details and acceptance tests are in the [implementation guide](IMPLEMENTATION_GUIDE.md).

## Screens

Home has four areas, each shown only when its stage is on: **Combinados**, **Perfil**, **Meus itens**, **Histórico**. With only agreements on, there is no tab bar.

"Novo combinado" starts with one question, **O que vamos combinar?** (D33):

| Choice | Starts with | Template ID |
|---|---|---|
| Trabalho ou serviço | Task items, optional payments | `servico` |
| Compra ou venda | One delivery, one payment, optional item from "Meus itens" | `venda` |
| Despesa compartilhada | Payment items | `despesa` |
| Objeto emprestado | One return item with a date | `objeto` |
| Outro combinado | Blank | none |

The specification's "Compromisso financeiro" choice is left out: a money-only agreement is a loan in practice. Fixed instalments for a sale or a job are payment items, with no interest or late fees.

## Words we use

An automated test already refuses some of these phrases in the app's copy (`packages/shared/fixtures/prohibited-claims.json`).

| Do not write | Write |
|---|---|
| identidade verificada | Documento conferido por {provedor} em {data} |
| ID oficial, RG digital | Perfil Combinado |
| proprietário, prova de propriedade | Com você desde {data} |
| confiável, nota, pontuação ruim | 12 combinados concluídos com 9 pessoas |
| empréstimo, devedor, cobrança | Objeto emprestado; pagamento combinado; aguardando confirmação |
| pagamento verificado | Pagamento confirmado por {nome} |
| assinatura digital, validade jurídica | Aceite registrado |
| sem histórico (as a warning) | Novo por aqui |

"Combinado Score" is the internal name. In the app the area is called **Histórico**, because "score" suggests credit. The owner may choose otherwise (D29).

## How it makes money

| Part | Paid | Always free |
|---|---|---|
| Agreements | Higher volume, templates, branded documents | Answering, records, export, safety |
| ID | The cost of a document check | Profile and sharing |
| Assets | Extra storage, warranty reminders | A basic list and transfers |
| Score | Professional profile page | Your own history and corrections |
| Connect | Partner API use | The person's consent and revocation |

Paying never changes a fact, a count or how someone appears. Personal data is never sold. Prices are not decided (D16).

## How we know it works

These are the project's earlier proposals, to be fixed before the data comes in. They are not forecasts.

| When | Measure | Continue if |
|---|---|---|
| Stage 3 beta | 200 real, consented invitations | At least 65% answered within 72 hours and 35% accepted by both |
| Stage 4 | Items due | At least half answered by both people |
| Stage 4 | Creators after 60 days | At least 30% make another agreement |
| Before billing | A real paid offer to 100 active creators | At least 15 pay |
| Stage 7 | Profile links | People share them without being prompted |
| Stage 11 | A partner's use of a credential | A partner says in writing what check it replaces |

The specification's own targets were a draft in under 60 seconds, 60% acceptance and 15% of invited people creating an agreement within 30 days. Treat them as hopes until the beta gives real numbers.

## Not doing

- Holding, moving, guaranteeing or lending money, and matching lenders with borrowers.
- Interest, late fees, or an agreement kind for loans.
- Public debtor lists, a public search for people, or a single trust number.
- Storing CPF, document images or face data.
- WhatsApp Business messages or bots.
- Vehicles, real estate and anything else with an official registry.
- Blockchain, tokens or NFTs.
- AI that accepts, sends or changes an agreement.

## Still open

- The public name. A similar app, "Combinado: Orçamento e Recibo", reached the Brazilian App Store on 2026-12-08.
- Legal review of agreement wording, retention, the history feature and identity checks.
- The email provider, hosting and pricing.
- The proposed decisions D29-D36 in [DECISIONS.md](DECISIONS.md).
