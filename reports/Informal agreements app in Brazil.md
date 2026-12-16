# Build the record, prove people respond

**Verdict: build it, conditionally and narrowly. Start Stage 0 now, settle the decisions in section 7 before freezing the Stage 1 schema, and do not yet treat this as a proven business.** The product worth building is a low-data, two-sided record of an everyday agreement: both adults accept the same version, can change it only by accepting again, can both confirm what happened, and can decline, block or report without installing anything. The research found real pain around money and paid work, very thin evidence for other everyday agreements, and no evidence that Brazilians will open such a link or pay for the service. Similar products already exist and have little visible traction, so features alone are not a moat. Four things can kill it: invitees who do not respond, use too infrequent to support a subscription, verification and support costs that exceed revenue, and a legal, store or safety failure. The plan needs changes to invitation binding, deletion, beta gates, verification economics and naming. The approved reputation score also needs correcting before anyone implements it, because **its reference code breaks the rule that disputes never change a score**.

*As of 2026-12-16. This is product and engineering research, not legal advice.*

> **Update after this report was written:** the score bug in Finding 6 and D19 was reproduced and fixed in `e59a078`. The same commit excludes payment promises and fixes the circular gate, both from D20. The rest of D20 and the legal disagreement remain open.

## Executive summary: seven findings decide the plan

