# Go-to-market, monetization and messaging economics: informal-agreements app in Brazil

Research date: 2026-12-16. "Accessed" below means 2026-12-16.

**Evidence labels**
- **[FACT]**: official pricing, policy, regulator or primary document read for this research. An official price is a fact about the list price, not about what a negotiated contract would cost.
- **[SURVEY]**: survey result; self-reported.
- **[VENDOR]**: a company's claim about itself, its market or its benchmark data.
- **[SECONDARY]**: press, blog or aggregator reporting something not checked at the original.
- **[SNIPPET]**: seen only in a search-result summary; the page was not read. Lowest confidence.
- **[INFERENCE]** / **[ASSUMPTION]**: the researcher's reasoning or invented model input.

**How sources were read.** The WhatsApp rate-card spreadsheets, Central Bank exchange rate, Sebrae survey PDF, GetNinjas transcript, Anatel numbering act, Asaas price page, Apple payment-methods page and AWS storage price were parsed directly from the downloaded originals. Most other pages were read through a fetch tool that returns a model-generated extraction, so exact wording on policy pages should be re-read before legal reliance.

**Exchange rate.** US$1 = R$5.7868, PTAX sell rate for 2026-12-15 [FACT] — [Banco Central API](https://olinda.bcb.gov.br/olinda/servico/PTAX/versao/v1/odata/CotacaoDolarPeriodo(dataInicial=@i,dataFinalCotacao=@f)?@i='12-11-2026'&@f='12-16-2026'&$format=json) (2026-12-15).

**Research limitations.**
- The shared web-search budget ran out near the end, so a few items remain open (see Gaps).
- One early competitor search, [query redacted before commit], contained the plural of the project's working name, used as a common noun, plus a short description of the concept. This breached the brief's rule against putting the project name in searches. The owner should know it was sent to the search provider.

**Bottom line [INFERENCE]**
1. Messaging is cheap only if the architecture keeps it cheap. WhatsApp authentication or utility is R$0.035 per message, Twilio SMS about R$0.35 and WhatsApp marketing R$0.32. Modeled variable cost per agreement is R$0.14 lean, R$0.68 base and R$3.14 adverse.
2. Market prices cluster at R$19.90–49.90 a month, with usable free tiers and at least one direct substitute that already has no-account approval links and versions.
3. At R$24.90, 4% paid and 7% monthly churn, the base case supports a maximum CAC of about R$50 per payer at 3:1 LTV:CAC. The illustrative arithmetic for paid search, installs and creators gives R$165 to several thousand. Growth has to come mostly from invites and partners.
4. Pix on the web is not automatically cheaper than the stores: a R$3.50 flat Pix Automático fee is 17.6% of R$19.90. Percentage-priced Pix is far cheaper. Both Apple and Google already accept Pix as a payment method inside their own billing.
5. Two platform constraints shape the product: WhatsApp prohibits debt collection, and it requires recipient opt-in. Creator-initiated sharing from the creator's own WhatsApp should be the default invitation.

---

## 1. What do Brazilian autônomos and MEIs pay for comparable apps, and what are the conversion and churn benchmarks?

### Takeaway
List prices cluster at R$19.90–49.90/month, almost always beside a free tier or trial, and per-document prices sit around R$2.50–10. I found no credible Brazil-specific freemium conversion or churn benchmark for this segment, so use 2–4% conversion and 6–10% monthly churn as planning assumptions to be tested.

### Cited Findings

**Quote and work-order apps (closest substitutes)**

| Product | Free | Paid | Relevant features | Source, date |
|---|---|---|---|---|
| Tratelo | 2 new quotes/month | R$19.90 (30/month); R$49.90 (150/month, 3 users) | Client approves or requests changes by link without an account; versions and tracking; card or Pix Automático; monthly only | [Tratelo](https://tratelo.com.br/), accessed [FACT: list price; VENDOR: features] |
| OLLI | 5 sent quotes/month, branded badge | R$39 Pro; R$99 Empresa; 20% annual discount | Client approval link in free tier; 14-day trial without card; Pix prepay for 1 month or 1 year without auto-renewal | [OLLI](https://olliorcamentos.online/), accessed [FACT: list price; VENDOR: features] |
| Orca App | 15-day trial | R$29.90 (15/month); R$54.90 unlimited; R$87.90 team; annual 16% off | Quotes, inventory, reports | [Orca](https://orcaapp.com.br/planos/), accessed [FACT] |
| Gerencie | 7-day trial | R$20.00 (500/month) | Quotes | [Gerencie](https://orcamentos.gerencie.app.br/), accessed [FACT] |
| OrçaEasy | 5/month | R$25.90 unlimited | Quotes | [OrçaEasy](https://orcaeasy.com/), accessed [SNIPPET; page returned 503] |
| OrçamentoZap | unknown | R$39 | Quotes | [Google Play](https://play.google.com/store/apps/details?id=com.orcazap.app&hl=pt), accessed [SNIPPET] |

- Conflicts: search results showed Gerencie at R$15.90 and Orca at R$24.16/44.99/72.08 on annual plans, while the live pages show R$20.00 and R$24.90/45.90/72.90. The table uses the live pages — [Gerencie](https://orcamentos.gerencie.app.br/), [Orca](https://orcaapp.com.br/planos/) (accessed).

**E-signature**
- [FACT] ZapSign: free for 3 documents/month; Profissional with 20 documents R$39.90 monthly or R$358.80/year upfront; extra documents R$2.50 each, prepaid, no expiry; sending the link or the OTP by WhatsApp R$0.50 each on Profissional — [ZapSign](https://zapsign.com.br/precos) (accessed).
- [FACT] Autentique: 10 documents/month free with unlimited signers; Profissional R$99/month; Corporate from R$2,000 — [Autentique](https://www.autentique.com.br/planos) (accessed).

**MEI back office**
- [FACT] Qipu: ERP from R$18.90/month; MEI accounting R$49.90/month. [VENDOR] More than 550,000 companies use it — [Qipu](https://qipu.com.br/) (accessed).
- [FACT] Sebrae and government tools compete at zero price: the Sebrae app offers cash-flow tools and reported more than 740,000 users in 2025 [SNIPPET for figures] — [Agência Sebrae](https://agenciasebrae.com.br/inovacao-e-tecnologia/aplicativo-do-sebrae-soma-quase-4-milhoes-de-atendimentos-em-2025/) (2025 data, accessed).

**One-off documents**
- [FACT] DocsPronto: generators with PDF download are free; kit of 8 editable Word documents R$9.90 — [DocsPronto](https://docspronto.com.br/blog/contrato-servico-avulso-pontual/) (2026-09-10).
- [FACT] An early open-source look-alike exists: an MVP that records informal agreements and lets the other party confirm by browser link without installing. It had 4 commits and 0 stars, and is no evidence of traction — [Apalavrado on GitHub](https://github.com/rafael26042007-max/Apalavrado) (accessed).

**Who the buyer is**
- [FACT] 17,496,735 SIMEI-enrolled MEIs at 2026-09-05, as republished from Receita Federal — [Negócio Certo](https://negociocerto.org/empresas-brasil-infografico/) (2026-09-05 position).
- [SECONDARY] A count from Receita's open CNPJ data gives 13,759,101 *active* MEIs. The SIMEI figure is higher because it includes enrollees whose registration is inapt — [Waxi](https://www.waxi.com.br/retrato-empresas-brasil/numeros-do-mes) (2026-10-15).
- [SURVEY] Sebrae Perfil MEI 2026 (7,047 phone interviews, 9 June–24 July 2026, ±1.16 points) — [PDF](https://datasebrae.com.br/wp-content/uploads/2026/10/Relatorio_Perfil-MEI_Sebrae_2026_vf.pdf) (August 2026):
  - 39.4% work from home, 18.9% at the client's home or company.
  - 71% have no other income source.
  - Average household income is R$6,761.44.
  - 46.9% have missed at least one monthly MEI tax payment.
  - 38.6% want training in financial controls, behind marketing (42.7%) and social selling (40.4%).
  - 77% are aged 30–59 (53.9% are 30–49, 23.5% are 50–59).
- [SURVEY] 75% of WhatsApp users have contracted a service through it; about 1 in 4 has a Business account, and 47% of those use it for scheduling. n=1,000, July 2026, ±3 points — [Opinion Box](https://blog.opinionbox.com/pesquisa-whatsapp-no-brasil/) (2026-10-05).

**Conversion benchmarks**

| Metric | Value | Scope | Source |
|---|---|---|---|
| Download-to-paid by day 35, freemium | median 2.1%; top quartile above 4.5% | global | RevenueCat |
| Same, hard paywall | median 10.7% | global | RevenueCat |
| Same, Latin America | median 1.5% | by **developer HQ**, not user country | RevenueCat |
| Same, Business category | median 2.6%; top quartile above 5.0% | global | RevenueCat |
| Download-to-trial by day 30, Business | median 9.1% | global | RevenueCat |
| Trial-to-paid, Latin America | roughly 20–23% (clustered with MEA and rest of world) | region | RevenueCat |
| Trial-to-paid by length | 17–32 days 42.5%; 5–9 days 37.4%; 4 days or fewer 25.5% | global | RevenueCat |

- [VENDOR] Source for the table: [RevenueCat State of Subscription Apps 2026](https://www.revenuecat.com/state-of-subscription-apps/) (2026 edition, 2025 data, accessed).
- [VENDOR, unsourced] A Brazilian agency claims B2B SaaS medians of 2–4% freemium-to-paid and 12–18% for 14-day trial-to-paid, citing no dataset — [SystemForge](https://forjadesistemas.com.br/blog/modelos-precificacao-saas-como-definir-testar-2026/) (2026-04-29).

**Retention and churn benchmarks**
- [VENDOR] Business apps: first renewal 61% monthly, 40% annual; six-month retention on monthly plans about 40% (the extraction was ambiguous on plan length) — [RevenueCat](https://www.revenuecat.com/state-of-subscription-apps/) (2026).
- [VENDOR] Billing errors cause 32.2% of cancellations on Google Play and 15.2% on the App Store. Median refunds are mostly 3–4% by category — [RevenueCat](https://www.revenuecat.com/state-of-subscription-apps/) (2026).
- [VENDOR, weak method] Brazilian SaaS: SMB logo churn 3–7%/month; pre-seed 5–10% — [Baita](https://baita.ac/tudo-sobre/benchmarks-saas) (2026, undated page).
- [VENDOR, weak method] Global: freemium paid tiers 6–9%/month, B2C 8.5% revenue churn, from a B2B-focused dataset with unnamed sources — [Rezoki](https://www.rezoki.com/blog/saas-churn-rate-benchmarks-2026) (updated 2026-03-16).
- [VENDOR] The median subscription app earns US$492/month. Brazil's price index is 0.9 of the US — [Adapty](https://adapty.io/state-of-in-app-subscriptions/) (2026, 2025 data).

### Inferences

**Comparison of models**

| Model | Suggested test | For | Against | Verdict |
|---|---|---|---|---|
| Freemium | 2–3 agreements sent/month free; recipients always free | Keeps the invite loop open; matches Tratelo and OLLI | At 2–4% conversion, each payer carries 24–49 free users | Use as the base, with email and push (not WhatsApp) reminders in the free tier |
| Subscription | R$24.90/month (test 19.90 / 24.90 / 34.90); annual about R$199 | Within market range | Episodic need means high churn; seasonal trades | Main revenue line |
| Per agreement | R$4.90, or a pack of 5 for R$19.90 (test) | Suits individuals and occasional users; no churn problem | Friction at the moment of sharing; fixed Pix fees can take 40–71% | Secondary option for over-quota use |
| Trial only | 14–30 days, no card | Higher conversion for longer trials | Kills the recipient-to-creator loop | Use only as a Pro preview |

- [INFERENCE] The differentiator cannot be "approval by link": Tratelo and OLLI already have it. It has to be what happens after acceptance (amendments with re-acceptance, two-sided milestones, payment evidence and confirmation).
- [INFERENCE] A free e-signature allowance of 10 documents/month caps willingness to pay for "proof of acceptance" alone.
- [INFERENCE] Indicative reachable segment: 18.9% at the client's premises applied to 13.8–17.5 million gives about 2.6–3.3 million MEIs. This is an extrapolation, excludes unregistered autônomos and is not a serviceable-market estimate.
- [INFERENCE] The 1.5% Latin America conversion figure describes developers based there and must not be presented as Brazilian user conversion.

### Gaps
- No Brazil-specific, audited conversion, churn or willingness-to-pay data for autônomo or MEI apps.
- List prices do not show what people actually pay, and no competitor disclosed payer counts.
- No prices verified for MaisMei, Mobills, Organizze, Clicksign, 99contratos or Wonder.Legal.
- Unregistered autônomos were not sized (IBGE PNAD not retrieved).

---

## 2. What are the current Apple and Google billing rules and fees in Brazil, and when can web checkout or Pix be used?

### Takeaway
A small developer pays about 15% on both stores today: Apple 10% commission plus 5% processing, Google 15%. Apple permits alternative processors and link-outs in Brazil but only beside in-app purchase; Google offers a user-choice pilot at 4 points less, does not yet offer Brazilian link-outs, and moves the "rest of world" to new fees on 2027-09-30.

### Cited Findings

**CADE–Apple settlement**
- [FACT] Signed 2025-12-23. Apple must allow external offers, alternative in-app payment and alternative distribution. It had 105 days to implement; the agreement runs three years from when the new terms become mandatory for developers; total non-compliance carries a fine of up to R$150 million — [CADE](https://www.gov.br/cade/en/matters/news/cade-signs-a-cease-and-desist-agreement-with-apple) (2026-01-05, updated 2026-01-28).
- [FACT] Options arrived with iOS 26.5; all developers had to accept the updated license by 2026-07-06 — [Apple, changes in Brazil](https://developer.apple.com/support/app-distribution-in-brazil/) (accessed).

**Apple fees in Brazil** [FACT] — [Apple, changes in Brazil](https://developer.apple.com/support/app-distribution-in-brazil/) (accessed)

| Route | Standard | Small Business Program, or subscriptions after year 1 |
|---|---|---|
| In-app purchase | 21% + 5% processing = 26% | 10% + 5% = **15%** |
| Alternative processor inside the app | 21% + processor fee | 10% + processor fee |
| Link-out or out-of-app offer (sales within 7 days of link tap) | 15% + processor fee | 10% + processor fee |
| Alternative marketplace | 5% Core Technology Commission; in-app purchase unavailable | same |

- [FACT] Alternatives must be shown at the same time as in-app purchase, with disclosure sheets. For under-18s, alternative in-app payment needs a parental gate and link-outs are not allowed. Alternative-payment transactions must be reported monthly within 15 days — [Apple, changes in Brazil](https://developer.apple.com/support/app-distribution-in-brazil/) (accessed).
- [FACT] Small Business Program eligibility: no more than US$1 million in proceeds in the prior and current year — [Apple](https://developer.apple.com/app-store/small-business-program/) (accessed). That generic page quotes 15%; the Brazil page's 10% + 5% is the applicable split.
- [FACT] Guideline 3.1.1 requires in-app purchase to unlock features. 3.1.3(b) lets multiplatform services honor web purchases only if the items are also sold as in-app purchases. The free stand-alone companion exception, 3.1.3(f), covers only VoIP, cloud storage, email and web hosting. Developers may tell users about other purchase methods outside the app — [App Review Guidelines](https://developer.apple.com/app-store/review/guidelines/) (accessed).
- [FACT] The same guidelines require in-app account deletion (5.1.1(v)), explicit permission before sharing personal data with third-party AI (5.1.2(i)) and more than a repackaged website (4.2) — [App Review Guidelines](https://developer.apple.com/app-store/review/guidelines/) (accessed).
- [FACT] **Pix is an accepted Apple Account payment method in Brazil**, so it can fund App Store purchases. It cannot top up account balance — [Apple Support](https://support.apple.com/pt-br/111741) (published 2026-11-18). [INFERENCE] This is separate from press reports that Pix was left out of the Apple–CADE deal, which concerned Pix by proximity through Apple Pay.

**Google Play in Brazil**
- [FACT] "Remaining markets": 15% on the first US$1 million a year for enrolled developers, 30% above, and 15% on auto-renewing subscriptions — [Play service fees](https://support.google.com/googleplay/android-developer/answer/112622?hl=en) (accessed).
- [FACT] New fee model rollout: EEA, UK and US 2026-06-30; Australia and Japan 2026-09-30; Korea, Turkey and South Africa 2026-12-31; **rest of world 2027-09-30**. In launched markets it is 10% on the first US$1 million and on subscriptions, plus a 5% billing fee if Play billing is used. Billing fees for other regions are "forthcoming" — [Play lower service fees](https://support.google.com/googleplay/android-developer/answer/16954621?hl=en) (accessed). [INFERENCE] Brazil is not named, so it falls under rest of world.
- [FACT] User-choice billing pilot includes Brazil for non-gaming apps from developers registered as businesses. Play billing stays alongside the alternative, the fee drops 4 points (so 15% becomes 11% plus processor), and transactions must be reported by API within 24 hours — [pilot requirements](https://support.google.com/googleplay/android-developer/answer/12570971?hl=en), [explanation](https://support.google.com/googleplay/android-developer/answer/13821247?hl=en) (accessed).
- [FACT] Outside eligible programs, apps may not lead users to another payment method — [Payments policy](https://support.google.com/googleplay/android-developer/answer/9858738?hl=en) (accessed).
- [FACT] Consumption-only apps are allowed even if part of a paid service. They may say "go to our website" without a link, and any developer may market other payment options outside the app — [Payments FAQ](https://support.google.com/googleplay/android-developer/answer/10281818?hl=en) (accessed).
- [FACT] Play accepts Pix in Brazil, including automatic subscription renewal — [Google Play payment methods](https://support.google.com/googleplay/answer/2651410?hl=pt-BR&co=GENIE.CountryCode%3DBR) (accessed).
- [SECONDARY] CADE opened an inquiry into Play fees and billing in 2024 (case 08700.002969/2024-61). The Google settlement approved in December 2025 concerned Android pre-installation, not Play billing — [IT Forum](https://itforum.com.br/noticias/cade-inquerito-averiguar-operacoes-google-play/) (2024), [Mobile Time](https://www.mobiletime.com.br/noticias/12/12/2025/cade-proposta-google/) (2025-12-12) [SNIPPET].

**Web checkout fees**
- [FACT] Stripe Brazil: Pix 1.19%; domestic card 3.99% + R$0.39; Billing 0.7% of subscription volume — [Stripe](https://stripe.com/br/pricing) (accessed).
- [FACT] Efí: Pix by API 1.19%; **Pix Automático R$3.50 per settled payment** — [Efí](https://sejaefi.com.br/tarifas) (accessed).
- [FACT] Asaas: Pix R$1.99 (R$0.99 promotional); card R$0.49 + 2.99% (promotional 1.99%). The page served different numbers on different fetches the same day (R$1.59/0.79 also appeared), so confirm before use — [Asaas](https://www.asaas.com/precos-e-taxas) (accessed).
- [FACT] Pix Automático sends a bank pre-debit notice 3 days before each charge, with a cancel option; confirmation can take up to 7 days with retries — [Stripe docs](https://docs.stripe.com/payments/pix/pix-automatico.md) (accessed). A foreign merchant also triggers 3.5% IOF on the customer — [Stripe Pix docs](https://docs.stripe.com/payments/pix) (accessed).
- [FACT] Asaas requires `cpfCnpj` to create a customer — [Asaas API](https://docs.asaas.com/reference/criar-novo-cliente) (accessed).

### Inferences

**When can web checkout or Pix be used?**

| Situation | Allowed today? | Cost for a small developer |
|---|---|---|
| Sell on own website to someone who arrived on the web | Yes | Processor only |
| iOS app honors a web-bought plan | Yes, if the same plan is also an in-app purchase | 0% store fee on that web sale |
| iOS app links to web checkout in Brazil | Yes, with in-app purchase side by side | 10% for sales within 7 days + processor |
| iOS app takes Pix through own processor | Yes, side by side | 10% + processor |
| iOS app sells only on the web, with no in-app purchase | No (does not fit 3.1.3 exceptions) | not applicable |
| Android app takes Pix through own processor | Only in the user-choice pilot | 11% + processor |
| Android app links to web checkout in Brazil | No program found today | not applicable |
| Android app is consumption-only, no link | Yes | Processor only |
| Pix through either store's own billing | Yes | Normal store fee |

**Effective fee by route** [INFERENCE; calculated from the rates above]

| Route | R$4.90 | R$19.90 | R$24.90 | R$199/year |
|---|---|---|---|---|
| Apple IAP or Play, small developer | 15.0% | 15.0% | 15.0% | 15.0% |
| Apple alternative + Stripe Pix and Billing | 11.9% | 11.9% | 11.9% | 11.9% |
| Play user choice + Stripe Pix and Billing | 12.9% | 12.9% | 12.9% | 12.9% |
| Web, Stripe Pix and Billing | 1.9% | 1.9% | 1.9% | 1.9% |
| Web, Stripe card and Billing | 12.6% | 6.6% | 6.3% | 4.9% |
| Web, Asaas Pix R$1.99 | 40.6% | 10.0% | 8.0% | 1.0% |
| Web, Efí Pix Automático R$3.50 | 71.4% | 17.6% | 14.1% | 1.8% |

- [INFERENCE] Recommended launch: web checkout for web-origin creators, plain in-app purchase and Play billing inside the apps, no alternative-billing integration. The saving of 2–3 points (about R$0.50–0.80 per payer-month) does not justify the integration, reporting and support work before several thousand payers.
- [INFERENCE] Selling the subscription is ordinary merchant billing and does not make the product an intermediary in users' payments. Keep the two visibly separate.
- [INFERENCE] **Conflict to raise with the owner:** the product intends not to collect CPF, but at least one major Brazilian processor requires CPF or CNPJ of the payer. Either the processor's hosted page collects it, or in-app purchase is used, or the owner approves a billing-only exception.
- [INFERENCE] If Apple's terms became mandatory on 2026-07-06, the three-year commitment ends around July 2029.

### Gaps
- The full CADE–Apple agreement was not read, and the Brazil addendum of the license agreement was not read.
- Google's post-September-2027 billing fee and external-link terms for Brazil are unpublished.
- Whether the Play pilot is accepting new Brazilian enrollments can only be seen in Play Console.
- Whether App Store Pix supports renewals is not stated on Apple's page.
- Whether Stripe requires the payer's tax ID for Pix was not confirmed.
- Tax effects (Simples annex, the 2027 start of the consumption-tax reform, store withholding) need an accountant.

---

## 3. What do OTP by SMS, WhatsApp authentication, email and passkeys cost, how reliable are they, and what do WhatsApp policy and Meta's AI limits allow?

### Takeaway
WhatsApp authentication is R$0.035, about one tenth of Twilio SMS, and email is close to free. Phone possession is weak evidence of identity because numbers can be reassigned after six months and SIM-swap biometrics are not mandatory until end-2027; WhatsApp's opt-in and debt-collection rules matter more than its price.

### Cited Findings

**Unit costs**

| Channel | List price | BRL | Label | Source, date |
|---|---|---|---|---|
| WhatsApp authentication | R$0.0350 per delivered message | 0.035 | FACT | [Meta pricing and BRL rate card](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing), effective 2026-10-01 |
| WhatsApp utility | R$0.0350 | 0.035 | FACT | same |
| WhatsApp service (free-form reply) | R$0.0350 after 1,000 free/number/month | 0.035 | FACT | same |
| WhatsApp marketing | R$0.3217 | 0.322 | FACT | same |
| SMS, Twilio to Brazil | US$0.0599/segment | 0.347 | FACT | [Twilio](https://www.twilio.com/en-us/sms/pricing/br), "current as of November 2026" |
| SMS, local providers | SMSDev from R$0.11, R$0.07 above 250k; SMSGo US$0.0286 down to 0.0144 | 0.07–0.17 | VENDOR (competitor comparison) | [SMSGo](https://smsgo.com.br/en/comparar/preco-api-sms), 2026 |
| Twilio Verify, SMS | US$0.05 per success + SMS | about 0.64 | FACT + calculation | [Twilio Verify](https://www.twilio.com/en-us/verify/pricing), accessed |
| Email, Amazon SES | US$0.16/1,000 (Essentials) or 0.10 à la carte | about 0.0009 | FACT | [SES](https://aws.amazon.com/ses/pricing/), plans dated 2026-07-21 |
| Passkeys | No vendor fee needed if self-hosted; Twilio lists a pilot without a fee | about 0 | INFERENCE | [Twilio Verify](https://www.twilio.com/en-us/verify/pricing), accessed |

- [FACT] The Meta card dated 2027-01-01 keeps all four Brazilian rates unchanged. Volume discounts begin above 250,000 utility or 500,000 authentication messages/month — [Meta pricing, BRL rate cards and tiers](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing) (effective 2026-10-01 and 2027-01-01).
- [FACT] Since 2026-10-01 service messages and utility messages inside the 24-hour window are charged again. A click-to-WhatsApp ad opens a free window of up to 7 days. BRL billing began 2026-07-01, and eligible Brazilian accounts must migrate by 2027-06-30 or delivery stops on 2027-07-01 — [Meta pricing](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing) (accessed).
- [FACT] Brazil has no higher authentication-international rate — [Meta](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing/authentication-international-rates) (accessed).
- [FACT] Resellers mark up heavily: ZapSign charges R$0.50 per WhatsApp send, 14 times Meta's rate — [ZapSign](https://zapsign.com.br/precos) (accessed). Asaas charges R$0.55 per WhatsApp notification — [Asaas](https://www.asaas.com/precos-e-taxas) (accessed).

**WhatsApp rules**
- [FACT] A business may message only people who gave their number or username **and** opted in. Conversations start only with approved templates. Automation needs a clear escalation path to a human — [Business Messaging Policy](https://whatsappbusiness.com/policy/) (updated 2026-09-23).
- [FACT] The policy prohibits using WhatsApp for Business to facilitate "payday loans, paycheck advances, peer-to-peer lending, **debt collection**, and bail bonds", irrespective of licenses held. It also bars asking for full card, financial-account or identity-document numbers — [Business Messaging Policy](https://whatsappbusiness.com/policy/) (updated 2026-09-23).
- [FACT] Utility must be non-promotional and either specific to or requested by the user, or essential to them. Meta's own payment-reminder example is a business's reminder about its own charge. Mixed content becomes marketing. Authentication templates are fixed text with **no URLs** — [template categorization](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/template-categorization) (accessed).
- [FACT] OTP codes expire in 1–90 minutes and go only to the primary device. Autofill is one-tap on Android and by keyboard suggestion on iOS 26+ — [authentication templates](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/authentication-templates/authentication-templates) (accessed).
- [FACT] New business portfolios may initiate to 250 unique numbers per rolling 24 hours, rising to 2,000 after business verification or a quality path — [messaging limits](https://developers.facebook.com/documentation/business-messaging/whatsapp/messaging-limits) (accessed).
- [FACT] With WhatsApp usernames, phone numbers can be absent from webhooks and users get a business-scoped ID. **Authentication templates still require a phone number.** The ID regenerates when the number changes — [business-scoped user IDs](https://developers.facebook.com/documentation/business-messaging/whatsapp/business-scoped-user-ids/) (updated 2026-11-05).

**Meta's limits on AI assistants**
- [FACT] Section 4.7 bars providers of LLMs and general-purpose assistants when AI is the "primary (rather than incidental or ancillary)" functionality, "as determined by Meta in its sole discretion", with exceptions for listed countries. A business may use an AI provider as a supplier, but WhatsApp data may not train models, except fine-tuning a model for that business's exclusive use — [Meta terms](https://www.facebook.com/legal/Meta-Terms-for-WhatsApp-Business-Platform?locale=en_US) (updated 2026-09-23).
- [FACT] Brazil is an exception with a fee: since 2026-03-11 "AI Providers" pay **R$0.3217 (US$0.0625) per service message**, and the card continues this after 2027-01-01 with no end date. It does not change what other businesses pay — [Meta AI-provider pricing and rate card](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing/ai-providers) (rate files updated 2026-12-15).
- [FACT] CADE's tribunal upheld the preventive measure and a R$250,000 daily fine over this fee — [CADE](https://www.gov.br/cade/en/matters/news/cade-upholds-daily-fine-against-meta-and-whatsapp-for-failure-to-comply-with-interim-measure) (2026-04-23). [SECONDARY] A federal court suspended the fine and ordered conciliation on 2026-04-30 — [Tecnoblog](https://tecnoblog.net/noticias/justica-impede-cade-de-multar-meta-por-limitar-ias-no-whatsapp/) (2026-05), [Zapvoxia chronology](https://zapvoxia.com.br/en/blog/chatgpt-whatsapp-ban-what-changed) (2026-09-24).
- [FACT] **On 2026-12-11 CADE opened a formal administrative proceeding against Meta** (case 08700.012397/2025-63). Meta will now present its defense, and no final decision exists — [CADE](https://www.gov.br/cade/pt-br/assuntos/noticias/cade-instaura-processo-administrativo-contra-a-meta-por-restricoes-a-oferta-de-servicos-de-inteligencia-artificial-no-whatsapp) (2026-12-11).
- [FACT] Meta's own Business Agent costs US$2 per million tokens, about 4–5 US cents per message — [Meta pricing](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing) (accessed).

**Reliability and account-takeover risk**
- [VENDOR, no method] Delivery in Brazil: SMS 95–98% on Tier-1 routes, WhatsApp 98–99%, voice 90–93% — [BulkSMS](https://bulksms.com.br/en/blog/sms-whatsapp-voice-otp-comparison-brazil) (undated, accessed).
- [VENDOR, unsourced] Ride-hailing app 99 moved urban OTP to WhatsApp, with 6% better delivery and 34% fewer "not received" tickets — [Message Central](https://www.messagecentral.com/en-in/blog/sms-otp-vs-whatsapp-otp-best-channel-for-delivery-security) (2025-07-24).
- [SURVEY] WhatsApp is installed on 98.3% of Brazilian smartphones — [Mobile Time/Opinion Box](https://www.mobiletime.com.br/noticias/23/06/2026/whatsapp-respostas/) (2026-06-23).
- [FACT] **Number recycling:** released numbers may not be reassigned for at least 6 months, unless back to the last holder (item 22.1) — [Anatel Ato 12.712/2024](https://informacoes.anatel.gov.br/legislacao/index.php/component/content/article?id=2140) (2024-09-04).
- [SECONDARY] **SIM swap:** Anatel norm GT-SEG.2026.11 requires face biometrics for new prepaid lines by 2027-09-30; for postpaid, portability and SIM swaps by 2027-12-31; re-registration by 2028-12-31; suspension of unregularized lines from January 2029 — [Teletime](https://teletime.com.br/28/10/2026/anatel-torna-reconhecimento-facial-obrigatorio-na-validacao-de-linhas-moveis/) (2026-10-28).
- [FACT] NIST classifies phone-network OTP as a *restricted* authenticator, tells verifiers to consider SIM change and porting, and says email "SHALL NOT be used for out-of-band authentication" (address validation and recovery codes are exempt). This is a US standard, used here as a benchmark — [NIST SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html) (2025, accessed).
- [VENDOR] Passkeys may be unavailable or fail in embedded WebViews; a system-browser handoff is safer — [Corbado](https://www.corbado.com/blog/passkeys-in-app-browsers) (accessed) [SNIPPET].

### Inferences

| Channel | Reliability | SIM swap | Recycled number | Role |
|---|---|---|---|---|
| WhatsApp OTP | High, vendor claims only | Exposed, since WhatsApp accounts can be re-registered by SMS | Exposed | Default first verification |
| SMS OTP | Good, with operator-route variance | Directly exposed | Directly exposed | Fallback, rate-limited |
| Email link or code | Depends on inbox and spam; some invitees rarely use email | Not exposed | Not exposed | Recovery and copy of the accepted version |
| Passkey | Good in system browsers, uncertain in WebViews | Not exposed | Not exposed | Offer after first success; never required to accept |

- [INFERENCE] A verified phone proves control of a number at a moment. On a SIM or number-change signal, or long inactivity, a phone OTP alone should not reopen agreement history: require a second factor or the original device.
- [INFERENCE] **The platform should not cold-message invitees.** They have not opted in, the template may be priced as marketing, and the 250-number cap applies. The creator should share from their own WhatsApp; the invitee can opt in to updates after opening.
- [INFERENCE] **Payment reminders are the biggest WhatsApp policy risk.** Reminding B that they owe A can be read as debt collection on behalf of a third party. Launch with push, email and a creator-sent share button; get written Meta or provider confirmation before sending "you owe" templates. Neutral "milestone updated" notices to opted-in parties are a safer starting point.
- [INFERENCE] An AI drafting aid in the app is outside the WhatsApp clause. An assistant on WhatsApp whose main job is drafting agreements could be classed as an AI Provider at R$0.3217 per reply, about 9 times the normal rate, under live litigation. Do not build the product around it.

### Gaps
- No independent Brazilian OTP completion data by channel or carrier.
- No trustworthy SIM-swap incidence figure. Blog claims of +23% and +34% for 2026 conflicted and were untraceable, so they are excluded.
- The Anatel biometric norm was read through press, not the original.
- Zenvia and Infobip prices are quote-only, and local SMS prices were not confirmed on provider pages.
- Twilio's Verify page gives two different WhatsApp channel fees (US$0.0034 and 0.0147).
- Provider fees and platform markups for WhatsApp are excluded: the model assumes direct Cloud API.

---

## 4. How do previews, in-app browsers and scanners affect invite links, and how does fear of scams affect acceptance?

### Takeaway
Any GET on an invite can come from a machine, so it must never consume a token, count as a view or accept. Brazilians are unusually exposed to and afraid of scams, but I found no measured effect on link acceptance, so this is the most important thing to test before building.

### Cited Findings

**Previews and scanners**
- [FACT] Microsoft Safe Links scans URLs before delivery, rewrites them, checks them at click and detonates URLs without reputation in the background — [Microsoft Learn](https://learn.microsoft.com/en-us/defender-office-365/safe-links-about) (updated 2026-12-05).
- [SECONDARY] Chat preview fetches can consume single-use or time-limited links before the recipient opens them — [Safeguard](https://safeguard.sh/resources/blog/a-link-is-fetched-before-anyone-clicks-it) (2026-09-18).
- [SECONDARY, practitioner reports] WhatsApp's preview fetcher uses a bare `WhatsApp/2.x` user agent, while in-app browsers append a similar token to a full browser user agent, so substring bot detection misclassifies humans — [developer report](https://github.com/kudzimusar/wewed/pull/225), [second report](https://github.com/digitalalharbi/CampaignsHub/pull/592) (accessed) [SNIPPET].

**Universal links and app links**
- [FACT] iOS: a universal link opens the app if installed, otherwise the default browser. The user's long-press choice becomes the default for that domain. A typed URL never opens the app. A same-domain tap inside a browser stays in the browser, so a different subdomain is needed to hop. Third-party browsers may not support universal links. The association file cannot redirect and is cached through Apple's CDN, rechecked about weekly — [Apple TN3155](https://developer.apple.com/documentation/technotes/tn3155-debugging-universal-links) (revised 2025-05-15).
- [FACT] Android: verified App Links open the app without a chooser and otherwise the website. Dynamic rules need Android 15+ and Google services. A bug that made some devices ignore server-side exclusions was fixed in September 2026 — [Android Developers](https://developer.android.com/training/app-links/about) (accessed).
- [SECONDARY] WhatsApp for iOS is developing an optional in-app browser for **all** chat links with its own cookies and cache; it was not yet public — [9to5Mac](https://9to5mac.com/2026/10/19/whatsapp-may-soon-let-iphone-users-open-any-link-in-an-in-app-browser/) (2026-10-19).
- [SECONDARY] Today WhatsApp usually hands links to the operating system, while Instagram-style in-app browsers often block the app hand-off — [Linkrunner](https://linkrunner.io/blog/universal-links-app-links-break-in-app-browsers) (accessed) [SNIPPET].
- [FACT] Meta says it uses AI to detect content redirecting to pages that mimic legitimate sites — [Meta](https://about.fb.com/news/2026/03/meta-launches-new-anti-scam-tools-deploys-ai-technology-to-fight-scammers-and-protect-people/) (2026-03-11).

**Scam fear**
- [SURVEY] GASA 2026 (Brazil n=1,170, March–April 2026): **67% fear falling for a scam** (58% globally); only **42% trust their ability to spot one** (69% globally); 17% are approached several times a day (10% globally) — [TI Inside on GASA](https://tiinside.com.br/19/11/2026/brasil-esta-entre-os-tres-paises-com-maior-exposicao-diaria-a-golpes-aponta-gasa/) (2026-11-19).
- [SURVEY] In the same study 55% of those exposed interacted in some way, from opening a message to clicking, and 61% of exposed South Americans were approached through WhatsApp — [ES Hoje](https://eshoje.com.br/brasil/2026/11/brasil-tentativas-de-golpe/) (2026-11) [SNIPPET].
- [SURVEY] 83.2% fear being a fraud victim (Anuário Brasileiro de Segurança Pública, 20th edition); 69.1% say they check Reclame Aqui before paying — [Correio](https://www.correio24horas.com.br/economia/golpes-com-inteligencia-artificial-e-pix-falso-ameacam-compras-da-black-friday-veja-como-se-proteger-1126) (2026-11-18).
- [FACT: published advice] A 2026 fact-checker study of scams finds external links and fake pages dominant and Pix central, and advises people **not to click links received in messaging apps without prior verification** and to check for official domains — [Agência Lupa](https://uploads.agencialupa.org/2026/06/RELATORIO-GOLPES-2026.pdf) (June 2026).

### Inferences

**Design consequences**

| Failure | Consequence | Mitigation |
|---|---|---|
| Preview or scanner fetches a one-time link | Real invitee sees "already used" | GET is idempotent; consume only after explicit POST and participant verification |
| Preview counted as a view | False "seen" in a dispute record | Log "link fetched" separately; record a view only after human interaction, and never treat it as acceptance |
| Open Graph exposes terms | Names, amounts and terms leak into chats and notifications | Generic preview: product and "convite para revisar", no terms |
| Link forwarded | Wrong person accepts | Bind acceptance to a verified participant; revocable token |
| In-app browser | Session lost, passkey fails, file upload fails | Full accept flow without passkey, cookie persistence or install; "open in browser" escape |
| Universal link captures invite | Invitee lands in an app signed in as someone else | Handle account mismatch; consider a separate host or excluded paths for invitations |
| Email scanner submits or follows | Phantom action | No state change on GET or on page-load script |

**Scam fear.** The product's message looks like a scam: an unfamiliar link, someone's name, an amount, a request for a code. Likely levers, all untested:
- The creator's own chat is the trust anchor; send a personal sentence before the link.
- Use one short, stable .com.br domain and never a shortener.
- Show terms before asking for a phone or code.
- State that the service never asks for Pix, bank details or CPF, and never show a Pix key on the first screen.
- Offer a path to verify by typing the domain and entering a short code.
- Make no "tamper-proof" or legal-validity claims.

Payment-related features on the invitee's first screen probably cost acceptance.

### Gaps
- **No Brazilian study measuring how often legitimate invite links are not clicked out of fear.**
- WhatsApp publishes no preview-crawler specification and no current statement of in-app browser behavior. Test on real iOS and Android devices.
- The Reclame Aqui original survey returned HTTP 403 and was not used.

---

## 5. Which acquisition channels work, and at what CAC?

### Takeaway
Invites and trade communities are the only channels with a plausible path to a CAC under R$50 per payer, and both are unproven. Accountants and Sebrae reach a minority at formalization, while paid search, installs and creators look uneconomic as primary channels at this price.

### Cited Findings

**CAC evidence**
- [VENDOR, primary disclosure, old] GetNinjas reported a blended CAC of **about R$29** in Q1 2021: all professional plus all customer acquisition spend, divided by new professionals. It also claimed LTV/CAC near 4x on 92% gross margin. It is a lead marketplace, not a subscription app — [1Q21 earnings call](https://api.mziq.com/mzfilemanager/v2/d/81192bab-d14c-48cb-a1aa-53cb37019274/06614a11-12f4-af0d-dd4d-81ad290cffc1?origin=1) (May 2021).
- [VENDOR, weak method] Brazilian B2B SaaS SMB CAC R$3,000–12,000, a sales-led figure unsuited to this product — [Baita](https://baita.ac/tudo-sobre/benchmarks-saas) (2026).
- [VENDOR, no sample] Google Ads CPC seen in one consultant's client accounts: legal R$5–15, financial R$6–20, beauty R$1–4, education R$2–6 — [André Rocha](https://andrerochaconsultor.com.br/trafego-pago/estatisticas-google-ads-brasil-2026/) (updated 2026).
- [VENDOR] Brazil cost per install roughly US$0.80–2.00 across categories — [SEM Nexus](https://semnexus.com/cpi-by-country-where-app-budget-goes-furthest-2026) (2026) [SNIPPET].
- [VENDOR] Brazilian creator quotes: about R$20–80 per 1,000 followers for a Reel, and a declared-starting-price median of R$150 among 1,330 creators surveyed February–September 2026 — [Inteligência Setorial](https://inteligenciasetorial.com.br/marketing/quanto-cobrar-por-publipost-no-tiktok/) (2026) [SNIPPET; attribution between the pages in that search was unclear, so low confidence].

**Partners**
- [SURVEY] When registering as MEI, 55.4% had no help, **14.7% were helped by Sebrae, 14.4% by an accountant**, 7.5% by friends or family and 6.4% by city hall or associations — [Sebrae Perfil MEI 2026](https://datasebrae.com.br/wp-content/uploads/2026/10/Relatorio_Perfil-MEI_Sebrae_2026_vf.pdf) (August 2026).
- [FACT] Sebrae Minas has a permanent public call (01/2026) to list working solutions already used by end customers in its portfolio. It requires a formed company, has three phases and ten steps, and guarantees no contract — [Agência Sebrae MG](https://mg.agenciasebrae.com.br/inovacao-e-tecnologia/sebrae-minas-abre-edital-para-atracao-de-startups-e-solucoes-inovadoras/) (2026-05-29, updated 2026-06-11).
- [VENDOR] Omie pays accountants recurring commission, shown as 10% at the lower tiers, while the referred client stays active — [Omie terms](https://www.omie.com.br/termos-e-condicoes-conexao-contadores/) (accessed) [SNIPPET; percentages not visible on fetch]. Conta Azul runs a tiered free accountant program — [Conta Azul](https://contaazul.com/contadores/parceria/) (accessed) [SNIPPET].

**SEO competition**
- [FACT] A search on 2026-12-16 for a free autônomo service-contract template returned Rocket Lawyer, DocuSign, Contabilizei, Conta Azul, Cora, Deel and Contajá, several with free downloads — [DocuSign](https://www.docusign.com/pt-br/modelos/contrato-de-prestacao-de-servicos), [Contabilizei](https://www.contabilizei.com.br/contabilidade-online/contrato-de-prestacao-de-servico/), [Conta Azul](https://contaazul.com/materiais-gratuitos/modelo-contrato-prestacao-servico/), [Cora](https://www.cora.com.br/blog/contrato-de-servico/) (accessed).

**Viral loop**
- [VENDOR] A generic B2B referral benchmark reports 4.8% share and 7% signup rates, a different mechanism from document recipients — [Extole](https://docs.extole.com/docs/extole-dashboards-metrics) (accessed) [SNIPPET].
- [FACT] Free branding on shared documents is standard: Tratelo adds a footer and OLLI a badge on free plans — [Tratelo](https://tratelo.com.br/), [OLLI](https://olliorcamentos.online/) (accessed).

### Inferences

All CAC values here are **estimates from stated assumptions, not observed benchmarks**. CAC per payer = cost per click or install ÷ signup rate ÷ signup-to-paid rate.

| Channel | Assumptions | CAC per signup | **CAC per payer** | Judgment |
|---|---|---|---|---|
| Invitee becomes creator | No media; R$500–2,000/month of product and incentive effort over 100–500 signups | R$1–20 | R$25–500 at 4% paid; near zero marginal | Best lever; the loop needs proof |
| Trade communities, supply stores, WhatsApp groups | R$1,000 per activation (time and material), 30–150 signups | R$7–33 | R$165–825 at 4%; R$70–330 if targeting lifts paid to 10% | Best first manual channel; never scrape or spam groups |
| Contract-template SEO | R$3,000/month content, 100–600 signups after 6–9 months | R$5–30 | R$125–750 at 4% | Crowded head terms; try trade-specific long tail |
| Creators in a trade | R$150–1,600 per post, 50–100 clicks, 10–15% signup | R$10–320 | R$250–32,000 at 1–4% paid (middle case about R$2,800) | Test only for performance fees or barter |
| Accountants | R$50–150 one-off bounty per payer, or 10–20% recurring, plus about R$20–50 of sales time | not applicable | R$70–200 | Measurable, but 14% help at formalization and MEIs need no accountant |
| Sebrae | R$3,000–10,000 of staff time per state, 50–300 payers | not applicable | R$10–200 | Credibility; slow; needs product in use first |
| Paid search | CPC R$1 / 3 / 8; signup 15 / 10 / 5%; paid 4 / 2.5 / 1% | R$7 / 30 / 160 | **R$167 / 1,200 / 16,000** | Use only for message testing |
| App installs | R$4.63 / 8.10 / 11.57; 70% signup; paid 4 / 2.5 / 1% | R$7 / 12 / 17 | **R$165 / 463 / 1,653** | Installs are the wrong top of funnel for a web-accept product |

- [INFERENCE] **Loop math:** k = distinct new counterparties per creator × acceptance × recipient-to-creator rate. With 5 × 0.65 × 0.05, k is about 0.16, which lowers effective CAC by 16% and does not create self-sustaining growth. Reaching k = 1 at that acceptance would need about 31% of acceptors to become creators, or far more counterparties. Plan for amplification, not virality.
- [INFERENCE] Service professionals' customers are mostly consumers, so most invitees are not future professional creators. The loop is stronger in B2B2B trades (contractor to subcontractor, event planner to suppliers).
- [INFERENCE] Suggested order:
  1. 20–30 hand-recruited creators in one or two trades where agreements change midway (renovation, events, custom furniture).
  2. Invite loop.
  3. Trade-specific templates on the web.
  4. Accountant pilot.
  5. Sebrae call once there is real usage.
  6. Paid media only after observed contribution LTV supports it.
- [INFERENCE] Position on "combine e acompanhe" (agree and follow up), not debt recovery: the latter collides with WhatsApp policy and worsens invitee trust.

### Gaps
- No current, channel-specific CAC for Brazilian MEI apps. The only primary figure is from 2021 and a different model.
- No recipient-to-sender benchmark for e-signature or agreement products.
- No keyword volumes: they need tool accounts, which the brief ruled out.
- No evidence on accountant or Sebrae referral conversion.
- No data on trade-community conversion.

---

## 6. What does each agreement cost to serve, where is break-even under three scenarios, and which experiments should validate it?

### Takeaway
An agreement costs about R$0.14 lean, R$0.68 base or R$3.14 adverse to serve, with support, storage and channel choice mattering more than the OTP. The base case breaks even at about 756 payers for R$8,000/month of operating cost before acquisition, or about 2,640 once churned payers are replaced at a R$120 CAC, and it fails with only modest deterioration.

### Cited Findings
- [FACT] Price inputs: WhatsApp R$0.035 and R$0.3217 — [Meta rate card](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing) (2026-10-01); SMS US$0.0599 — [Twilio](https://www.twilio.com/en-us/sms/pricing/br) (November 2026); email US$0.16/1,000 — [SES](https://aws.amazon.com/ses/pricing/) (accessed).
- [FACT] Object storage in São Paulo: US$0.0405/GB-month (first 50 TB), about R$0.234 — [AWS S3 price data](https://b0.p.awsstatic.com/pricing/2.0/meteredUnitMaps/s3/USD/current/s3.json), as used by the [S3 pricing page](https://aws.amazon.com/s3/pricing/) (accessed).
- [FACT] Store and processor fees as cited in section 2: [Apple](https://developer.apple.com/support/app-distribution-in-brazil/), [Google](https://support.google.com/googleplay/android-developer/answer/112622?hl=en), [Stripe](https://stripe.com/br/pricing) (accessed).
- [VENDOR] Conversion anchors: freemium median 2.1%, top quartile 4.5% — [RevenueCat](https://www.revenuecat.com/state-of-subscription-apps/) (2026).

### Inferences

Everything in this section is [INFERENCE]. Every input other than the unit prices is [ASSUMPTION].

#### A. Variable cost per agreement sent, two parties, whole life

| Input [ASSUMPTION] | Lean | Base | Adverse |
|---|---|---|---|
| WhatsApp OTPs, both parties, amortized | 1.3 | 2.0 | 2.0 |
| SMS OTPs | 0.05 | 0.20 | 2.5 |
| Emails | 8 | 10 | 12 |
| WhatsApp utility notices | 0 | 6 | 14 |
| WhatsApp marketing (platform-sent invite) | 0 | 0 | 1 |
| Evidence stored | 5 MB for 24 months | 15 MB for 36 months | 40 MB for 60 months |
| Support contacts × cost each | 0.5% × R$6 | 2% × R$8 | 5% × R$12 |
| Gross-up on USD invoices (taxes, IOF, FX) | 15% | 15% | 15% |

| Cost, R$ | Lean | Base | Adverse |
|---|---|---|---|
| WhatsApp OTP | 0.046 | 0.070 | 0.070 |
| SMS | 0.020 | 0.080 | 0.997 |
| Email | 0.009 | 0.011 | 0.013 |
| WhatsApp utility | 0 | 0.210 | 0.490 |
| WhatsApp marketing | 0 | 0 | 0.322 |
| Storage | 0.032 | 0.146 | 0.647 |
| Support | 0.030 | 0.160 | 0.600 |
| **Total** | **0.136** | **0.676** | **3.138** |
| Total excluding support | 0.106 | 0.516 | 2.538 |

- Compute, database, backups, monitoring and bandwidth are in fixed cost. AI drafting is excluded, pending privacy approval. WhatsApp assumes direct Cloud API without provider markup.
- If the six base notices were billed as marketing, base cost rises from R$0.68 to **R$2.40**.
- If all base OTPs went by SMS, it rises to **R$1.40**.
- Compressing images and capping evidence size matters as much as choosing an OTP channel.

#### B. Subscription unit economics

Formulas:
- Net price = P × (1 − fee − tax)
- Contribution per payer-month = net price − 8 × paid cost − ((1 − p)/p) × free agreements × free cost
- LTV = contribution ÷ monthly churn
- Maximum CAC = LTV ÷ 3
- Break-even payers = fixed cost ÷ contribution
- With replacement = fixed cost ÷ (contribution − churn × CAC × (1 − k))

| Input [ASSUMPTION] | Adverse | Base | Favorable |
|---|---|---|---|
| Price P per month | R$19.90 | R$24.90 | R$29.90 |
| Blended payment fee | 15% (all store) | 10% (mixed) | 6% (mostly web) |
| Tax on gross revenue | 15.5% | 10% | 6% |
| Paid share p of active creators | 2% | 4% | 7% |
| Agreements per payer-month | 8 | 8 | 8 |
| Cost tier, payer agreements | adverse R$3.138 | base R$0.676 | lean R$0.136 |
| Agreements per free creator-month | 1.5 | 1.2 | 1.0 |
| Cost tier, free agreements | base R$0.676 | lean R$0.136 | lean R$0.136 |
| Monthly payer churn | 10% | 7% | 5% |
| CAC per payer before the loop | R$400 | R$120 | R$60 |
| Loop factor k | 0.02 | 0.10 | 0.20 |

| Output | Adverse | Base | Favorable |
|---|---|---|---|
| Net price | R$13.83 | R$19.92 | R$26.31 |
| Cost to serve the payer | R$25.10 | R$5.41 | R$1.09 |
| Cost of free users per payer | R$49.71 | R$3.92 | R$1.81 |
| **Contribution per payer-month** | **−R$60.98** | **R$10.59** | **R$23.42** |
| Contribution LTV | negative | R$151 | R$468 |
| **Maximum CAC at 3:1** | none | **R$50** | **R$156** |
| Effective CAC assumed | R$392 | R$108 | R$48 |
| Margin after replacing churn | −R$100.18 | R$3.03 | R$21.02 |

#### C. Break-even

Two fixed-cost cases [ASSUMPTION]: R$8,000/month for operations only (infrastructure, accountant, legal and privacy retainer, tools, no salaries) and R$45,000/month with a small team.

| Payers needed (active creators in parentheses) | Adverse | Base | Favorable |
|---|---|---|---|
| R$8,000, before acquisition | never | **756** (18,900) | **342** (about 4,900) |
| R$8,000, replacing churn | never | **2,641** (66,025) | **381** (5,443) |
| New payers needed monthly at that size | not applicable | 185 | 19 |
| R$45,000, before acquisition | never | **4,250** (106,250) | **1,922** (about 27,500) |
| R$45,000, replacing churn | never | **14,852** (371,300) | **2,142** (30,600) |
| New payers needed monthly at that size | not applicable | 1,040 | 107 |

Break-even excludes the cash needed to acquire the installed base in the first place.

**Sensitivity around base**

| Change | Contribution | Max CAC | Payers at R$8k before acquisition | With replacement |
|---|---|---|---|---|
| Base | R$10.59 | R$50 | 756 | 2,641 |
| p = 2% | R$6.51 | R$31 | 1,230 | never |
| p = 7% | R$12.34 | R$59 | 649 | 1,674 |
| Price R$19.90 | R$6.59 | R$31 | 1,214 | never |
| Churn 10% | R$10.59 | R$35 | 756 | never |
| Churn 5% | R$10.59 | R$71 | 756 | 1,542 |
| CAC R$300 | R$10.59 | R$50 | 756 | never |
| All revenue through stores (15%) | R$9.34 | R$44 | 857 | 4,482 |
| All web percentage-priced Pix | R$12.61 | R$60 | 635 | 1,585 |
| Free creators send 3/month | R$4.71 | R$22 | 1,699 | never |
| Free users get base-cost service (WhatsApp notices, full storage and support) | −R$4.97 | none | never | never |
| Payer agreements at adverse cost | −R$9.10 | none | never | never |

What this says:
- The base case is viable but thin. A R$5 lower price, 10% churn, 2% conversion or a R$300 CAC each independently break it.
- **The free tier must be lean**: capped sends, email and push notices, small evidence quota.
- The base CAC assumption of R$120 is already above the R$50 ceiling, so the base case pays back (about 10 months on effective CAC) without reaching 3:1.

**Per-agreement alternative at R$4.90** (10% tax, before free usage, CAC and fixed cost)

| Cost tier | Contribution, 15% store fee | Contribution, 1.19% Pix | Paid agreements/month for R$8k, store |
|---|---|---|---|
| Lean | R$3.54 | R$4.22 | about 2,260 |
| Base | R$3.00 | R$3.68 | about 2,670 |
| Adverse | R$0.54 | R$1.21 | about 14,800 |

#### D. Validation experiments

Thresholds are proposed decision rules, not benchmarks. Fix them before looking at data; between pass and fail, iterate once and rerun. Intervals are 95% Wilson. Vendor spend, real charging and any processing of personal data need owner approval first, and no experiment should simulate a scam or fake a payment.

| # | Hypothesis | Method and sample | Pass | Fail | If it fails |
|---|---|---|---|---|---|
| 1 | The pain is frequent | 25 interviews in two trades, asking about the last three jobs | ≥15 had a scope, date or payment dispute in 90 days **and** ≥10 show an existing workaround | <8 with a recent dispute | Change segment before building |
| 2 | Creators will send to real clients | Concierge or clickable pilot, 30 creators, 3 weeks | ≥18 send one real agreement in 7 days and ≥10 send two or more in 21 days | <10 send any | Value is too low or timing is wrong |
| 3 | **Invitees trust the link** | 200 consented real invitations shared by creators | ≥65% accept, decline or request change within 72h (130/200, CI 58–71%) | ≤50% (100/200, CI 43–57%) | Fix trust; do not scale acquisition |
| 4 | Scam fear is manageable | Moderated test with 40 invitees; randomize personal message + clear domain against bare link | ≤6/40 say they would not open the better variant | ≥14/40 | Add code entry at typed domain or a different trust anchor |
| 5 | Links survive real environments | 2 iOS and 4 Android versions × WhatsApp, Business, Instagram, Gmail, Outlook with scanning, app installed and not | 0 consumed tokens, 0 false views or accepts, ≥98% reach review | Any false accept or consumed token | Release blocker |
| 6 | OTP works | 500 verifications, WhatsApp first with SMS fallback | ≥95% verified within 2 min; SMS ≤10% of sends | <90%, or SMS >25% | Change provider or order; remodel cost |
| 7 | People will pay | Real paid offer to 100 activated creators, randomized across three prices (directional per arm) | ≥15 pay overall (CI 9–23%) and R$24.90 is not materially worse than R$19.90 | ≤5 pay (CI 2–11%) | Per-agreement, or no business |
| 8 | Self-serve freemium converts | 500 organic signups, 60 days | ≥40 pay (8% of signups, CI 6–11%) | ≤15 (3%, CI 2–5%) | Rework gate. Signup-to-paid should beat the 4% of actives assumed in base |
| 9 | Payers stay | First 100 payers for 90 days | ≥80 still paying (about 7%/month churn or better) | <70 (about 11%/month or worse) | Episodic product: switch to packs or annual |
| 10 | The loop exists | 400 accepting invitees, 30 days | ≥30 send their own agreement (7.5%, CI 5–10.5%) | ≤12 (3%, CI 2–5%) | Remove virality from the plan |
| 11 | Each channel is affordable | R$1,000–2,000 or four weeks per channel, unique codes, 60-day attribution | Fully loaded CAC ≤R$50 per payer | >R$150, or 0 payers | Stop the channel |
| 12 | Accountants refer | 15 offices, 6 weeks | ≥5 refer and ≥15 activated creators in total | <2 refer | Drop as an early channel |
| 13 | Cost holds | Instrument 500 agreements | Variable cost ≤R$0.70 and support ≤2% | >R$1.50 or support >5% | Cut channels, storage and free tier |
| 14 | WhatsApp notices are permitted | Submit neutral templates and obtain written provider guidance on debt-collection scope (after vendor approval) | Approved as utility, written OK | Reclassified as marketing or refused | Push, email and creator-sent only |

Order: 1, 2 and 4 before building; 3 and 5 in the first usable version; 6, 13 and 14 in beta; 7 before investing in billing; 8–12 afterwards. Experiments 3 and 7 are the gates: if invitees will not act or activated creators will not pay, nothing else rescues the economics.

### Gaps
- Agreement frequency, message counts, evidence size, support rate, churn, tax rate and fixed costs are assumptions with no Brazilian source.
- Taxes need an accountant (Simples annex, taxes on imported services, the reform starting 2027).
- Support labor cost was not researched.
- The cost of disputes between parties (requests for exports, takedowns, legal orders) is not modeled and could dominate support.
- No legal review was done of debt-collection, consumer-law or LGPD implications of reminders.