**Finding 1: the pain is real in places, and demand for this tool is unproven.** In 2024, 15.6% of Brazilians aged 15+ borrowed from family or friends [Fact] ([World Bank Findex](https://api.worldbank.org/v2/country/BRA/indicator/fin22b?format=json&source=28)), and 4.80 million self-employed people work in project-type trades [Fact, computed in the notes] ([IBGE microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)). Neither figure measures willingness to write an agreement down, accept a link or pay.

**Finding 2: the idea is no longer new.** Selado already offers general agreements in pt-BR, shared by link, with locking, block and report, at R$14.90/month [Verified listing; features are vendor claims] ([App Store](https://apps.apple.com/br/app/id6838045661), [Google Play](https://play.google.com/store/apps/details?id=br.com.infinidinapps.selado&hl=pt_BR&gl=BR)). The unproven opening is what happens after acceptance, combined with being safe to receive [Inference].

**Finding 3: the invitee decides whether this works.** The creator gets clarity and proof. The invitee gets an obligation from an unknown domain, in a country where 67% fear scams and only 42% trust themselves to spot one [Survey] ([TI Inside on GASA](https://tiinside.com.br/19/11/2026/brasil-esta-entre-os-tres-paises-com-maior-exposicao-diaria-a-golpes-aponta-gasa/)). Response to a real invitation is the first business gate.

**Finding 4: removing WhatsApp Business changes the economics.** The GTM model assumed WhatsApp verification at R$0.035 a message. Twilio SMS costs about R$0.35 before gross-up [Fact: list prices] ([Meta](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing), [Twilio](https://www.twilio.com/en-us/sms/pricing/br)). Recomputed for this report, **SMS-only verification turns the base case from +R$10.60 to −R$7.21 per payer-month** [Inference on assumed volumes]. An email-only-primary design gives +R$14.04 with weaker attribution. The likelier mix, half of codes by SMS to invitees' phones, gives only +R$3.41 and **does not cover replacing churned payers**.

**Finding 5: several legal choices belong in the first schema.** These are offer expiry and withdrawal, exact-version acceptance with a method clause, erasable content beneath append-only events, a content-restriction state, no interest fields and source-port capture for access logs. The port rule is new in 2026 [Settled text] ([Decreto 12.975](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html)).

**Finding 6: score design B is neither legally cleared nor correctly implemented.** The legal notes found a clear path only for a private, positive, fact-only record and advised against numbers, tiers, misses and payment data. B has a number, a tier and negative inputs, and does not exclude kept-or-missed outcomes on payment promises. Local testing for this report also showed that a dispute from an existing counterparty raises or lowers B's score in the current [simulation code](../tools/scoring-simulation/sim2.py).

**Finding 7: the working name is unsafe to launch.** An app called “Combinado: Orçamento e Recibo” reached the Brazilian App Store on 2026-12-08 in an overlapping category [Verified] ([App Store](https://apps.apple.com/br/app/id6843219929)). A close-concept product also redirects to a near-identical domain.

### Agree these four gates

| Gate | When | Continue if | Otherwise |
|---|---|---|---|
| A. Design | Before Stage 1 schema freeze | Decisions D1-D10 are made and counsel has answered the schema questions | Keep building only Stage 0 |
| B. Pain and trust | Alongside Stage 0 | Interview and link-trust tests pass (section 9) | Change acquisition situation or invitation before adding features |
| C. Response | Private beta after Stage 3, once every Beta blocker is closed | At least 65% respond within 72 hours and at least 35% of invitations reach mutual acceptance [proposed thresholds] | Fix trust; do not scale or buy acquisition |
| D. Payment and repeat use | After Stage 4, before building billing | People repeat and pay real money [proposed thresholds in section 9] | Test packs or annual pricing, or stop the paid business |

### How to read the evidence labels

The six research notes used different label systems, so their letters are spelled out here. A label describes the evidence, not how important the claim is.

| Label | Meaning |
|---|---|
| Fact, Verified | Read in a primary source or observed directly. For a listing or price, this verifies what is published, not that it works or is paid |
| Vendor claim | A company's statement about itself |
| Survey | Self-reported answers, not observed behavior |
| Secondary, Reported, Third party | Press, community or other indirect source |
| Search, Snippet, Unverified | The original was not read. Not established |
| Extract | Primary page read through an automatic extractor |
| Settled text, Case law, Guidance, Contested | Legal text, decision, regulator guidance or open question. “Settled” covers the wording, not its application |
| Local | Observed or executed on the owner's machine |
| Inference, Assumption | Judgment or invented model input |

## 1. Money and paid work hurt; demand for a record is unproven

### The population is large and the proven need is narrow

Brazil had **26.13 million self-employed workers in August-October 2026, 18.88 million of them without a CNPJ** [Fact] ([IBGE](https://servicodados.ibge.gov.br/api/v3/agregados/6320/periodos/202610/variaveis/4090?localidades=N1%5Ball%5D&classificacao=11913%5Ball%5D)). That total overstates the market, because drivers, shopkeepers and farmers rarely negotiate scoped jobs with individuals [Inference]. The relevant core is 3.64 million people in construction, installation and repair, 0.51 million in events and creative work and 0.65 million knowledge freelancers. Median self-employed income is about R$2,000 a month, so a R$20 subscription takes roughly 1% of it [Fact for income; Inference for burden] ([IBGE microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)).

MEI counts are not user counts, and they disagree by definition: 17.50 million enrolled [Fact, republished] ([Negócio Certo](https://negociocerto.org/empresas-brasil-infografico/)), 17.08 million described as active by a compiler [Fact, via compiler] ([Fecomércio-MG](https://fecomerciomg.org.br/wp-content/uploads/2026/07/Estudo-sobre-o-MEI-2026.pdf)) and 13.76 million active in a count from open CNPJ data [Secondary] ([Waxi](https://www.waxi.com.br/retrato-empresas-brasil/numeros-do-mes)).

The sides overlap. **About 31% of adults live in a household with a self-employed person** [Fact, computed in the notes] ([IBGE microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)). That supports one account and one flow, since the painter is also a sibling and housemate. It does not prove that a client who accepts a painter's agreement will later create one with a relative [Inference].

Memory asymmetry is the strongest argument for the product. In a 2011 US convenience survey, only 8.0% of personal loans had an IOU and 39.9% had an agreed date. Lenders called 15.8% delinquent and borrowers 5.1%, and the two groups were not matched pairs [Fact: study read; US, non-representative] ([Dezső and Loewenstein](https://www.cmu.edu/dietrich/sds/docs/loewenstein/LendersBlindTrust.pdf)). The study suggests that writing down the date and method would help, without testing it. It is evidence for shared summaries, not a reason to build lending features.

Paid-job disputes cut both ways: forum cases describe clients who paid for abandoned work and workers and clients who disagree about what was completed [Anecdote] ([paid, no work](https://jus.com.br/duvidas/949292/pedreiro-recebeu-e-sumiu-da-obra), [disputed completion](https://jus.com.br/duvidas/186211/o-pedreiro-pode-me-processar)). **No credible national rate of scope disputes, no-shows or non-payment to individual providers was found.** A record helps with scope, stages and changes. It does little about fraud, bad workmanship or inability to pay [Inference].

For borrowed items, favors and chores, Brazilian evidence of wanting a record is close to absent. Only 1.5% of 2022 households included non-relatives, which limits a roommate thesis [Fact] ([IBGE Census](https://servicodados.ibge.gov.br/api/v3/agregados/9879/periodos/2022/variaveis/800?localidades=N1%5Ball%5D&classificacao=460%5Ball%5D)). The product can still accept these agreements. It should not budget on them.

| Situation | Pain evidence | Fit for an accepted version | Likely payer | Role at launch [Inference] |
|---|---|---|---|---|
| Installation, repair, small renovation | Anecdotal, high stakes | Strong | Provider | First acquisition test |
| Events and creative suppliers | Proxy data only | Strong, date-bound | Supplier | Parallel test |
| Knowledge freelance | Anecdotal and unverified | Strong | Freelancer | Supported, crowded |
| Shared housing, valuable borrowed item | Weak or none | Moderate | Almost nobody | Free examples |
| Chores, small favors | Weak or none | Poor, too formal | Nobody | Allowed, not marketed |
| Co-parenting | Intense, little Brazilian data | Plausible | Parents | Do not market without separate safety and legal review |
| Domestic work | Large workforce | Risky: can document an employment relationship ([LC 150](https://www.planalto.gov.br/ccivil_03/leis/lcp/lcp150.htm)) | Unclear | Do not market |

### The evidence against is substantial

**The free substitute already works.** 92% of internet users send instant messages and 75% use Pix online [Survey] ([TIC Domicílios 2025](https://cetic.br/media/docs/publicacoes/2/pt-br/20260511173151/tic_domicilios_2025_resumoexecutivo%20pt.pdf)), and a Santa Catarina appeal court upheld a sale agreed by message [Fact: decision reported] ([ConJur](https://conjur.com.br/2026-abr-28/negocio-fechado-por-aplicativo-de-mensagem-dispensa-contrato-formal/)). WhatsApp is the largest competitor. Audio is now its most-used feature at 80% [Survey] ([Opinion Box](https://blog.opinionbox.com/pesquisa-whatsapp-no-brasil/)), so the job is to turn a messy exchange into one summary that the other person confirms, in less effort than “manda aí por escrito” [Inference].

**Asking has a social cost.** In a 2025 survey, 57.5% said money and friendship do not mix [Survey, interested sponsor] ([Serasa](https://www.serasa.com.br/imprensa/dos-brasileiros-ja-se-arrependeram-de-ter-emprestado-dinheiro-a-um-amigo-revela-pesquisa-da-serasa/)). Experiments found that precision about trivial sums damages close relationships [Fact] ([Kim, Zhang and Norton](https://www.darden.virginia.edu/sites/default/files/inline-files/Pettiness-Kim-Zhang-Norton%284%29.pdf)), and that close friends prefer personal channels for requests [Fact] ([Indiana University on Park et al.](https://blog.kelley.iu.edu/2025/06/24/relationship-strength-influences-how-people-ask-for-repayment-research-finds/)). Reliable pairs feel no need to formalize, while strained pairs need it and refuse [Inference].

**Frequency is low and possibly falling.** Borrowing from family and friends, the best-measured informal agreement, fell from 24.7% in 2021 to 15.6% in 2024 [Fact] ([Findex](https://api.worldbank.org/v2/country/BRA/indicator/fin22b?format=json&source=28)). The widely repeated “41%” does not mean that 41% of Brazilians do not repay friends. It is the share of borrowers who still owed, with an unknown subgroup size and possibly debts not yet due [Survey] ([Jornal de Brasília on Datafolha](https://jornaldebrasilia.com.br/noticias/economia/67-dos-brasileiros-dizem-ter-dividas-financeiras-e-21-parcela-em-atraso-segundo-datafolha/)).

**Analogues have died.** Pigeon, a US friends-and-family loan recorder, says it reached about 100,000 users and still closed in 2025 because “Monetization was structurally difficult”, alongside fraud and compliance costs [Vendor claim; shutdown page observed] ([Pigeon](https://usepigeon.io/story)). Braid, which did move money, cited fraud, partner failure and fast churn in short-lived social uses [Fact: founder's account read] ([Braid post-mortem](https://amandapeyton.com/blog/2023/10/braid-is-dead-long-live-braid/)). Shake, a handshake-agreement app, was absorbed into a legal-plan business [Vendor claim] ([PR Newswire](https://www.prnewswire.com/news-releases/legalshield-launches-shake-by-legalshield-bringing-free-legal-forms-to-consumers-across-north-america-300303550.html)), and Docracy shut down [Fact] ([Docracy](https://www.docracy.com/shutdown)). Avoiding money movement removes one way to die and sharpens another, because it removes transaction revenue [Inference]. These cases are not a failure rate.

### Risks carried by decisions already made

These decisions stand. The contrary evidence is recorded once.

| Owner decision | Contrary evidence or cost | Mitigation within the decision |
|---|---|---|
| General agreements, one flow | “Any agreement” has no trigger moment or search intent, and no analogue that succeeded with a horizontal paid two-sided product was found [Inference]. Pigeon advises a [sharper wedge](https://usepigeon.io/builders) [Vendor claim] | Keep the product general, focus recruitment and examples on two situations, measure others by optional template |
| Not a lending app | The best-evidenced personal pain is money between friends, and users can still type a loan | No category, calculation or copy; judge risk by substance |
| Two native apps plus web/PWA, built together | About 1.5-2x client UI effort [unsourced estimate]. The decisive invitee step is web regardless, and [Play Instant ended](https://developer.android.com/topic/google-play-instant) in 2025 [Fact] | Small v1, rules and diffs on the server, shared fixtures |
| No WhatsApp Business | Costlier verification and weaker re-engagement of people without the app | Share sheet, email-first access, push. This also avoids a channel whose [policy](https://whatsappbusiness.com/policy/) prohibits debt collection |
| Subscriptions, documentation, professional tools | Use is episodic and free substitutes are strong | Payment test before billing, free access to one's own record |
| Score design B | No demand was found, and fear of being scored can depress acceptance [Inference] | Flag off, kept out of v1 marketing and revenue plans |

## 2. Competitors cover every piece, and few show traction

At least eight relevant launches, listings or localizations appeared in November-December 2026 alone, by the competitor researcher's count. Every two-sided general agreement app found with a public Google Play count sits in the 100+ bucket or lower. Installs are not active users, and this pattern fits both “too early” and “weak demand” [Inference].

| Product | Scope and offer | Invitee | After acceptance | Price | Traction seen | Threat and limit |
|---|---|---|---|---|---|---|
| **Selado** ([Play](https://play.google.com/store/apps/details?id=br.com.infinidinapps.selado&hl=pt_BR&gl=BR), [iOS](https://apps.apple.com/br/app/id6838045661)) | General pt-BR agreements, both stores, lock, PDF, block, report [Vendor claim] | No install, apparently an account | No tracking or change proposals advertised; collects both CPFs/CNPJs | 2 active free; R$14.90/month [Verified] | 1+ installs; 0 iOS ratings [Verified] | Closest verified rival |
| **iaccept** ([site](https://iaccept.com.br/)) | Informal agreements, negotiation, AI structuring [Reported from search index] | Web | Unknown | Listed as free [Reported] | Unknown; now redirects [Verified] | Wildcard, possibly first |
| **Handshake, PactLabs** ([Play](https://play.google.com/store/apps/details?id=com.pactlabs.handshake&hl=pt_BR&gl=BR)) | Broad templates, pt listing [Vendor claim] | Signing link | Tracking, attachments, reminders | R$33.99-119.99 per item [Verified] | 50+ installs [Verified] | Broadest; local-first and foreign |
| **Kontrak Social** ([Play](https://play.google.com/store/apps/details?id=com.kontrak.app&hl=pt_BR&gl=BR)) | Any promise [Vendor claim] | Both in app; can decline | Completion, photos, trust score | Not found | 100+ in over two years [Verified] | A score did not visibly drive growth |
| **Littlefinger** ([iOS](https://apps.apple.com/br/app/id6813000988)) | Casual promises in pt-BR [Vendor claim] | App and login | Mutual amendment and completion | R$2.90-6.90 items [Verified] | 0 ratings [Verified] | Closest mutual model; casual |
| **Tratelo** ([site](https://tratelo.com.br/)) | Service quotes [Vendor claim] | No account or install; accept, adjust, decline | Versions, diff, stages, provider-entered receipts | 2 free/month; R$19.90-49.90 | Unknown | Could generalize; one-sided account |
| **OLLI** ([site](https://olliorcamentos.online/), [Play](https://play.google.com/store/apps/details?id=online.olliorcamentos.app&hl=pt_BR&gl=BR)) | Quotes and work orders [Vendor claim] | Approval link | Receipts, reminders | 5 free/month; R$39-99 | 10+ installs [Verified] | Professional-tools rival |
| **Contrato: Com Provas Legais** ([listing](https://play.google.com/store/apps/developer?id=RCA+Solu%C3%A7%C3%B5es+Digitais&hl=pt_BR&gl=BR)) | Voice and blockchain “proof” [Vendor claim] | Unclear | Not advertised | 3 free; R$7.99/month | 5+ installs [Verified] | Overclaims; do not imitate |
| **Pactua** ([iOS](https://apps.apple.com/br/app/id6847090631)) | Freelance contracts [Vendor claim] | Signs on creator's phone | Receipts | R$14.90/month [Verified] | 0 ratings [Verified] | Not remote |
| **Trato Assinado, Quita** ([Trato](https://tratoassinado.com.br/), [Quita](https://www.quita-app.com/pt-BR)) | Loans only [Vendor claim] | Link | Two-sided payment confirmation | Per contract or subscription | [5+](https://play.google.com/store/apps/details?id=br.com.tratoassinado.app&hl=pt_BR&gl=BR) Trato installs; [1](https://apps.apple.com/br/app/id6832811091) Quita rating [Verified] | Outside scope; good mechanics |
| **Fazer Orçamento, Profissa** ([Fazer](https://play.google.com/store/apps/details?id=br.com.fazerorcamento&hl=pt_BR&gl=BR), [Profissa](https://play.google.com/store/apps/details?id=com.profissa.digital&hl=pt_BR&gl=BR)) | Quote suites | Link; Profissa takes change requests [Vendor claim] | Mostly one-sided | Per-item ranges | 500K+ and 10K+ [Verified] | Fast followers with distribution |
| **Autentique, ZapSign, gov.br** ([Autentique](https://www.autentique.com.br/planos), [ZapSign](https://zapsign.com.br/precos), [gov.br](https://www.gov.br/governodigital/pt-br/identidade/assinatura-eletronica)) | Document signature | Account rules vary | No obligation tracking found | 10 and 3 free/month; government service | Established | Cap what “proof” can charge |
| **Splitwise, tricount** ([Splitwise](https://play.google.com/store/apps/details?id=com.Splitwise.SplitwiseMobile&hl=pt_BR&gl=BR), [tricount](https://play.google.com/store/apps/details?id=com.tribab.tricount.android&hl=pt_BR&gl=BR)) | Shared costs | Group participation | Ledgers | Free or freemium | 10M+ each, global [Verified] | Do not build a running ledger |
| **WhatsApp, Pix receipt, screenshots** | The status quo | Already there | No single accepted state | Free | Near-universal | Largest threat overall |

Absence from an advertisement is not proof that a product lacks a feature, and no product was installed or tested. iaccept's destination was deliberately not opened, so “nobody does all of this” is **not proven**.

Table stakes are pt-BR, a link, no install for the invitee, explicit acceptance with a timestamp and locked version, a copy, examples and a useful free tier [Inference]. The combination not found in a verified general product is a no-account counter-proposal, non-monetary and monetary obligations confirmed by both sides, amendments after work starts, no CPF, and decline, block and report without an account. Review evidence supports the two-sided piece: a Fazer Orçamento user asked in October 2026 that client payments be visible to both client and provider [Verified review] ([Play](https://play.google.com/store/apps/details?id=br.com.fazerorcamento&hl=pt_BR&gl=BR)). Reviews also warn on paywalls: one user spent 40 minutes entering data before meeting a limit [Verified review] ([iOS reviews](https://itunes.apple.com/br/rss/customerreviews/page=1/id=6755940795/sortby=mostrecent/json)).

Banks and platforms can absorb parts of this. The Central Bank's reviewed 2027 Pix agenda contains no person-to-person agreement record [Verified] ([BCB](https://bcb.gov.br/content/estabilidadefinanceira/pix/Forum_Pix_Plenaria/20261126-Forum_Pix.pdf)). Meta's assistant reached Brazil in December 2026 [Reported] ([Painel Político](https://painelpolitico.com/whatsapp-fecha-para-ias-rivais-menos-no-brasil)), and “summarize what we agreed and remind us” inside the chat is the highest absorption risk. No evidence was found that Meta ships that today [Inference].

## 3. Version 1 is one small loop, safe to receive

The promise to test is **“O que foi combinado, claro para os dois lados.”** It is candidate copy, not cleared branding. Use *registro do combinado*, *aceite* and *comprovante enviado*. Avoid *assinatura*, *título executivo*, *validade jurídica garantida*, *identidade verificada* and *à prova de fraude*, and keep *cobrança*, *devedor* and *empréstimo* out of product and store copy.

Version 1 is **two participants, one flow and no AI**. Some research predates the owner's scope decisions, so its loan features, segment-specific layers and WhatsApp notification ideas are not carried forward. To pay for two native clients, this plan also moves three items the notes put in MVP to “next”: custom read-aloud, app lock and duplicate-as-draft [Inference].

Every user-facing test below must pass on **API, web/PWA, iOS and Android** before its stage closes. “Must” is proposed acceptance wording. Where it changes the [implementation guide](../docs/IMPLEMENTATION_GUIDE.md), it depends on the decisions in section 7.

### Stage 0: foundation

| ID | Feature | Testable wording |
|---|---|---|
| 0.1 | Four runnable components | From a clean checkout, documented commands must start API and PostgreSQL, and web, iOS and Android must each display the API health result |
| 0.2 | Contract | One OpenAPI file must generate Swift, Kotlin, TypeScript and Go that compile and decode the same golden fixtures |
| 0.3 | PWA shell | The web shell must install, and tests must find no token, agreement or evidence response in service-worker caches |
| 0.4 | Replaceable name | Display name, domain, bundle ID and package must come from configuration or neutral placeholders. No public asset may use the working name |
| 0.5 | CI | Formatting, types, tests and builds must run without deploying or needing production credentials |
| 0.6 | Redaction | A test sending a fake token, OTP and agreement body must find none of them in logs or error reports |
| 0.7 | Copy and parity | One pt-BR string source must feed all clients, with plural tests at 0, 1, 2 and 1,000,000 and a lint list of prohibited claims |

### Stage 1: domain, accounts and drafts

| ID | Feature | Testable wording |
|---|---|---|
| 1.1 | One draft form | A user must create, edit and list a draft with “quem, o quê, quando e como saber que terminou”, plus an optional fixed amount. “Sem data por enquanto” must be an explicit choice. No user type or loan category may exist |
| 1.2 | No calculations of debt | The schema and API must have no rate, interest, penalty, index or accrual field. Money must be integer centavos plus currency |
| 1.3 | Immutable versions | Every attempt to mutate a sent version must fail. A change must create a successor that inherits no acceptance |
| 1.4 | Offer states | Draft, sent, declined, withdrawn, expired, superseded and active must have tested transitions. Silence, viewing and login must never activate |
| 1.5 | Acceptance evidence | An acceptance must store participant, exact version, method-clause version, server time, channel-control result, who supplied the channel and keyed digest, and never the OTP |
| 1.6 | Adults | Both participants must affirm 18+ before accepting. Only boolean, time and text version are stored, with no birth date or document |
| 1.7 | Erasable history | Event records must hold no name, phone, amount or free text. A test must erase or restrict a payload without altering event order |
| 1.8 | Authorization | For every endpoint, a non-participant with a valid ID must receive a non-revealing denial |
| 1.9 | Account access | Sign-in must work through a replaceable provider adapter, allow paste and autofill, use platform secure storage and be described only as channel control |

### Stage 2: invitation, response and safety

| ID | Feature | Testable wording |
|---|---|---|
| 2.1 | Review and share | The creator must see the exact summary before sending, then share an opaque, expiring, revocable link through the OS share sheet |
| 2.2 | Safe opening | Previews must reveal no names, amounts or terms. A GET, scanner or prefetch must not consume the link, record a view or change state |
| 2.3 | Trust screen | Before any code, the invitee must see the self-declared sender, data notice, “abrir não é aceitar”, “é grátis”, and that no password, CPF, card or Pix is requested |
| 2.4 | Bound access | Full terms and acceptance must require control of the intended channel, with no install, profile or payment. A forwarded link alone must not disclose terms |
| 2.5 | Equal choices | “Concordo”, “Quero mudar algo” and “Não concordo” must have equal weight. “Não conheço”, block and report must remain visible. Declining needs no reason |
| 2.6 | Consent | Only an explicit POST after the review screen may accept. The method clause is a separate affirmation |
| 2.7 | Change proposal | Only one proposal may be open. It must show “o que muda” in plain sentences and then the full version. The prior active version must govern until both accept |
| 2.8 | Copy | After acceptance, both must be able to retrieve an identical free copy. Unaccepted exports must be marked “NÃO ACEITO” |
| 2.9 | Block | After a block, new invitations and notifications to that bound recipient must be prevented, including after cancel-and-recreate. A legal cancellation or withdrawal must still appear passively in the existing record |
| 2.10 | Report | A person without an account must report privately and receive an acknowledgment. The reporter chooses disclosure of content, and a reviewer records reason and appeal status |
| 2.11 | Abuse limits | Caps per creator, recipient and pair must hold across agreements. Reserved names for banks, government, police, courts and the product must be rejected. Pre-acceptance text must show no active link |
| 2.12 | Takedown | A reviewed restriction must hide content while keeping a truthful event and never substitute new terms |
| 2.13 | Comprehension | Critical flows must work with 200% text, screen readers and without color cues. Moderated users must explain back who, what and when |
| 2.14 | App links | Installed apps must open the invitation. An uninstalled app or different signed-in account must fall back safely without granting access |

### Stage 3: account lifecycle and internal distribution

| ID | Feature | Testable wording |
|---|---|---|
| 3.1 | Deletion | Both apps and a public web page must start deletion. A preview must state what is deleted, restricted or retained for the other participant, and why |
| 3.2 | Rights | A user must access, export and request correction or objection without rewriting an accepted version |
| 3.3 | Recovery | A recycled-number or channel-change test must not expose prior agreements through a phone code alone |
| 3.4 | Real devices | Signed builds must pass invite, fallback and the same end-to-end script on physical iPhone and low-end Android |
| 3.5 | Neutral notifications | Any notification must omit counterparty, amount and terms from lock-screen text |
| 3.6 | Disclosures | Privacy policy and both store forms must match one data inventory and an SDK audit |
| 3.7 | Review path | A store reviewer must complete the two-party flow with supplied test accounts and a live backend |
| 3.8 | Beta operations | Before real data, a test report, takedown, rights request and incident must each reach a named responder |

### Stage 4: follow-through

| ID | Feature | Testable wording |
|---|---|---|
| 4.1 | Shared timeline | Both must see the same dated tasks, milestones and fixed payments for the active version |
| 4.2 | Two-sided completion | “Informado” must become “confirmado” only when the other person confirms. Silence must never confirm |
| 4.3 | Payment record | Either side can report, and the recipient confirms or disputes. Corrections append. No Pix initiation and no “pagamento verificado” wording |
| 4.4 | Disagreement | “Em divergência” must show both accounts neutrally, pause reminders and offer correct, renegotiate, close or export |
| 4.5 | Renegotiate and close | “Propor nova data”, mutual completion and mutual cancellation must be available. A one-sided notice must be labelled as one-sided |
| 4.6 | Reminders | Opt-in, fixed templates only, participant-only, capped, with quiet hours and mute. Tests must prove suppression after paid claim, dispute, block, withdrawal and closure |
| 4.7 | History export | Both must export versions, acceptances and events free, with accurate status |
| 4.8 | Private evidence, last slice | Upload stays off until retention, deletion and store-classification checks pass. Then files must be size and type limited, participant-only, quarantined and redactable |
| 4.9 | Content-free metrics | Send, response, acceptance, repeat, confirmation, block and “me senti pressionado” measures must contain no text, names, amounts or tokens and must never feed a score |

Reminder evidence supports restraint. Trials found weak timing effects [Fact] ([Karlan et al.](https://www.povertyactionlab.org/sites/default/files/research-paper/316_74%20text%20messages%20Aug2013.pdf)), and a Brazilian card study found reminders cut late fees but raised overdraft fees [Secondary: excerpt] ([Medina](https://ideas.repec.org/a/oup/rfinst/v34y2021i5p2580-2607..html)). One note's sample reminder included the amount owed. The legal note advises against that, and this plan follows the legal note.

Plain language is core. 29% of Brazilians aged 15-64 are functionally illiterate [Fact] ([Agência Brasil on INAF](https://agenciabrasil.ebc.com.br/educacao/noticia/2025-05/tres-cada-10-brasileiros-sao-analfabetos-funcionais-0)), and a plain rewrite raised lower-literacy task success from 46% to 82% in a 50-person usability study from 2005 [Fact] ([NN/g](https://www.nngroup.com/articles/writing-for-lower-literacy-users/)). Safety is core for the same reason: an audit of 30 banking and payment apps found none stopped abusive memo text [Fact] ([Bellini et al.](https://www.usenix.org/system/files/usenixsecurity23-bellini.pdf)), and a Brazilian court has ordered damages for insults sent through Pix descriptions [Fact] ([Estado de Minas](https://www.em.com.br/emfoco/2026/06/16/um-homem-usa-pix-para-enviar-ofensas-a-ex-namorada-e-acaba-condenado-a-pagar-r-6-mil-por-danos-morais/)). No safety control can detect a coercer holding the other person's phone, so acceptance must never be marketed as proof of free consent [Inference].

### After v1

| Horizon | Feature | Trigger or reason |
|---|---|---|
| **Next** | Duplicate as draft, saved templates | Repeat creation is observed |
| **Next** | Paid branded documents, higher volume, client organization without contact sync | Real payment test passes; consumer-law review |
| **Next** | Read-aloud, visual timeline, app lock | Comprehension or safety testing shows need |
| **Next** | Record an arrangement already in progress | Creators arrive mid-agreement; acknowledgment wording reviewed |
| **Next** | Passkeys | Optional after first success, never required to accept |
| **Later** | Design B, Stage 6 | Reference corrected, flag off; written sign-off before real data |
| **Later** | AI drafting, Stage 5 | Privacy, transfer and ECA Digital assessment; human approves every term |
| **Later** | More than two participants, recurring agreements | Two-party retention; every-affected-person acceptance rule |
| **Later** | Widgets, shortcuts, receipt share extension | Usage justifies duplicated native work |
| **Later** | Supporter access, legal-help referral | Coercion and conflict-of-interest review |
| **Never** | Hold, move, guarantee or lend money; match parties for loans | Outside scope, regulated |
| **Never** | Loan category, interest, fines, collection routes or portfolios | Usury, abuse, store classification |
| **Never** | Public scores, debtor lists, people search, sold checks or improved standing | Harm, law, project rules |
| **Never** | WhatsApp Business features or bots | Owner decision |
| **Never** | Inferred acceptance, auto-confirmation, unilateral edits | Destroys the core promise |
| **Never** | Sexual-consent templates | Good2Go was [removed within days](https://www.slate.com/blogs/xx_factor/2014/10/07/good2go_shuts_down_apple_says_no_to_the_consensual_sex_app.html) [Secondary] |
| **Never** | Contacts, location, ads, free-text or escalating reminders | Privacy and harassment |
| **Never** | Charging invitees or locking someone's record, export or safety controls | Breaks trust and the invitation loop |

## 4. Law shapes the schema before it shapes the launch

### What acceptance is worth

An electronic click can form an agreement, because contracts need no special form unless the law requires one [Settled text] ([Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)). **It is not automatically an executive title, and if authenticity is challenged the burden falls on whoever produced the document** [Settled text] ([CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)). A method clause matters because MP 2.200-2 allows non-ICP methods that the parties admit [Settled text] ([MP 2.200-2](https://www2.camara.leg.br/legin/fed/medpro/2001/medidaprovisoria-2200-2-24-agosto-2001-391394-normaatualizada-pe.html)). The STJ has accepted non-ICP signatures through signature providers and weighs the number and nature of authentication factors [Case law] ([REsp 2.150.278](https://processo.stj.jus.br/SCON/GetInteiroTeorDoAcordao?dt=&num_registro=202402128921)). No decision was found that treats a record-keeping app as such a provider. Omitting CPF preserves validity but weakens attribution and makes suing the right person harder [Inference].

### Loans and consumer rules follow facts, not labels

Removing the loan category does not remove loan law when a user types one. Interest between individuals appears to remain limited by the usury decree [Settled decree text; the 2024 carve-outs are Unverified in primary text] ([Decreto 22.626](https://www2.camara.leg.br/legin/fed/decret/1930-1939/decreto-22626-7-abril-1933-503405-normaatualizada-pe.html)), and how to measure “twice the legal rate” after the 2024 reform is disputed [Contested] ([Migalhas](https://www.migalhas.com.br/depeso/465275/taxa-legal-de-juros-teto-variavel-taxa-zero-e-autonomia-privada)). No calculator is safer than a validator. The SEP regime covers funds collected and directed after negotiation on a platform [Settled text] ([CMN 5.050](https://www.bcb.gov.br/api/conteudo/app/normativos/exibenormativo?p1=RESOLU%C3%87%C3%83O%20CMN&p2=5050)). A recorder without money or matching appears to fall outside it [Inference; counsel to confirm].

Likewise, having no professional mode does not switch off the CDC. A habitual provider serving an end client is a supplier, with quote, information, collection and, in some cases, seven-day withdrawal duties. Article 42-A requires the supplier's name, address and CPF or CNPJ on debt-collection documents [Settled text] ([CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)). Whether a neutral app reminder is such a document is unresolved.

### Privacy, minors and platform duties

The app is at least a controller under the LGPD for its core processing, even where its users act privately [Inference]. Deletion rights, the Marco Civil's exclusion right and a counterparty's legitimate copy collide unless content is erasable by design [Settled text; the resolution is Inference] ([LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html), [Marco Civil](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html)). The only adequacy decision listed for international transfers is the European Union's, and the United States is not listed [Settled text] ([ANPD](https://www.gov.br/anpd/pt-br/assuntos/assuntos-internacionais/international-affairs)). Cloud, SMS, email, push and crash vendors each need a transfer check.

ECA Digital has applied since 2026-03-17 to services directed at minors or likely to be accessed by them [Settled text] ([Lei 15.211](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)). A closed adult agreement ledger has a credible out-of-scope argument, but an 18+ label does not decide it. ANPD guidance presumes natural-language generative systems are likely-access [Guidance] ([providers' guide](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file)), so **AI drafting could change the legal perimeter of the whole product**. The AI bill, PL 2338, is not law as of this date [Settled status] ([Câmara](https://dadosabertos.camara.leg.br/api/v2/proposicoes/2487262)).

### Requirements and what each blocks

**Development** blocks the schema or code of the affected capability. **Beta** blocks any test with real people's data, internal staff included. **Public launch** blocks general availability. These stages are risk judgments, not statutory deadlines. The evidence label refers to the premise, and the product response is Inference.

#### Blocks development

| ID | Requirement | Premise | Source |
|---|---|---|---|
| L1 | Offer, expiry, withdrawal, counter-offer and binding-moment semantics | Settled text | [CC 427-434](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html) |
| L2 | Exact-version attribution and separate method clause | Settled text | [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html), [MP 2.200-2](https://www2.camara.leg.br/legin/fed/medpro/2001/medidaprovisoria-2200-2-24-agosto-2001-391394-normaatualizada-pe.html) |
| L3 | Adult-capacity attestation and report-a-minor path | Settled text | [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html) |
| L4 | No loan workflow, interest, penalties or automatic increases | Settled text; ceiling Contested | [usury decree](https://www2.camara.leg.br/legin/fed/decret/1930-1939/decreto-22626-7-abril-1933-503405-normaatualizada-pe.html) |
| L5 | Payment claim, confirmation, quittance and debt acknowledgment kept distinct | Settled text | [CC 202, 320](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html) |
| L6 | Minimal invitee data, first-screen notice, objection and expiry | Settled text | [LGPD 6, 9, 10](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) |
| L7 | Erasable payloads, retention classes, holds and security by design | Settled text; shared-record application Contested | [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) |
| L8 | Content restriction separate from version mutation | Settled text; reach Contested | [Decreto 12.975](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) |
| L9 | Edge design that can capture IP and source port separately | Settled text | [Decreto 12.975, art. 15-A](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) |
| L10 | Decline without penalty; block and report data model | Settled text; application Inference | [LGPD 21](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html), [Decreto 12.975](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) |
| L11 | No public reliability aggregates or negative history; isolate B from production signals | Settled text; application Inference | [CDC 42-43](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html), [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) |
| L12 | No external AI until its separate privacy, transfer and ECA assessment | Guidance and platform rule | [ANPD](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file), [Apple 5.1.2(i)](https://developer.apple.com/app-store/review/guidelines/) |

#### Blocks beta

| ID | Requirement | Premise | Source |
|---|---|---|---|
| B1 | Legal-basis map, processing record, invitee balancing test, privacy notice | Settled text | [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) |
| B2 | Vendor inventory and international-transfer mechanisms | Unverified in primary text (extracted) | [ANPD Res. 19](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/resolucao-cd-anpd-no-19-de-23-de-agosto-de-2024) |
| B3 | Three-business-day incident runbook and five-year incident register | Settled text | [ANPD Res. 15](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/documentos/rcis___anonimizado_final_ocultado_2_parte3.pdf/@@display-file/file) |
| B4 | Working privacy and rights channel, manual export and deletion | Settled text | [LGPD 18-19](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) |
| B5 | Six-month access logs, staff-access inventory and automatic expiry | Settled text | [Marco Civil](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html), [Decreto 8.771](https://www2.camara.leg.br/legin/fed/decret/2016/decreto-8771-11-maio-2016-783094-normaatualizada-pe.html) |
| B6 | Written ECA likely-access memo and store-rating decision | Guidance | [ANPD guide](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file) |
| B7 | Honest acceptance copy, consumer notice, withdrawal receipt, storable copy | Settled text; article 49 edge cases Contested | [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html), [Decreto 7.962](https://www2.camara.leg.br/legin/fed/decret/2013/decreto-7962-15-marco-2013-775557-publicacaooriginal-139266-pe.html) |
| B8 | For reminder tests: no harassment and a counsel decision on article 42-A | Settled text; applicability Contested | [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html) |
| B9 | Staffed report, block and contact process | Verified store rule | [Apple 1.2](https://developer.apple.com/app-store/review/guidelines/) |
| B10 | Play Data safety, privacy policy and Financial features declaration, required in closed testing | Verified | [Data safety](https://support.google.com/googleplay/android-developer/answer/10787469), [declaration](https://support.google.com/googleplay/android-developer/answer/13849271?hl=en) |
| B11 | Confirm account types; complete any personal-account testing rule | Extract | [Play testing](https://support.google.com/googleplay/android-developer/answer/14151465) |
| B12 | Before any real score signal or shadow computation: written opinion, RIPD, opt-in, correction, owner approval | Contested application; project rule | [SCORING](../docs/SCORING.md), [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) |

#### Blocks public launch

| ID | Requirement | Premise | Source |
|---|---|---|---|
| P1 | Written opinion that the model is outside financial intermediation | Settled text; application Inference | [CMN 5.050](https://www.bcb.gov.br/api/conteudo/app/normativos/exibenormativo?p1=RESOLU%C3%87%C3%83O%20CMN&p2=5050) |
| P2 | Brazilian entity and legal representative, notice procedure, terms, annual transparency | Settled text; small-provider reach unclear | [Decreto 12.975](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) |
| P3 | Named DPO (recommended) or a defended exemption; financial and elderly users' data can defeat the exemption | Settled text; exemption Inference | [ANPD Res. 2](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/resolucao-cd-anpd-no-2-de-27-de-janeiro-de-2022) |
| P4 | Proportionate age assurance if in scope; enforcement from 2027-03-18 | Guidance | [ANPD](https://www.gov.br/anpd/pt-br/assuntos/noticias/anpd-publica-guia-sobre-mecanismos-de-afericao-de-idade-e-estende-prazo-para-plataformas-se-adaptarem-a-implantacao-dessas-solucoes) |
| P5 | Handle mandatory Play age signals from January 2027 where applicable | Verified | [Google](https://developer.android.com/distribute/age-appropriate-experiences/regional-protections) |
| P6 | Accessible web with the required symbol | Settled text | [LBI 63](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13146-6-julho-2015-781174-normaatualizada-pl.html) |
| P7 | In-app deletion on both platforms plus a web route | Verified; Apple Extract | [Google](https://support.google.com/googleplay/android-developer/answer/13327111), [Apple](https://developer.apple.com/app-store/review/guidelines/) |
| P8 | Organization accounts, verified seller and D-U-N-S; Play requires an organization for financial products | Verified; applicability Inference | [Play account types](https://support.google.com/googleplay/android-developer/answer/13634885) |
| P9 | Android developer verification, enforced in Brazil since 2026-09-30 | Verified | [Android](https://developer.android.com/developer-verification) |
| P10 | Target API 36; 16 KB pages from 2027-02-01; check rules due 2027-02-15 | Verified | [target API](https://developer.android.com/google/play/requirements/target-sdk), [pages](https://developer.android.com/guide/practices/page-sizes), [announcements](https://support.google.com/googleplay/android-developer/announcements/13412212?hl=en) |
| P11 | iOS 26 SDK or later, privacy manifests and labels, age questionnaire | Extract | [Apple requirements](https://developer.apple.com/news/upcoming-requirements/), [labels](https://developer.apple.com/app-store/app-privacy-details/) |
| P12 | Trademark, company-name and domain clearance | Project rule | [Product brief](../docs/PRODUCT_BRIEF.md) |
| P13 | If selling: renewal, cancellation, seven-day withdrawal, store billing and tax review | Settled text and store rules | [Decreto 7.962](https://www2.camara.leg.br/legin/fed/decret/2013/decreto-7962-15-marco-2013-775557-publicacaooriginal-139266-pe.html), [Apple](https://developer.apple.com/app-store/review/guidelines/), [Play payments](https://support.google.com/googleplay/android-developer/answer/9858738?hl=en) |
| P14 | Stay outside tax-platform status: no intermediation, checkout or recovery fee | Settled text; application Inference | [LC 214](https://www2.camara.leg.br/legin/fed/leicom/2025/leicomplementar-214-16-janeiro-2025-796905-normaatualizada-pl.html) |

### Google Play is a risk to manage, not a reason to drop Android

Play's definition of a personal loan literally covers money lent by one individual to another. A recorder probably does not “provide” loans, but there is no exemption, and the open-ended term “accessory loan or credit apps” is the likeliest hook [Verified wording; classification is Inference] ([Play policy](https://support.google.com/googleplay/android-developer/answer/9876821?hl=en)). That class cannot access photos, which would collide with image evidence, and Photo Picker is not shown to avoid the ban. Do not tick “loan facilitator” as a precaution, and do not assume “no financial features” is accurate once money records ship. Get written Play guidance before closed testing.

Under the owner's fallback, “unviable” should mean a written rejection that survives a corrected submission and appeal, followed by the owner's confirmation. Uncertainty is not enough. **PWA installability, push and behavior as an Android replacement were not researched.**

### Design B and the legal notes disagree

The owner's approval stands. It is not a legal clearance, and [SCORING.md](../docs/SCORING.md) says as much. The legal research rated a public score very high risk, public negative history unlawful in practice, a counterparty-visible score risky, and a private positive record chosen for sharing lawful with conditions. Its conclusions are Inference drawn from the [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html), [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html), [Código Penal](https://www2.camara.leg.br/legin/fed/declei/1940-1949/decreto-lei-2848-7-dezembro-1940-412868-normaatualizada-pe.html) and [Cadastro Positivo law](https://www.planalto.gov.br/ccivil_03/_ato2011-2014/2011/lei/l12414.htm), the last read only through extraction. No ruling on this kind of score was found.

| Issue | Design B | Legal notes | What counsel or the owner must resolve |
|---|---|---|---|
| Form | 0-100, predicted reliability, shareable tier | Plain counts only; no number, tier, percentage or prediction | Whether B's profiling and disclosure are lawful |
| Negatives | Confirmed misses lower it | Positive facts only | Explicit opinion on negative inputs |
| Payments | Bans “money punctuality” but not payment promises | No payment performance at all | Exclude payment obligations. A binary miss is still payment history |
| Counterparties | Subject opts in; confirmations feed a voucher graph | Never enroll invitees; notice and objection, possibly consent | B profiles counterparties to decide whether they are established |
| Age of data | No expiry | CDC 43 bars negative records older than five years where it applies | Add a horizon |
| Sharing | Revocable link | Per recipient, expiring, with correction sent to recipients | Align the share grant |
| Confirmed miss | Scoring input | A debtor's admission can be an acknowledgment that restarts limitation | Review wording before collecting it |
| Small-agent relief | Not addressed | Automated decisions plus reputational harm can make processing high-risk | Assume a DPO is needed |
| Collection | Signals off until approval | Do not retain events “for a future score” | Never backfill Stage 4 history |
| Gate order | Lists a shadow test on consenting users as a prerequisite to any real-data computation | Opinion and impact report first | Circular as written: approve the shadow test, then run it, then approve activation |

One point favors B's privacy posture: it is owner-only by default, and not sharing looks the same as having no tier. It is materially safer than a public score. It is still not the design the legal notes called lawful.

**The reference code also contradicts the specification.** Contested outcomes are included in the per-counterparty saturation denominator in [sim2.py](../tools/scoring-simulation/sim2.py), so a dispute dilutes that counterparty's kept or missed outcomes. The checks below were run locally for this report on synthetic inputs, with no file changed.

| Local test [Local] | Result as written |
|---|---|
| Three kept promises, then one dispute from an existing counterparty | 75.32 falls to 74.47 |
| Three kept promises, then five disputes from each existing counterparty | 75.32 becomes no score at all |
| A confirmed miss, then five disputes with that counterparty | 62.88 rises to 70.66 |
| One dispute added in 92,811 random eligible cases with existing evidence from that counterparty | Every score changed: 42,735 rose, 50,076 fell |
| Same cases with disputes removed from the denominator, in memory | Zero changed |

The documented “0.0 points lost to five false accusers” reproduces as 0.02 and hides the problem, because randomly chosen accusers are rarely existing counterparties. The other main results reproduce: 0.61 rank correlation, about 17% of honest users unscored, about 3% established with three seeds per community, and **100% success for both the paid-real-people and three-insider attacks**. Correcting the denominator moved rank correlation from 0.613 to 0.606. Fix the reference and add an invariance test before Stage 6. Passing the attack suite alone would not catch this.

Separately, a comparison with positive facts only is not a fair product verdict. That baseline ranks people by volume of confirmations, so its 0.14 correlation with reliability does not show whether a completion receipt is useful or wanted [Inference].

## 5. Subscriptions work only with a lean free tier

### Sell workflow and keep participation free

| Line | What is paid | What is always free | Market anchor |
|---|---|---|---|
| Subscription | Higher send volume and repeat-use tools | Responding, changes, confirmations, safety, existing records | [Selado](https://apps.apple.com/br/app/id6838045661) R$14.90; [Tratelo](https://tratelo.com.br/) R$19.90-49.90 |
| Documentation | Branding, organized multi-agreement presentation, extra storage | An accurate copy and export of one's own record | [Autentique](https://www.autentique.com.br/planos) gives 10 documents/month free |
| Professional tools | Templates, client organization, team features later | The same core flow for everyone | [OLLI](https://olliorcamentos.online/) R$39-99; [Orca](https://orcaapp.com.br/planos/) R$29.90-87.90 |
| Occasional pack, to test | Over-quota sends, for example five for R$19.90 | All invitee actions | [ZapSign](https://zapsign.com.br/precos) sells extra documents at R$2.50 |

Test R$19.90, R$24.90 and R$34.90 a month, with about R$199 a year and a free quota of two new sent agreements a month [Inference]. Show the limit before data entry. Do not sell score improvements or promise better enforceability. List prices do not prove that anyone converts.

For small developers, both stores take about 15% today: Apple 10% plus 5% processing in Brazil, Google 15% [Fact] ([Apple Brazil](https://developer.apple.com/support/app-distribution-in-brazil/), [Google](https://support.google.com/googleplay/android-developer/answer/112622?hl=en)). Web Pix at a percentage fee is far cheaper, at 1.19% plus 0.7% for billing [Fact] ([Stripe](https://stripe.com/br/pricing)). A flat R$3.50 Pix Automático fee is 17.6% of R$19.90 and worse than the stores [Fact for fee; Inference for share] ([Efí](https://sejaefi.com.br/tarifas)). Start with ordinary store billing and web checkout for web-origin buyers, not alternative in-app billing [Inference]. At least one processor, Asaas, requires the payer's CPF or CNPJ [Fact] ([Asaas API](https://docs.asaas.com/reference/criar-novo-cliente)), which needs a billing-only decision.

### Assumptions

All inputs other than cited unit prices are assumptions from the GTM note. The unit prices are US$0.0599 per [Twilio SMS](https://www.twilio.com/en-us/sms/pricing/br), US$0.16 per 1,000 [emails](https://aws.amazon.com/ses/pricing/) and about R$0.234 per GB-month of [São Paulo storage](https://b0.p.awsstatic.com/pricing/2.0/meteredUnitMaps/s3/USD/current/s3.json). Conversion uses R$5.7868 per dollar ([BCB API](https://olinda.bcb.gov.br/olinda/servico/PTAX/versao/v1/odata/CotacaoDolarPeriodo(dataInicial=@i,dataFinalCotacao=@f)?@i='12-11-2026'&@f='12-16-2026'&$format=json)) and a 15% gross-up.

| Input | Adverse | Base | Favorable |
|---|---:|---:|---:|
| Monthly price | R$19.90 | R$24.90 | R$29.90 |
| Payment fee | 15% | 10% | 6% |
| Tax on gross | 15.5% | 10% | 6% |
| Paid share of active creators | 2% | 4% | 7% |
| Agreements per payer-month | 8 | 8 | 8 |
| Agreements per free creator-month | 1.5 | 1.2 | 1.0 |
| Monthly payer churn | 10% | 7% | 5% |
| CAC per payer, before loop | R$400 | R$120 | R$60 |
| Invite-loop reduction in CAC | 2% | 10% | 20% |
| Cost tier, payer / free user | adverse / base | base / lean | lean / lean |

| Per-agreement input | Lean | Base | Adverse |
|---|---:|---:|---:|
| Primary verification codes | 1.3 | 2.0 | 2.0 |
| Additional SMS fallback codes | 0.05 | 0.20 | 2.5 |
| Emails | 8 | 10 | 12 |
| Notices, formerly WhatsApp, now email | 0 | 6 | 14 |
| Evidence | 5 MB, 24 months | 15 MB, 36 months | 40 MB, 60 months |
| Support contacts and cost each | 0.5% × R$6 | 2% × R$8 | 5% × R$12 |

“Email-first” sends primary codes by email and keeps the fallback by SMS. “SMS-only” sends all codes by SMS. “Mixed” sends half the primary codes by SMS, approximating creators on email and invitees bound to the phone number the creator knows, with the same SMS fallback. The original WhatsApp model also included a platform-sent marketing invite in its adverse case, which both revisions remove.

### Revised unit economics

The formulas are: net price = price × (1 − fee − tax); contribution = net price − eight paid agreements × cost − free users per payer × their agreements × cost; replacement margin = contribution − churn × CAC × (1 − loop). All results are [Inference], calculated for this report.

| Output | Original GTM, **out of scope** | SMS-only | **Mixed, planning case** | Email-first |
|---|---:|---:|---:|---:|
| Cost per agreement, lean | R$0.136 | R$0.609 | R$0.350 | R$0.092 |
| Cost per agreement, base | R$0.676 | R$1.200 | R$0.802 | R$0.405 |
| Cost per agreement, adverse | R$3.138 | R$3.068 | R$2.671 | R$2.273 |
| **Base contribution per payer-month** | R$10.60 | **−R$7.21** | **R$3.41** | **R$14.04** |
| Base maximum CAC at 3:1 LTV:CAC | R$50 | None | R$16 | R$67 |
| Base margin after replacing churn | R$3.04 | −R$14.77 | −R$4.15 | R$6.48 |
| Base payers for R$8K/month, before acquisition | 755 | Never | 2,344 | 570 |
| Base payers for R$8K/month, replacing churn | 2,636 | Never | **Never** | **1,235** |
| Base payers for R$45K/month team, replacing churn | 14,826 | Never | **Never** | **6,949** |
| Favorable payers for R$8K/month, replacing churn | 381 | 730 | 486 | 364 |
| Adverse contribution | −R$60.96 | −R$98.92 | −R$66.52 | −R$34.12 |

Small differences from the note reflect rounding. R$8,000 covers operations without salaries and R$45,000 a small team, both assumed. Break-even excludes the cash to acquire the installed base.

**Email-first is not a free win, and it is not the planning case.** Creators will often know a phone number and not an email address [Inference]. NIST, used here as a benchmark, excludes email for out-of-band authentication and treats phone OTP as restricted [Fact] ([NIST 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html)). Phone numbers can be reassigned after six months [Fact] ([Anatel](https://informacoes.anatel.gov.br/legislacao/index.php/component/content/article?id=2140)), and many invitees rarely use email [Inference]. The recommended test is email or passkey for returning creators, the invitee's supplied channel for first access, and measured, rate-limited SMS.

In the mixed planning case, the base never replaces its churn. It does at R$34.90 (2,076 payers for R$8K a month), at a 10% paid share (3,708) or under all the favorable assumptions together (486). The email-first sensitivities below are therefore an upper case, not the plan.

| Email-first base, one change | Contribution | Payers for R$8K with replacement |
|---|---:|---:|
| No change | R$14.04 | 1,235 |
| Price R$19.90 | R$10.04 | 3,231 |
| **Price R$15.00** | R$6.12 | **Never** |
| Paid share 2% | R$11.28 | 2,150 |
| Paid share 10% | R$15.69 | 984 |
| Free users send 3/month | R$10.07 | 3,189 |
| CAC R$165 | R$14.04 | 2,197 |
| Churn 10% | R$14.04 | 2,472 |
| **Churn 14.2%** | R$14.04 | **Never** |

The last row matters. [RevenueCat](https://www.revenuecat.com/state-of-subscription-apps/) reports about 40% six-month retention on monthly business-app plans [Vendor claim; the note flags an ambiguous extraction]. That implies about **14.2% monthly churn if the decline were uniform** [Inference], twice the GTM base of 7% and worse than its adverse case.

### Where the market and GTM models disagree

The market note sized year three bottom-up from census microdata and assumed multipliers. It found 985,991 serviceable providers and 6.62 million everyday users in the base case, then about 4,943 payers and **R$770K gross a year, with a range of R$44K to R$5.07M**. Apart from the [IBGE population base](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip), nearly every step is Assumption. Its theoretical ceilings (R$1.64B for providers, R$397M for everyday use) assume payment rates with no direct evidence and should not be quoted as market size.

| Question | Market model | GTM model | Consequence [Inference] |
|---|---|---|---|
| Who is reachable | 986K scoped-work providers, including those without CNPJ, plus everyday users | 2.6-3.3M MEIs who work at client premises, extrapolated | Different populations. Do not add them |
| Price | R$15/month for providers, R$10 everyday, blended R$12.99 | R$24.90 | **Not interchangeable.** At the market's blend, contribution is R$4.51 email-first and −R$6.12 mixed, against R$7.56 a month to replace churn |
| Paid share | 10% of providers, 2% everyday, 3.8% blended | 4% of active creators | Similar blend by coincidence; market actives include more than creators |
| Retention | 28% annual benchmark, about 10% monthly if uniform | 7% monthly, about 42% annual | GTM is more optimistic, and the monthly-plan benchmark is worse than both |
| Payers | 4,943 at year three | Mixed: never. Email-first: 1,235 operations-only, 6,949 with a team | Market base covers operations only with GTM's higher price and cheap verification, and never the small team |
| Acquisition | About 0.7-1.2M installs implied | R$120 CAC assumed, R$67 ceiling even email-first | Base targets miss 3:1 LTV:CAC and need distribution on the scale of the largest quote apps |

The models should not be merged into a forecast. Together they say that **a small self-funded operation works only if verification is cheap or price and conversion are higher than the base, with low churn in both cases. A salaried team is not supported by current base-case evidence**.

### Distribution must come before advertising

Recruit 20-30 creators by hand in installation or finishing trades and in events or creative work, without creating an account type. Then measure the invitation loop, trade-specific web templates and a small accountant pilot. At MEI registration 14.7% had Sebrae's help and 14.4% an accountant's, so both channels reach a minority [Survey] ([Sebrae](https://datasebrae.com.br/wp-content/uploads/2026/10/Relatorio_Perfil-MEI_Sebrae_2026_vf.pdf)). The GTM note's illustrative paid-search, install and creator-marketing CACs run from R$165 to several thousand reais per payer [Assumption]. Its loop math gives k of about 0.16, which is amplification, not virality [Inference]. The only primary Brazilian CAC found, about R$29, is a 2021 marketplace figure and does not transfer [Vendor claim] ([GetNinjas](https://api.mziq.com/mzfilemanager/v2/d/81192bab-d14c-48cb-a1aa-53cb37019274/06614a11-12f4-af0d-dd4d-81ad290cffc1?origin=1)).

## 6. Pin a conservative stack, then prove it builds

**None of this set has been installed, generated, compiled or run together. Every pin is unproven until Stage 0 passes.** Versions are those found on 2026-12-16, and current security patches take priority over this snapshot.

| Area | Recommended pin | Evidence | Reason or caution |
|---|---|---|---|
| iOS toolchain | Xcode 27.3, bundled Swift, Swift 6 mode | [Xcode Releases](https://xcodereleases.com/data.json) [Third party] | Avoids a reported [27.1 runtime problem](https://github.com/actions/runner-images/issues/15000) |
| iOS target and project | iOS 18.0; XcodeGen 2.49.1; SwiftPM | [StatCounter](https://gs.statcounter.com/chart.php?statType_hidden=ios_version&region_hidden=BR&granularity=monthly&device_hidden=mobile&multi-device=true&fromMonthYear=2026-06&toMonthYear=2026-11&csv=1), [XcodeGen](https://github.com/yonaskolb/XcodeGen/releases) [Verified] | About 95% of Brazilian iOS web traffic; no CocoaPods |
| Android build | AGP 9.4.1, Gradle 9.8.1, Kotlin 2.5.0 | [Kotlin compatibility](https://kotlinlang.org/docs/gradle-configure-project.html) [Extract] | Newest set inside Kotlin's tested range. Do not take AGP 9.5 or Gradle 9.9 |
| JDK | 21 | [Robolectric](https://github.com/robolectric/robolectric/releases/tag/robolectric-4.16) [Verified] | Needed for SDK 36+ tests |
| Android SDK | compile 37.1, target 36, min 26 | [Compose UI](https://developer.android.com/jetpack/androidx/releases/compose-ui), [target policy](https://developer.android.com/google/play/requirements/target-sdk) [Verified] | API 26+ is about 99% of traffic |
| Compose | BOM 2026.12.00; Navigation 3 1.2.2 | [BOM](https://dl.google.com/dl/android/maven2/androidx/compose/compose-bom/2026.12.00/compose-bom-2026.12.00.pom), [Navigation](https://dl.google.com/dl/android/maven2/androidx/navigation3/navigation3-runtime/maven-metadata.xml) [Verified] | Check native libraries for 16 KB |
| Android credentials | DataStore Tink 1.3.0, Tink 1.24.0, Keystore | [deprecation](https://developer.android.com/jetpack/androidx/releases/security), [DataStore](https://developer.android.com/jetpack/androidx/releases/datastore), [Tink](https://repo1.maven.org/maven2/com/google/crypto/tink/tink-android/maven-metadata.xml) [Verified] | security-crypto is deprecated |
| Web | Node 24.24.0, Next.js 16.5.2, React 19.3.1 | [Node](https://nodejs.org/dist/index.json), [Next](https://registry.npmjs.org/next), [React](https://registry.npmjs.org/react) [Verified] | Patched LTS lines |
| TypeScript | 6.0.3 | [TypeScript](https://registry.npmjs.org/typescript), [lint peer](https://registry.npmjs.org/eslint-config-next) [Verified] | 7.x is outside the lint peer range |
| pnpm | 12.29.0 for the new workspace | [npm](https://registry.npmjs.org/pnpm), [support](https://github.com/pnpm/pnpm/blob/main/SECURITY.md) [Verified] | 10.x support ends 2027-04-30; fall back to 10.34.10 if 12.x fails |
| API | Go 1.27.5, standard `net/http`, modular monolith | [Go](https://go.dev/doc/devel/release) [Verified] | Security release |
| Database | PostgreSQL 18.7 container | [versions](https://www.postgresql.org/versions.json) [Verified] | Use the container's pg_dump |
| Go data tools | pgx 5.13.0, sqlc 1.31.1, goose 3.30.2 | [pgx](https://proxy.golang.org/github.com/jackc/pgx/v5/@latest), [sqlc](https://proxy.golang.org/github.com/sqlc-dev/sqlc/@latest), [goose](https://proxy.golang.org/github.com/pressly/goose/v3/@latest) [Verified] | Small, explicit dependencies |
| Contract | OpenAPI 3.0.3, no composition keywords | [Kotlin generator limits](https://github.com/OpenAPITools/openapi-generator/blob/v7.28.0/docs/generators/kotlin.md) [Verified] | Common subset of four generators |
| Generators | Swift 1.14.4; OpenAPI Generator 7.28.0; Orval 8.53.0; oapi-codegen 2.9.0 | [Swift](https://github.com/apple/swift-openapi-generator), [Kotlin](https://github.com/OpenAPITools/openapi-generator), [Orval](https://github.com/orval-labs/orval), [Go](https://github.com/oapi-codegen/oapi-codegen) [Verified] | 7.29 announces breaking changes; openapi-typescript is in maintenance |
| Cross-client checks | Maestro 2.14.0, Style Dictionary 5.8.0, Redocly CLI 2.94.0 | [Maestro](https://github.com/mobile-dev-inc/maestro/releases), [tokens](https://github.com/style-dictionary/style-dictionary), [Redocly](https://registry.npmjs.org/@redocly/cli) [Verified] | Share data, fixtures and tests, not UI |

The server should own validation, state transitions, allowed actions, summaries, diffs and hashes. Generated clients do not validate reliably: Apple's generator ignores length, range and pattern constraints [Verified] ([supported features](https://github.com/apple/swift-openapi-generator/blob/main/Sources/swift-openapi-generator/Documentation.docc/Articles/Supported-OpenAPI-features.md)). Use manual dependency injection at first. FCM needs a Google project and owner approval, and should start on installation IDs because [registration tokens are being replaced](https://firebase.google.com/docs/cloud-messaging/manage-tokens) [Verified]. APNs can be called directly from Go.

Build the invitation web page first within each milestone, though the milestone closes only with all clients. Most users are constrained: 65% of internet users go online only by phone, and 39% of phone owners ran out of data in the prior three months [Survey] ([TIC 2025](https://cetic.br/media/docs/publicacoes/2/pt-br/20260511173151/tic_domicilios_2025_resumoexecutivo%20pt.pdf)). Plan for roughly 75-80% Android and test on a low-end device. November's jump to 88% looks anomalous [Verified data; Inference] ([StatCounter](https://gs.statcounter.com/chart.php?statType_hidden=os&region_hidden=BR&granularity=monthly&device_hidden=mobile&multi-device=true&fromMonthYear=2026-06&toMonthYear=2026-11&csv=1)).

CI needs a budget. An example of 100 runs a month at 20 Linux and 15 macOS minutes costs about **US$105 before credits, about 89% of it macOS** [Verified prices; Assumption for durations] ([GitHub pricing](https://docs.github.com/en/billing/reference/actions-runner-pricing)). Run iOS only on relevant changes, and get approval before paid CI.

The research's morning snapshot of the development Mac found Xcode 27.1, no JDK or Android SDK, and older Node, pnpm and Go patches [Local]. Setup was happening separately, so recheck before acting on it. Generate the Next.js app outside the repository root, because [create-next-app writes an AGENTS.md by default](https://nextjs.org/docs/app/getting-started/installation) [Verified].

## 7. The current plan needs twenty owner decisions

These are conflicts or gaps between the research and the current [product brief](../docs/PRODUCT_BRIEF.md), [architecture](../docs/ARCHITECTURE.md), [implementation guide](../docs/IMPLEMENTATION_GUIDE.md), [research doc](../docs/RESEARCH.md), [scoring doc](../docs/SCORING.md) and [AGENTS.md](../AGENTS.md). None reopens a settled scope decision. All recommendations are Inference.

| # | Conflict or gap | Recommendation | Decide by |
|---|---|---|---|
| **D1** | The name is provisional, but Stage 0 creates durable IDs and link domains | Use neutral internal IDs now. Register public IDs and domains after clearance | Stage 0 |
| **D2** | Docs allow viewing without an account. Legal research wants verification before terms, while GTM wants terms before verification | No account, but a notice screen first and channel verification before full terms. Test drop-off | Stage 1 |
| **D3** | “A blocked sender cannot invite again” is impossible if the only recipient identity is a shareable link | Bind each invite to a creator-supplied channel and store a keyed block identifier. Promise to block platform invitations and notifications, not messages in other apps | Stage 1 |
| **D4** | Unauthenticated decline, block and report let a forwarded-link holder act as the invitee | Allow a private report and a local “not me” unverified. Require channel control before a state-changing decline or durable block, with no account | Stage 1 |
| **D5** | Link revocation is not withdrawal of a legal proposal, and the state diagram lacks expired, withdrawn and superseded | Add binding-moment text and explicit events. Start with a 14-day link and 30-day purge as hypotheses for counsel | Stage 1 |
| **D6** | Append-only history and a plain content hash conflict with erasure and takedown | PII-free events, erasable payloads, keyed digests, restriction state and counsel-set retention | Stage 1 |
| **D7** | No WhatsApp Business removes the cheap verification the economics assumed | Adapters now. Email or passkey for returning creators, metered SMS for phone-bound invitees. Plan on the mixed cost case and approve vendors separately | Stage 1 |
| **D8** | “Participants” is open-ended and `Agreement.category` has no clear purpose | Two participants in v1. Replace category with an optional template ID and no user or loan type | Stage 1 |
| **D9** | The documented six-month log rule omits the 2026 source-port requirement | Capture port at the edge, store it separately and make it a hosting criterion | Stage 1 |
| **D10** | No CPF conflicts with possible collection documents and with some payment processors | Keep none in v1 and send non-demand reminders. Decide later on billing-only or optional supplier fields | Stage 1 |
| **D11** | The plan has a release gate but no real-data beta gate, and deletion and export arrive late | Adopt every Beta row above, design deletion in Stage 1, give copies in Stage 2, allow limited beta after Stage 3 | Stage 2 |
| **D12** | Block and report are features without operating procedures | Name a responder, response target, appeal, emergency route and passive route for legal notices | Stage 2 |
| **D13** | 18+ has no method, and an 18+ store rating can invite a stricter reading | Self-attestation, age-signal interface, ECA memo. Let counsel choose the rating | Stage 2 |
| **D14** | Stage 4 is called “optional follow-through” although it is the differentiator | Make two-sided follow-through a public-launch requirement. Reminders stay optional and evidence ships last | Stage 4 |
| **D15** | Image evidence and money records can trigger Play's financial classification | Ask Play before closed testing, keep upload behind a flag and define “unviable” as in section 4 | Beta |
| **D16** | The revenue direction has no free limit or payment gate | Free participation, records, export and safety. Two free sends a month. Test real payment before building billing | Before billing |
| **D17** | A general product has no launch trigger, and metrics are unspecified | Recruit in two situations without splitting the product. Use content-free metrics and preset stop rules | Beta |
| **D18** | Stage 5 omits that generative AI can bring the whole service under ECA Digital | Keep it out of v1 and add the ECA assessment to its gate | Stage 5 |
| **D19** | B's reference code lets disputes change scores, contrary to SCORING and AGENTS | Fix the denominator, add invariance tests and correct the published results before implementation | Stage 6 |
| **D20** | B's gate is circular and leaves payment inputs, expiry and counterparty profiling open. The Stage 6 gate is also looser, and AGENTS' reading list omits SCORING | Use three gates (opinion and RIPD, approved shadow test, activation), exclude payments, seek a specific opinion, copy the gate into Stage 6 and link SCORING | Stage 6 |

The documentation also needs a factual refresh after these decisions. RESEARCH.md should add ECA Digital, Decreto 12.975, the ANPD's current role and the store findings. The architecture should add participant-supplied-channel provenance and the new states.

Before schema freeze, counsel should answer seven questions: when the agreement binds and how a proposal is withdrawn; whether the OTP, snapshot and method-clause package is adequate written proof; whether the operator could be deemed a signature provider; retention and whether key destruction counts as deletion; whether excluding rate fields is enough when users type interest; which events amount to acknowledgment or quittance; and how block coexists with legal notices.

## 8. The name is a high collision risk

| Collision | Evidence | Risk [Inference] |
|---|---|---|
| “Combinado: Orçamento e Recibo”, by Gamtec, released 2026-12-08, with a “Combinado Pro” subscription | [Verified] ([App Store](https://apps.apple.com/br/app/id6843219929)) | **High:** same word, overlapping service and receipt category |
| iaccept, formerly titled “iaccept — Combinados que valem”, redirects to `meucombinado.com` | Redirect [Verified]; title [Reported] ([iaccept](https://iaccept.com.br/)) | **High:** near-identical concept and domain. Destination, operator and activity unverified |
| `com.raulalvarez.combinado`, package ID of Contrato: Com Provas Legais | [Verified] ([developer listing](https://play.google.com/store/apps/developer?id=RCA+Solu%C3%A7%C3%B5es+Digitais&hl=pt_BR&gl=BR)) | Medium: same identifier in the same category |
| The product brief's own warning about a similar Brazilian product | [Product brief](../docs/PRODUCT_BRIEF.md) | Confirms an existing concern |

No INPI, company-name or systematic domain search was performed, so this is neither a finding of infringement nor a clearance. The word is also an ordinary noun for exactly what the product does, which is good for comprehension and probably poor for distinctiveness [Inference]. **Choose another public name unless counsel gives a positive clearance.** Keep *combinado* as ordinary in-product vocabulary if counsel agrees, and stop spending on logo, domain or marketing until then.

## 9. Validation can disprove the business early

### Experiments in order

Thresholds are proposed decision rules, not benchmarks. Fix them before seeing data. Anything using real personal data, vendor spend or charges needs owner approval and the applicable Beta controls. Earlier tests should use fictional terms. No experiment may imitate a scam or fake a payment.

| ID | When and method | Pass | Stop or change |
|---|---|---|---|
| E1 | **Stage 0:** 25 last-incident interviews in two trades, plus 15 with clients and everyday participants | At least 15 of 25 had a dispute in 90 days and 10 have a workaround | Fewer than 8: change the launch situation |
| E2 | **Stage 0:** link-trust and comprehension test with 40 people, including low-literacy users, fictional terms, both verification orders | At most 6 of 40 refuse the better variant; all critical terms taught back [latter threshold proposed here] | 14 or more refuse: redesign the trust anchor |
| E3 | **Before Stage 2 closes:** real-environment link test across two iOS and four Android versions, messengers, mail scanners, installed and not | Zero false accepts or consumed tokens; at least 98% reach review | Any false accept is a release blocker |
| E4 | **Beta:** 30 creators for three weeks | At least 18 send within seven days and 10 send twice | Fewer than 10 send: value or timing is wrong |
| E5 | **Beta, the critical gate:** 200 consented invitations | At least 65% respond within 72 hours; at least 35% mutually accept | 50% or fewer respond: fix trust and do not scale |
| E6 | **Beta:** 500 verifications by channel | At least 95% succeed within two minutes; cost within budget | Under 90%: change channel or flow |
| E7 | **Beta and Stage 4:** safety pulse and incident review | No unresolved severe abuse; limits for pressure and block rates preset | Pause the affected feature or cohort |
| E8 | **Stage 4:** due obligations and 60-day repeat use | At least half get responses from both; at least 30% of creators repeat | Episodic product: reconsider subscription |
| E9 | **Before billing:** real paid offer to 100 active creators, three prices | At least 15 pay; R$24.90 not materially worse than R$19.90 | 5 or fewer pay: packs, or no paid business |
| E10 | **After billing:** first 100 payers for 90 days | At least 80 remain | Fewer than 70: annual plans or packs |
| E11 | **After E5:** 400 accepting invitees for 30 days | At least 30 create their own agreement | 12 or fewer: remove the loop from forecasts |
| E12 | **After payment evidence:** one capped test per channel, 60-day attribution | Fully loaded CAC at most one-third of observed LTV | Over R$150 or no payers: stop the channel |
| E13 | **Beta:** instrument 500 agreements | Cost at most R$0.45 per agreement and support at most 2% [cost threshold revised here; the mixed case's R$0.80 fails it] | Cut SMS, storage and free volume |
| E14 | **After Stage 4, no computation:** compare reactions to B's disclosure and to a positive completion receipt | Opt-in interest with no harm to acceptance | Do not prioritize Stage 6 |

The notes disagree on three gates. Market research used 50% *acceptance* as a kill line, global research used 50% *response* and 35% mutual acceptance, and GTM used 65% response. E5 separates response from acceptance and takes GTM's stricter response rule. Market research would stop below 5 payers of 50, while GTM passes at 15 of 100 and stops at 5 or fewer. E9 uses GTM's larger test. GTM's later self-serve target of 8% of signups paying is also not comparable to its 4% of active creators and should not be substituted into the model.

### What remains unverified

| Area | Unverified or missing | Closed by |
|---|---|---|
| Demand | Willingness to send, respond, repeat or pay; everyday non-money demand; crossover | E1-E11 |
| Prevalence | Service disputes, no-shows, non-payment; Brazilian agreement frequency; original Datafolha table | Primary research |
| Circulating statistics | “4 in 10 works abandoned”, “71% of freelancers suffered calote” and “27% use contracts” had no traceable originals | **Do not use them** |
| Competitors | iaccept's destination and traction; Tratelo's store presence; every product's real behavior; Reclame Aqui scores (blocked) | Manual hands-on review |
| Platforms | Meta assistant's abilities; current bank request and split features; WhatsApp P2P payment status | Product review |
| Economics | Every volume, conversion, churn, CAC, tax, support and fixed-cost input; dispute-handling cost; local SMS quotes | Pilot, quotes, accountant |
| Billing | Full CADE-Apple agreement; Google's Brazil fees after September 2027; Play pilot enrollment; App Store Pix renewals; whether Stripe needs a tax ID | Consoles and providers |
| Evidence law | Rulings on OTP-only acceptance between individuals and on article 784 §4 without a signature provider | Counsel |
| Financial law | Post-2024 usury-cap measurement; raw texts of Lei 14.905, 4.595 and 7.492; Central Bank view of recorders | Counsel |
| Consumer law | Article 42-A for reminders; article 49 for custom or started work; state and municipal rules | Counsel |
| Reputation law | STJ Tema 1.404; raw Cadastro Positivo texts; any ruling on private-agreement reputation; whether B is lawful | Counsel |
| Regulation | STF clarification judgment text; any suspension or small-provider modulation of Decreto 12.975; ANPD act behind the March 2027 date; November-December ANPD resolutions; MEI ceiling sanction | Primary legal check before launch |
| Out of research scope | Employment misclassification, regulated professions, real-estate agreements, domestic-violence law, taxes on forgiven debts, trademark | Specialist review |
| Stores | Account types and status; application of “accessory loan app”; Photo Picker; Brazil age-signal return values | Consoles, written guidance, devices |
| Engineering | Every pin together; generators; Hilt and KSP; iOS 18 simulator with Xcode 27; low-end performance; port exposure at CDNs; real effort multiplier | Stage 0 and device tests |
| PWA | Installability, push and offline behavior on target devices; fitness as an Android fallback | Stage 0 research and test |
| Human factors | Diff comprehension for lay readers; effect of abuse controls; reminders between intimates; voice for low-literacy Brazilians | E2, E7 |

### Search and access limits

| Research stream | Limit and effect |
|---|---|
| Competitors | Shared search budget hit part-way. The reputation section had **no systematic search**. Store sweeps covered 75 App Store and 38 Play terms and can miss unusual names |
| Global analogues | Search budget exhausted before dedicated searches on multi-segment launches, positioning and native-versus-shared cost |
| Market | Budget ran out twice. Non-money and reputation questions received fewer searches after the scope change. Reddit and several sources blocked |
| GTM | Budget ran out near the end. No keyword volumes, current channel CAC or referral benchmarks |
| Legal | Quota exhausted repeatedly and five late searches refused. Six later reputation searches succeeded. Some official sources unreachable, and some statutes read only through extraction |
| Native and stores | Budget ran out partly. Two searches replaced by StatCounter exports. Law read through an extractor. No build was run |

Absence of evidence in these streams is not evidence of absence.

## 10. Methods and disclosure

This report synthesizes six research notes dated 2026-12-16 and the repository's current AGENTS.md and planning documents. The writer made no web searches or requests, so cited pages were not rechecked. Source links and evidence grades come from the notes, with the letters expanded because the same letter meant different things in different notes. The writer recalculated the economics after the no-WhatsApp decision and ran the local scoring simulation on synthetic data. Those additions are labelled Inference or Local.

**Privacy disclosure:** during the research, some searches sent a short description of the concept, the working-name word or a variant of it to search providers. The GTM researcher recorded one such search as a breach of the research brief, and the competitor researcher recorded several sent before a mid-task privacy correction. Their disclosures do not prove that every exposure was logged. The queries are not reproduced here, and the searches cannot be withdrawn. Treat the concept and that word as no longer confidential to those providers.

## Conclusion

The research changes what “MVP” means. Creating and accepting a document is the commodity. The product is the moment a second person feels safe enough to answer, plus the later moment when both can say what happened without one of them controlling the story. That is why recipient binding, withdrawal, erasure and disagreement states deserve engineering attention before AI, scoring or billing.

It also changes what progress should mean. A stage working on four components proves delivery, not demand. The first evidence of a company will be strangers' consented invitations receiving answers, followed by creators returning and paying. Until both happen, every market-size and break-even figure here is a way of choosing experiments, not a forecast.
