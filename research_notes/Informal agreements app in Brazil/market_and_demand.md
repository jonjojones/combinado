# Brazilian market and demand: recording and managing informal agreements between people

As of 2026-12-16. Scope is the owner's latest decision as relayed during research: **one product for general everyday agreements between any people, not a lending app, with no personal/professional split**; revenue from subscriptions, documentation and professional tools; a reputation element under consideration. This replaces two earlier framings (one beachhead only; then two audiences from day one).

The repository's rules changed during this research and were re-read before hand-back: the product is adults-only (18+), has no loan category, templates or language, and reputation score "design B" was approved by the owner on 2026-12-16 behind a feature flag and a written legal sign-off before any use of real data. Loans appear below as evidence and as a ranked comparison, not as a recommended feature.

Evidence tags used on every finding:
- **[F]** fact read in a primary dataset or document, or computed here from official microdata.
- **[S]** self-reported survey result, read at the publisher or in press coverage that gives the method. Says what people report, not what happened.
- **[A]** anecdote: an individual, self-selected forum post, read at the source.
- **[V]** vendor or interested-party claim.
- **[U]** UNVERIFIED: seen only in a search summary or a secondary page, original not read.
- **[I]** this researcher's inference or assumption.

## Bottom line: is the problem real, for whom, and where should acquisition start?

### Takeaway
The pain is real where money or paid work changes hands between people who know or half-know each other. Demand for a tool that records such agreements is **not demonstrated**, and for everyday non-money agreements (chores, favors, borrowed items) the evidence is close to absent. One product for anyone is workable as a product design but weak as an acquisition message: lead with paid jobs, starting with installation, repair and small renovation, with events and creative work as the parallel test.

### Cited Findings
- [F] 26.13M people were self-employed (conta própria) in Aug-Oct 2026, of whom 18.88M had no CNPJ — [IBGE SIDRA 6320](https://servicodados.ibge.gov.br/api/v3/agregados/6320/periodos/202610/variaveis/4090?localidades=N1%5Ball%5D&classificacao=11913%5Ball%5D)
- [F] 4.80M self-employed work mainly in project-type trades (3.64M construction, installation and repair; 0.51M events and creative; 0.65M knowledge freelance), Q3 2026, computed here from microdata — [IBGE PNAD Contínua microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)
- [F] 15.6% of Brazilians aged 15+ borrowed from family or friends in 2024, down from 24.7% in 2021 — [World Bank Findex](https://api.worldbank.org/v2/country/BRA/indicator/fin22b?format=json&source=28)
- [S] 41% of those who borrowed from friends or relatives said they still owed (Apr 2026, national n=2,002, subgroup size unpublished) — [Jornal de Brasília on Datafolha](https://jornaldebrasilia.com.br/noticias/economia/67-dos-brasileiros-dizem-ter-dividas-financeiras-e-21-parcela-em-atraso-segundo-datafolha/)
- [F] Brazilian quote and receipt apps for service providers reach 500K+ Android installs each ([Fazer Orçamento](https://play.google.com/store/apps/details?id=br.com.fazerorcamento&hl=pt_BR), [Orçamento de Serviços e Vendas](https://play.google.com/store/apps/details?id=br.com.informaisapp.servicos.vendas&hl=pt_BR)), while the two peer-loan record apps checked had [1K+](https://play.google.com/store/apps/details?id=com.projeto.emprestimoamigo&hl=pt_BR) and [10+](https://play.google.com/store/apps/details?id=com.lendoo.app&hl=pt_BR) (2026-12-16; two apps are not a market census).

### Inferences
- [I] **Who has the problem:** (1) providers and clients of priced, multi-step jobs; (2) people who lent money, a card or their name; (3) separated parents; (4) a long, shallow tail of everything else.
- [I] **Who would pay:** mostly (1), possibly (3). Not invitees, and rarely (2) or (4).
- [I] **What argues against the owner's decision:**
  - "Any agreement, anyone" has no search intent and no trigger moment.
  - Most everyday agreements are cheap to break and socially costly to formalize.
  - The free substitute (WhatsApp plus Pix) is nearly universal and has been accepted as evidence by at least one appeal court.
  - The best-evidenced personal pain (loans and name-lending) is the one the owner does not want to be defined by.
  - Subscriptions fit repeat users, and only providers clearly repeat.
- [I] **How to honor the decision anyway:** one account, one agreement object and free participation for anyone; paid features defined by usage (volume, documents, branding, recurring clients), not by a personal/professional account type; acquisition and templates led by jobs; personal uses discovered through crossover and measured, not assumed.
- [I] **Reputation:** no evidence of demand for interpersonal reputation was found. The owner has approved a private-by-default design behind a legal gate. This research found nothing showing users want it, so it should not be counted as a growth or revenue driver until tested.

### Gaps
- No survey, experiment or cohort found measures willingness to use or pay for this kind of product in Brazil. Primary research is mandatory before building on these numbers.

## How many informal workers, self-employed and MEIs are there, by trade, income and digital behavior?

### Takeaway
There are about 38.8M informal workers, 26.1M self-employed and about 17M MEI registrations; these overlap and must not be added. The median self-employed worker earns about R$2,000 a month, which caps subscription pricing.

### Cited Findings

#### Stock, Aug-Oct 2026 (rolling quarter)
- [F] Occupied: 103.677M. Self-employed: 26.129M, of whom 7.250M with CNPJ and 18.879M without. A year earlier: 25.903M, 6.917M and 18.987M. Private employees without carteira 13.745M; domestic workers without carteira 4.213M; employers without CNPJ 0.780M; unpaid family workers 1.226M — [SIDRA 6320](https://servicodados.ibge.gov.br/api/v3/agregados/6320/periodos/202510%7C202610/variaveis/4090?localidades=N1%5Ball%5D&classificacao=11913%5Ball%5D)
- [F] Informality rate 37.5%, from 37.8% a year earlier — [SIDRA 8513](https://servicodados.ibge.gov.br/api/v3/agregados/8513/periodos/202510%7C202610/variaveis/12466?localidades=N1%5Ball%5D). The components above sum to 38.843M, matching that rate.
- [F] Mean habitual income, main job: self-employed R$3,146; with CNPJ R$5,289; without R$2,323; all occupied R$3,698; domestic without carteira R$1,306 — [SIDRA 6389](https://servicodados.ibge.gov.br/api/v3/agregados/6389/periodos/202610/variaveis/5932?localidades=N1%5Ball%5D&classificacao=11913%5Ball%5D)
- [F] Self-employed by sector, 2025: services 12.186M, commerce and vehicle repair 4.767M, construction 3.555M, agriculture 3.392M, industry 2.200M — [SIDRA 7249](https://servicodados.ibge.gov.br/api/v3/agregados/7249/periodos/2025/variaveis/all?localidades=N1%5Ball%5D&classificacao=888%5Ball%5D)
- [F] CNPJ coverage among self-employed, 2025: 27.1% overall, construction 14.8%, services 33.5%, commerce 36.7%, agriculture 6.5% — [SIDRA 8679](https://servicodados.ibge.gov.br/api/v3/agregados/8679/periodos/2025/variaveis/12539?localidades=N1%5Ball%5D&classificacao=888%5Ball%5D)

#### By trade, Q3 2026 (Jul-Sep)
Method: [F] computed here from the [PNAD Contínua Q3 2026 microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip) (released 2026-11-18), weight V1028, main job, self-employed only (65,184 sample records). Weighted totals reproduce [SIDRA 4097](https://servicodados.ibge.gov.br/api/v3/agregados/4097/periodos/202603/variaveis/4090?localidades=N1%5Ball%5D&classificacao=11913%5Ball%5D) exactly (103.638M occupied; 26.122M self-employed). Code names from the [IBGE occupation list](https://ftp.ibge.gov.br/Censos/Censo_Demografico_2010/metodologia/anexos/anexo_7_ocupacao_cod.pdf). Income is nominal; medians are R$50-bin lower bounds. No confidence intervals were computed; rows under about 300 records are imprecise.

| Occupation (COD) | Self-employed | Records | CNPJ | Higher educ. | Under 50 | Mean R$/month | Median R$/month |
|---|---:|---:|---:|---:|---:|---:|---:|
| Shopkeepers (5221) | 1,997K | 5,014 | 50% | 14% | 55% | 2,986 | 2,000 |
| Masons (7112) | 1,904K | 4,476 | 14% | 3% | 58% | 2,636 | 2,000 |
| Car, taxi and van drivers (8322) | 1,508K | 3,021 | 23% | 15% | 71% | 3,283 | 3,000 |
| Beauty treatment (5142) | 1,303K | 2,711 | 25% | 13% | 88% | 2,059 | 1,600 |
| Hairdressers (5141) | 895K | 1,870 | 36% | 6% | 80% | 2,596 | 2,000 |
| Motorcycle drivers (8321) | 820K | 1,695 | 15% | 4% | 88% | 2,262 | 2,000 |
| Door-to-door sellers (5243) | 709K | 1,807 | 23% | 14% | 62% | 2,176 | 1,600 |
| Lawyers (2611) | 584K | 1,312 | 45% | 100% | 69% | 7,429 | 5,000 |
| Construction laborers (9313) | 525K | 1,132 | 4% | 2% | 78% | 1,558 | 1,500 |
| Painters (7131) | 482K | 1,000 | 16% | 3% | 66% | 2,661 | 2,000 |
| Vehicle mechanics (7231) | 480K | 1,062 | 36% | 5% | 67% | 3,334 | 2,500 |
| Bakers and confectioners (7512) | 472K | 1,066 | 22% | 14% | 72% | 1,783 | 1,500 |
| Building electricians (7411) | 237K | 517 | 29% | 5% | 67% | 2,832 | 2,500 |
| Cabinetmakers (7522) | 185K | 412 | 34% | 9% | 51% | 3,041 | 2,500 |
| Event organizers (3332) | 154K | 262 | 56% | 33% | 77% | 4,630 | 3,500 |
| IT installers and repairers (7422) | 120K | 266 | 34% | 9% | 78% | 2,979 | 2,000 |
| Graphic and multimedia designers (2166) | 114K | 211 | 58% | 49% | 91% | 4,714 | 3,000 |
| Photographers (3431) | 109K | 224 | 45% | 36% | 87% | 3,508 | 3,000 |
| Audiovisual technicians (3521) | 95K | 167 | 54% | 32% | 88% | 3,770 | 2,500 |
| Plumbers (7126) | 50K | 106 | 29% | 5% | 54% | 3,054 | 2,700 |

- [F] All self-employed: median about R$2,000; 34.2% below R$1,621, 37.7% R$1,621-3,241, 10.1% R$3,242-4,862, 12.4% R$4,863-8,104, 5.6% R$8,105 or more. 65.6% are under 50, 19.0% have higher education, 33.5% at most elementary schooling, 85.7% are urban — [same microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)
- [F] Diaristas mostly do not appear as self-employed: PNAD classes them as domestic workers (4.119M without carteira in Q3 2026, a group that also includes informal monthly workers) — [SIDRA 4097](https://servicodados.ibge.gov.br/api/v3/agregados/4097/periodos/202603/variaveis/4090?localidades=N1%5Ball%5D&classificacao=11913%5Ball%5D)

#### MEI
- [F, via compiler] 17,075,033 active MEI registrations in 2026 (+1.9%, against +21.8% in 2019). Services 55.9%, commerce 24.0%, industry 10.0%, construction 9.5%. Top activities: hairdressers 942,366; clothing retail 823,231; sales promotion 739,477; masonry 699,567; administrative support 511,063 — [Fecomércio-MG from Portal do Empreendedor, Jul 2026](https://fecomerciomg.org.br/wp-content/uploads/2026/07/Estudo-sobre-o-MEI-2026.pdf). The report's sector counts sum to about 15.6M, short of its own headline, so use the shares with care.
- [U] The government cited 17.56M in October 2026 — [secondary blog](https://leandrodaroit.com.br/2026/10/18/quantos-mei-tem-no-brasil/)
- [S] 91.2% of MEIs had the MEI as only or main income in Aug 2026 (n=2,001; 67% e-mail, 33% phone; not a probability sample) — [Sebrae/FGV](https://datasebrae.com.br/wp-content/uploads/2026/09/Apresentacao-Sondagem-Economica-SEBRAE-MEI-Ago26.pdf)
- [F] The revenue ceiling in force as of the ministry page (updated 2026-09-16) was R$81,000 a year — [gov.br](https://www.gov.br/memp/pt-br/teto-do-mei). [U] Congress approved R$110K for 2027 and R$140K for 2028 on 14-15 Oct 2026; sanction not verified — [Correio](https://www.correio24horas.com.br/brasil/senado-aprova-teto-do-mei-de-ate-r-140-mil-e-perdao-de-dividas-veja-o-que-muda-1026)

#### Digital behavior
- [S] Small-business financial control: spreadsheet 30%, paper notebook 25%, app or system 20%, accountant 13%, none 10%. 61% pay business expenses from personal accounts; construction and industry 64%. Published 2026-01-07, 2025 data — [Sebrae](https://agenciasebrae.com.br/cultura-empreendedora/61-dos-empreendedores-brasileiros-fazem-pagamentos-da-empresa-com-a-conta-pessoal/). [U] n about 6,200 — [Diário do Comércio](https://diariodocomercio.com.br/negocios/sebrae-pequenos-negocios-ainda-misturam-financas/)
- [U] WhatsApp is the online sales channel for 75% of MEIs or 82% of small businesses, depending on the cut (Pulso, Feb-Mar 2026, n=8,273) — [Movimento Econômico](https://movimentoeconomico.com.br/empreendedorismo/2026/04/17/whatsapp-nao-salva-o-caixa-meis-faturam-12-menos-em-2026/), [R1](https://r1group.com.br/insights/whatsapp-82-por-cento-pequenos-negocios-sebrae-2026/)
- [S] About 1 in 4 WhatsApp users has a Business account; of those 47% use it for scheduling, 50% for customer service, 48% for sales (Jul 2026, n=1,000 online, ±3 pp) — [Opinion Box](https://blog.opinionbox.com/pesquisa-whatsapp-no-brasil/)

### Inferences
- [I] MEI registrations (17.1M) far exceed self-employed people with a CNPJ as main job (7.25M). The gap reflects side activities, employers, employees holding MEIs and dormant registrations. **MEI count is not a headcount of active independent workers.**
- [I] Raw "26M self-employed" overstates the market: farmers, shopkeepers, drivers, delivery riders and street sellers rarely negotiate a scoped agreement with an individual client.
- [I] Masons are the largest project trade and among the least formal and least schooled: very low-typing, audio-friendly flows are a requirement. Any transcription by a third party needs the privacy assessment the project rules require.

### Gaps
- No public cross-tab of digital behavior by trade.
- No data on share of each trade's clients who are individuals, jobs per month or ticket size.
- Receita Federal's own MEI dashboard was not reached.

## How common are lending, borrowing, name-lending and non-repayment?

### Takeaway
Common and painful, but the most-quoted numbers have soft bases. The best population series says about 1 in 6 adults borrowed from family or friends in a year, and that this fell sharply after 2021.

### Cited Findings

| Measure | Result | Date, sample, method | Quality |
|---|---|---|---|
| Borrowed from family/friends, past year | 5.9% (2014), 13.7% (2017), 24.7% (2021), **15.6% (2024)** | [Findex](https://api.worldbank.org/v2/country/BRA/indicator/fin22b?format=json&source=28), national adults 15+ | [F] best series |
| Same, 2024 subgroups | labor force 18.0%; age 15-24 21.7%; 25+ 14.2%; poorest 40% 17.4%; richest 60% 14.4% | [Findex, labor force](https://api.worldbank.org/v2/country/BRA/indicator/fin22b.12?format=json&source=28&date=2024), [young](https://api.worldbank.org/v2/country/BRA/indicator/fin22b.3?format=json&source=28&date=2024), [poorest](https://api.worldbank.org/v2/country/BRA/indicator/fin22b.7?format=json&source=28&date=2024) | [F] |
| Borrowers from friends/relatives who still owe | 41% | [Datafolha via Jornal de Brasília](https://jornaldebrasilia.com.br/noticias/economia/67-dos-brasileiros-dizem-ter-dividas-financeiras-e-21-parcela-em-atraso-segundo-datafolha/), 8-9 Apr 2026, n=2,002 aged 16+, 117 municipalities, ±2 pp overall | [S] subgroup n unknown |
| Ever lent money to a friend | 82%; asked 67%; regret 61%; estranged over money 31%; 37% would lend up to R$100 without expecting it back | [Serasa/Opinion Box](https://www.serasa.com.br/imprensa/dos-brasileiros-ja-se-arrependeram-de-ter-emprestado-dinheiro-a-um-amigo-revela-pesquisa-da-serasa/), 24 Jun-7 Jul 2025, n=909, mode and weighting unstated | [S] interested sponsor |
| Ever lent name/CPF | 60%; 34% of lenders ended in debt; 29% regret; recipients family 60%, friends 31% | [Serasa/Opinion Box](https://www.serasa.com.br/imprensa/amizades-e-financas-serasa-revela-que-6-em-cada-10-brasileiros-ja-emprestaram-o-nome/), 8-16 Oct 2025, n=1,003, ±3.1 pp, released Apr 2026 | [S] interested sponsor |
| Used someone else's name for credit, past year | **34%**; card 21%; spouse 26%, parents 23%, other relatives 21%, friends 12%; **86% say installments are on time**; 63% would not lend their own name | [CNDL/SPC/Offerwise](https://site.cndl.org.br/34-dos-consumidores-usaram-nome-de-terceiros-para-fazer-compras-aponta-cndlspc-brasil/), 2-9 Jan 2026, n=600 online, capitals only, ±4 pp | [S] borrower self-report |
| Same, previous year | 29%; card 21%; 84% on time; 64% would not lend | [CNDL/SPC](https://site.cndl.org.br/29-dos-consumidores-usaram-nome-de-terceiros-para-fazer-compras-aponta-cndlspc-brasil/), 2-10 Jan 2025, n=643, ±3.86 pp | [S] |
| Negativados caused by name-lending | 24%; 30% never tried to collect; only 12% recovered all; 94% relationship damaged; 32% friendship ended; 16% were ashamed to refuse; 26% had agreed an amount that was exceeded | [CNDL/SPC](https://site.cndl.org.br/emprestimo-de-nome-e-responsavel-por-24-dos-casos-de-inadimplencia-mostra-pesquisa-cndlspc-brasil/), Jun 2019, filter sample 537, ±4.2 pp | [S] selected on bad outcomes |
| Same, earlier wave | 17%; 43% of payers did not charge the debtor; 18% saw an agreed amount exceeded; 32% did not know the amount; mean debt R$1,215; at least 69% relationship damage | [CNDL/SPC](https://site.cndl.org.br/dois-em-cada-dez-consumidores-inadimplentes-foram-negativados-por-emprestarem-o-nome-a-terceiros-mostram-spc-brasil-e-cndl/), Apr 2017, n=602 current or recent defaulters | [S] dated |
| Small businesses financed by friends/relatives | 7% | [Sebrae/Meta](https://agenciasebrae.com.br/wp-content/uploads/2023/09/financiamento-cartao-A4-ago-2023.pdf), Jun 2023, n=6,237 phone | [S] |

- [S] US evidence on mechanism (MTurk 2011, n=971, non-representative): only 8.0% of peer loans had an IOU and 39.9% an agreed repayment date; median US$250; lenders called 15.8% delinquent, borrowers 5.1%; 20% of delinquent borrowers recast the loan as a gift against 5.3% of lenders — [Dezső and Loewenstein 2012](https://www.cmu.edu/dietrich/sds/docs/loewenstein/LendersBlindTrust.pdf)

### Inferences
- [I] **Do not write "41% of Brazilians don't repay friends."** The base is borrowers only, and "still owe" can include loans not yet due. Many headlines turned it into non-repayment.
- [I] Name-lending sources conflict by perspective: 86% of borrowers say they are on time, while 34% of lenders ever ended in debt. Periods and populations differ.
- [I] The 34% "past year" and 60% "ever" figures come from online panels and probably overstate the national rate.
- [I] The strongest product argument here is memory asymmetry and exceeded limits, which a shared, accepted record addresses. A record does not create ability to pay, the main stated reason for non-repayment.

### Gaps
- Amount and frequency of peer loans in Brazil; share written down; repayment measured from both sides.
- Banco Central has no recent survey on this that was found.

## How common are service no-shows, non-payment and scope disputes?

### Takeaway
There is abundant anecdote and no credible national prevalence figure. This is the biggest hole under the recommended acquisition wedge.

### Cited Findings
- [S] 2023: 63% had renovated in the prior 12 months and difficulty hiring labor was the second obstacle after budget (n=600, skewed to classes A/B at 55%) — [Casa do Construtor/AGP via Monitor Mercantil](https://monitormercantil.com.br/seis-em-10-brasileiros-fizeram-reforma-em-casa-na-pandemia/)
- [S] 2015: 54% had ever built or renovated; under 15% of them used an architect or engineer, and masons are chosen through referrals (qualitative) — [CAU/BR-Datafolha](https://caubr.gov.br/pesquisa2015/como-o-brasileiro-constroi/)
- [A] Forum case, Aug 2020: R$10,000 paid up front for a renovation, work never done, only a notebook entry with signature and CPF plus WhatsApp — [Jus](https://jus.com.br/duvidas/949292/pedreiro-recebeu-e-sumiu-da-obra)
- [A] Forum case, Apr 2017: three-installment renovation, second installment paid early, worker stopped appearing — [Jus](https://jus.com.br/duvidas/659023/pedreiro-que-recebeu-e-nao-termina-a-obra)
- [A] Forum case, Aug 2010, the mirror image: verbal scope, worker demands full payment, client says work is incomplete. "Não há contrato, tudo foi tratado verbalmente, como procedo?" — [Jus](https://jus.com.br/duvidas/186211/o-pedreiro-pode-me-processar)
- [U] Reclame Aqui hosts complaints about masons paid and abandoning jobs booked through a marketplace — [complaint title](https://www.reclameaqui.com.br/getninjas/contrato-servico-pedreiro-nao-finalizado-abandono-de-obra-extorsao-e-coa_1BI1xJ-V6IPyR5h9/)
- [U] A provider complained of paying R$360 for leads with over 90% never replying; this is a lead-quality problem, not an agreement problem — [Reclame Aqui](https://www.reclameaqui.com.br/getninjas/prestador-de-servico-relata-insatisfacao-com-a-plataforma-e-falta-de-retorno-dos-clientes_n-xUMiIR-eXsmYEx/)
- [U] A 2021-cited qualitative study of 56 freelance designers found payment the most frequent client problem, with R$700-1,500 losses and unlimited revisions — [design blog](https://nobreakdesign.com.br/9-red-flags-que-o-designer-freelancer-nao-e-para-o-seu-projeto/)
- [V] Beauty no-show rates of 12-20% circulate, but from international vendor data — [SimplyBook](https://simplybook.me/br/blog/cost-of-no-shows)

### Inferences
- [I] Disputes are two-sided (paid and no work; worked and not paid; different memory of scope). A neutral record both sides accept fits better than a provider-only quote tool.
- [I] Records address scope, stage and change disputes. They do little about no-shows, bad workmanship or fraud.

### Gaps
- **Do not use these circulating claims:** "4 in 10 works are abandoned" attributed to Procon-SP, "71% of freelancers suffered calote" attributed to Rock Content 2023, "only 27% of autônomos use contracts" attributed to IBGE, "40% chance of not receiving installments" attributed to SPC. No originals were found, and the IBGE one resembles the 27.1% CNPJ coverage figure.
- CNJ: [U] 40.9M new cases in 2025 across all courts — [CNJ](https://www.cnj.jus.br/justica-em-numeros-2026-estoque-de-processos-cai-em-ano-de-maior-demanda-da-serie-historica/) (page refused fetch). No count of small-claims suits about person-to-person loans or service agreements was found, and the total must not be used as demand.
- No Procon series for individual service providers.

## Is there demand for everyday non-money agreements (chores, favors, shared housing, borrowed items, co-parenting, events, jobs)?

### Takeaway
Friction exists, but evidence that people want to record it is thin to absent. Co-parenting is the clear exception on intensity and foreign willingness to pay, and it carries the highest privacy and safety burden.

### Cited Findings

#### Size of the underlying situations
- [F] 2022 Census: 72.52M private households; 13.74M one-person, 46.51M nuclear, 11.16M extended, **1.115M composite (with non-relatives), only 1.5%** — [SIDRA 9879](https://servicodados.ibge.gov.br/api/v3/agregados/9879/periodos/2022/variaveis/800?localidades=N1%5Ball%5D&classificacao=460%5Ball%5D)
- [F] 2025: 175,078 first-instance divorces with minor children, of which **82,141 (46.9%) shared custody**; 2024: 184,323 and 82,158 — [SIDRA 5936](https://servicodados.ibge.gov.br/api/v3/agregados/5936/periodos/2024%7C2025/variaveis/235?localidades=N1%5Ball%5D&classificacao=737%5B0%5D%7C273%5Ball%5D). This excludes never-married separating parents and notarial divorces.
- [F] 966,788 marriages in 2025, a proxy for one class of multi-supplier event — [SIDRA 4412](https://servicodados.ibge.gov.br/api/v3/agregados/4412/periodos/2025/variaveis/4993?localidades=N1%5Ball%5D&classificacao=244%5B0%5D%7C664%5B0%5D%7C665%5B0%5D%7C666%5B0%5D%7C667%5B0%5D)

#### Evidence of friction
- [U] Chores: 32% named division of housework as a cause of couple fights in a 2020 survey, second to phone use — [Bem Paraná](https://www.bemparana.com.br/noticia/uso-do-celular-e-faxina-sao-as-principais-causas-das-brigas-de-casais-em-tempos-de-pandemia) (page refused fetch; sample unknown)
- [U] An older SPC/CNDL survey put housework at 25.7% of couples' fight reasons, behind money — [Correio Braziliense blog](https://blogs.correiobraziliense.com.br/servidor/pesquisa-dinheiro-e-principal-motivo-das-brigas-conjugais/amp/) (fetched page did not show the article)
- [U] Shared housing: a study of 60 students in university housing recorded 216 complaints, mostly coexistence problems, mostly unresolved — [UFJF journal](https://periodicos.ufjf.br/index.php/psicologiaempesquisa/article/view/35316/25964)
- [V] Willingness to share housing: 31% in a São Paulo poll (n=800, Mar 2020, commissioned by a coliving developer), 34% citing cost — [SíndicoNet](https://www.sindiconet.com.br/informese/lar-compartilhado-noticias-mercado)
- [S] Borrowed items: no Brazilian data. A UK Post Office survey in 2010 (n unstated) found two in three had lent items never returned, averaging £267 lent a year — [OneIndia/ANI](https://www.oneindia.com/2010/12/04/britscadge-8bn-of-stuff-a-year-and-rarely-returnit.html)
- [S] Group costs: 33% always split group bills; only 9% say someone always pays more and it bothers them (2025, n=909) — [Serasa/Opinion Box](https://www.serasa.com.br/imprensa/dos-brasileiros-ja-se-arrependeram-de-ter-emprestado-dinheiro-a-um-amigo-revela-pesquisa-da-serasa/)

#### Revealed demand in adjacent tools (global Android installs, read 2026-12-16; not Brazil)
- [F] Expense splitting: [Splitwise](https://play.google.com/store/apps/details?id=com.Splitwise.SplitwiseMobile&hl=pt_BR) 10M+.
- [F] Chores: [Tody](https://play.google.com/store/apps/details?id=com.looploop.tody&hl=pt_BR) 1M+, [Flatastic](https://play.google.com/store/apps/details?id=com.flatastic.app&hl=pt_BR) 500K+.
- [F] Co-parenting: [OurFamilyWizard](https://play.google.com/store/apps/details?id=com.ourfamilywizard&hl=pt_BR) 500K+, [TalkingParents](https://play.google.com/store/apps/details?id=com.talkingparents.tpandroid&hl=pt_BR) 500K+.
- [F] OurFamilyWizard charges US$110-300 a year — [pricing](https://www.ourfamilywizard.com/pricing)

### Inferences

| Use case | Frequency | Cost of failure | Does a two-party accepted record help? | Evidence in Brazil | Likely payer | Verdict [I] |
|---|---|---|---|---|---|---|
| Paid jobs | repeat for provider, rare for client | high | yes | official size, anecdotal pain | provider | lead |
| Events with suppliers | rare for host, repeat for supplier | high, date-bound | yes | proxy only | supplier | lead test |
| Co-parenting | weekly for years | high, emotional and legal | yes, if neutral and exportable | flow data only | parents | research, do not launch-market |
| Shared housing | monthly | medium | at move-in and move-out | weak, small base | rarely anyone | free template |
| Group trips and parties | occasional | low to medium | for costs only | weak | nobody | free, served by splitters |
| Borrowed items | occasional | mostly low | only for valuable items | none | nobody | free template |
| Chores | daily | low each, chronic | poorly; needs a routine tool, not acceptance and versions | weak | nobody here | do not target |
| Favors | frequent | low | formalizing may destroy the favor | none | nobody | do not target |

- [I] "Accept an exact version, amend by re-acceptance" suits discrete, consequential agreements. It is too heavy for chores and favors, so a general product will be used selectively.
- [I] Co-parenting involves children's data, coercive-control and protective-order risks, and possible use in court. It needs separate legal and safety review.

### Gaps
- No Brazilian data on frequency of everyday agreements, share that fail, desire to record, or adoption of chore and co-parenting apps.
- Brazilian co-parenting competitors and prices were not researched.

## How do people handle agreements today, and what do they say in forums and complaints?

### Takeaway
The incumbent is WhatsApp (increasingly audio) plus Pix receipts, with notebooks and templates around it. It is free, universal and often good enough as evidence; its weakness is the lack of one agreed summary.

### Cited Findings
- [S] 97% of WhatsApp users open it daily; audio is now the most-used feature at 80%, text fell from 88% to 57% (Jul 2026, n=1,000) — [Opinion Box](https://blog.opinionbox.com/pesquisa-whatsapp-no-brasil/)
- [S] 92% of internet users send instant messages; 75% used Pix online, 60% in classes D/E (2025) — [TIC Domicílios](https://cetic.br/media/docs/publicacoes/2/pt-br/20260511173151/tic_domicilios_2025_resumoexecutivo%20pt.pdf)
- [F] A Santa Catarina appeal court held a sale agreed by messaging valid without written contract, relying on screenshots recorded in a notarial deed (reported 2026-04-28) — [ConJur](https://conjur.com.br/2026-abr-28/negocio-fechado-por-aplicativo-de-mensagem-dispensa-contrato-formal/)
- [V] Lawyers' guidance: a Pix receipt proves the transfer, not that it was a loan rather than a gift or payment; the conversation supplies the cause — [Jusbrasil article, 2026](https://www.jusbrasil.com.br/artigos/emprestei-dinheiro-e-nao-recebi-pix-e-whatsapp-podem-provar-a-divida-entenda-como-cobrar-mesmo-sem-contrato-escrito/7700935882)
- [U] Advice to use the Pix description to link a payment to its agreement — [O Antagonista, 2026](https://oantagonista.com.br/brasil/comprovante-de-pix-serve-como-comprovante-legal-de-pagamento-o-detalhe-que-pode-evitar-briga-e-prejuizo/)
- [S] Notebook: 25% of small businesses, up to 43% in Piauí and 40% in Pará (2025 data) — [Sebrae](https://agenciasebrae.com.br/cultura-empreendedora/61-dos-empreendedores-brasileiros-fazem-pagamentos-da-empresa-com-a-conta-pessoal/)
- [S] Fiado, old data: 14.1M families used the caderneta in 2016 (27% nationally, 38% in D/E, 45% nine years earlier), about nine times and R$445 a year (Kantar, 11,300-household panel) — [Jornal Contábil/Estadão](https://jornalcontabil.com.br/noticia/com-crise-velha-e-tradicional-compra-na-caderneta-o-fiado-volta-ganhar-forca/amp/)
- [F] Tool substitutes, Android installs on 2026-12-16: fiado ledgers [Fiado](https://play.google.com/store/apps/details?id=br.com.pilovieira.fiado&hl=pt_BR) 100K+ and [Meu Fiado](https://play.google.com/store/apps/details?id=br.com.francisco.meufiado&hl=pt_BR) 10K+; templates [Gerador de Contratos](https://play.google.com/store/apps/details?id=com.codefusion.geradordecontratos&hl=pt_BR) 50K+; quotes [Fazer Orçamento](https://play.google.com/store/apps/details?id=br.com.fazerorcamento&hl=pt_BR) 500K+ with 10,495 ratings, [Orça Aí](https://play.google.com/store/apps/details?id=br.app.orcaai&hl=pt_BR) 10K+, [Fecha Serviço](https://play.google.com/store/apps/details?id=br.com.fechaservico&hl=pt_BR) 5K+, [OrçaFirme](https://play.google.com/store/apps/details?id=br.com.cartae.orcamentista&hl=pt_BR) 100+.
- [U, headline only] Mainstream advice frames the problem as social: how to charge a friend "sem climão" — [Exame](https://exame.com/invest/minhas-financas/5-dicas-para-cobrar-amigos-que-devem-e-nao-pagam-sem-climao/)
- [A] A forum user describes holding only WhatsApp messages and a signed notebook entry after paying up front — [Jus, 2020](https://jus.com.br/duvidas/949292/pedreiro-recebeu-e-sumiu-da-obra)

### Inferences
- [I] The job is "turn the chat and audio into one short summary the other person confirms, then attach payments", not "replace WhatsApp".
- [I] Install skew: one-sided provider tools (quotes) have scaled; several similar apps sit at 100 to 10K installs. Distribution, more than features, decides.

### Gaps
- **Reddit could not be searched** (blocked to this crawler) and no mirror was used. Forum evidence is therefore old and from legal Q&A sites, which over-sample disputes.
- Reclame Aqui pages refused fetch. Other forums returned no usable threads.

## What is the evidence against demand?

### Takeaway
It is substantial: awkwardness, low per-person frequency, a free substitute, falling peer borrowing, scam fear and poor subscription economics. Any one is survivable; together they argue for a narrow wedge and cheap validation.

### Cited Findings
- **Awkwardness:** [S] 57.5% say money and friendship do not mix; 59% hide financial problems from friends (2025) — [Serasa](https://www.serasa.com.br/imprensa/dos-brasileiros-ja-se-arrependeram-de-ter-emprestado-dinheiro-a-um-amigo-revela-pesquisa-da-serasa/). [S] 30% never tried to collect and 16% lent out of shame to refuse (2019, defaulters) — [CNDL/SPC](https://site.cndl.org.br/emprestimo-de-nome-e-responsavel-por-24-dos-casos-de-inadimplencia-mostra-pesquisa-cndlspc-brasil/)
- **Formality can cost trust:** [U, abstract only] in lab experiments, removing binding contracts lowered trust, while non-binding contracts supported cooperation and personal attributions — [Malhotra and Murnighan 2002](https://journals.sagepub.com/doi/10.2307/3094850)
- **Gift, not debt:** [S] 37% would lend up to R$100 without expecting repayment — [Serasa](https://www.serasa.com.br/imprensa/dos-brasileiros-ja-se-arrependeram-de-ter-emprestado-dinheiro-a-um-amigo-revela-pesquisa-da-serasa/)
- **Avoidance as the solution:** [S] 63% would simply refuse to lend their name (2026) — [CNDL/SPC](https://site.cndl.org.br/34-dos-consumidores-usaram-nome-de-terceiros-para-fazer-compras-aponta-cndlspc-brasil/)
- **Low and falling frequency:** [F] borrowing from family and friends fell 9 points between 2021 and 2024 — [Findex](https://api.worldbank.org/v2/country/BRA/indicator/fin22b?format=json&source=28)
- **Reported outcomes often fine:** [S] 86% of name-borrowers say they are on time — [CNDL/SPC](https://site.cndl.org.br/34-dos-consumidores-usaram-nome-de-terceiros-para-fazer-compras-aponta-cndlspc-brasil/)
- **Free substitute is valid:** [F] messages alone have sustained a contract claim — [ConJur](https://conjur.com.br/2026-abr-28/negocio-fechado-por-aplicativo-de-mensagem-dispensa-contrato-formal/)
- **Link fear:** [S] 20% of internet users 16+ suffered a data-related scam in 2025; among those targeted, 84% were approached through messaging apps — [Cetic.br via Gazeta do Povo](https://www.gazetadopovo.com.br/economia/um-em-cada-cinco-brasileiros-sofreu-golpe-na-internet-em-2025-diz-pesquisa/)
- **Weak subscription economics:** [S, industry benchmark] day-35 download-to-paid median is 2.1% for freemium, 2.6% for business apps and 1.5% for Latin America (by developer location). Median first-year retention for the 2025 cohort was 8% on monthly and 28% on annual plans — [RevenueCat 2026](https://www.revenuecat.com/state-of-subscription-apps/)
- **Dedicated personal tools are small:** [F] [Lendoo](https://play.google.com/store/apps/details?id=com.lendoo.app&hl=pt_BR) 10+ installs; [Dinheiro Amigo](https://play.google.com/store/apps/details?id=com.projeto.emprestimoamigo&hl=pt_BR) 1K+ installs (2026-12-16). Both may be new, so this is weak evidence.

### Inferences
- [I] Invitation is the choke point: the product needs a second person to open a link from a scam-saturated channel and "accept" something that may feel like an accusation. Invite-open and accept rates are the first metrics to test.
- [I] Wording matters: a neutral recap ("ficou assim, confere?") is likely to beat "contrato" or "cobrança". Untested.
- [I] The moment of highest willingness to pay is after a dispute, when it is too late to record the agreement.
- [I] Suggested kill criteria, thresholds arbitrary: in 20-30 provider interviews fewer than 1 in 3 recall a scope or payment dispute in 6 months; invite acceptance under 50%; fewer than 30% of creators make a second agreement within 60 days; fewer than 5 of 50 active providers pre-pay R$10-20 a month.

### Gaps
- No direct Brazilian test of reactions to being asked to confirm an agreement.

## Is there interest in interpersonal reputation?

### Takeaway
People use reviews of businesses. No evidence was found that Brazilians want to be rated as private individuals on promises kept, and the idea carries fairness, privacy and defamation risk plus a conflict with existing product rules.

### Cited Findings
- [S] 80% read reviews before buying a product or service, but only 53% trust third-party opinions (Mar 2025, n=2,300, method undisclosed, sponsor is a review platform) — [Reclame Aqui via CNN Brasil](https://www.cnnbrasil.com.br/economia/financas/8-em-cada-10-pessoas-consideram-avaliacoes-antes-de-comprar-diz-pesquisa/)
- [S] Builders and masons are chosen through personal referral (2015, qualitative) — [CAU/BR-Datafolha](https://caubr.gov.br/pesquisa2015/como-o-brasileiro-constroi/)
- [U] An academic study at IFSC reports that client reviews and social presence affect credibility when choosing professionals; percentages not seen — [IFSC](https://repositorio.ifsc.edu.br/bitstreams/5014afe0-74d1-41fc-989f-7043a07f0c7f/download)
- [F] An experiment on social scoring (2024, not Brazil-specific) found attitudes hinge on one's own score: bad outcomes produced a strong favorability bias and compliance without perceived legitimacy, and even good scorers' sense of legitimacy was weakened by privacy invasion — [Loefflad and Grossklags, FAccT 2024](https://facctconference.org/static/papers24/facct24-101.pdf)
- [U] A 2020 Kaspersky global study was headlined as showing Brazilians mostly unaware of social scoring — [ZDNet](https://www.zdnet.com/article/brazilians-are-mostly-unaware-of-social-scoring-systems/) (not fetchable)
- [S] Both sides of the same loan report different facts: lenders report about three times the delinquency borrowers do (15.8% against 5.1%) — [Dezső and Loewenstein 2012](https://www.cmu.edu/dietrich/sds/docs/loewenstein/LendersBlindTrust.pdf)
- [S] Shame is common: 59% hide financial problems from friends — [Serasa](https://www.serasa.com.br/imprensa/dos-brasileiros-ja-se-arrependeram-de-ter-emprestado-dinheiro-a-um-amigo-revela-pesquisa-da-serasa/)

### Inferences
- [I] **Status:** the owner approved design B on 2026-12-16 (never public by default; disputes, declines, blocks and reports never count; flag off and no real data until counsel signs). That resolves the decision this research would otherwise have escalated. The standing bans on public debtor lists, credit scores and default public ratings still apply.
- [I] **What the evidence still argues against:** the design does count misses that both sides confirm, and a shareable tier can become socially compulsory ("show me your tier") even with no way to request it inside the product. Absence of a tier may then be read as a bad sign. Fear of being scored could also lower invite acceptance, which the product depends on.
- [I] Demand, if any, is likely one-sided and professional: providers may want portable proof of finished jobs. Before building beyond the flag, test whether people opt in, whether recipients value a shared tier, and whether the mere mention of a score lowers acceptance. A positive-only completion receipt is the simpler alternative to compare in that demand test; this is not a claim that it predicts reliability as well.

### Gaps
- No Brazilian survey on rating private individuals, willingness to be rated, or effect of ratings on hiring informal providers. LGPD, defamation and credit-bureau law were not researched here.

## Who would pay (subscriptions, documentation, professional tools)?

### Takeaway
Repeat providers, at roughly R$10-30 a month, in a market with free alternatives. Consumer subscriptions for everyday agreements have no supporting evidence.

### Cited Findings
- [V] OrçaOn: 10 free quotes and receipts, then R$10 a month or R$120 a year (R$60 promotional), paid by Pix, no auto-renewal — [OrçaOn](https://orcaon.app.br/)
- [U] Vistobra R$29.90 a month or R$232.90 a year — [Vistobra](https://vistobra.com.br/); Brabrix from R$19.90 a month — [Brabrix](https://pedreiro.brabrix.com/); Agenda Boa in-app plans at R$24.90 and R$49.90, period unclear — [App Store](https://apps.apple.com/br/app/agenda-boa/id1551792816)
- [F] The median self-employed income is about R$2,000 a month; 34% earn below R$1,621 — [PNAD microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)
- [S] Business apps have the best first-renewal rates (61% monthly, 40% annual) and 40% six-month monthly retention — [RevenueCat 2026](https://www.revenuecat.com/state-of-subscription-apps/)
- [F] Co-parenting sustains US$110-300 a year abroad — [OurFamilyWizard](https://www.ourfamilywizard.com/pricing)
- [F] Splitwise monetizes heavy use (daily cap removal, receipt scan, charts) rather than participation — [Splitwise Pro](https://www.splitwise.com/pro)

### Inferences

| Payer | What they would pay for | Recurrence | WTP [I] | Confidence |
|---|---|---|---|---|
| Project providers | branded proposal-to-acceptance, change orders, stages, reminders, receipts, client history | monthly | R$10-25/month | medium-low |
| Higher-income freelancers and event suppliers | the above plus templates and exports | monthly | R$20-40/month | low |
| Clients of large jobs | a one-off documented record | per job | R$10-30 once | very low |
| Separated parents | neutral log, expense record, export | years | R$15-40/month | very low, foreign analogy |
| Friends, family, housemates | nothing | irregular | near zero | medium |

- [I] R$20 a month is about 1% of median self-employed income, so annual or Pix prepaid plans and a generous free tier are likely necessary.
- [I] "Documentation" as paid export is a weak paywall if it holds a person's own evidence hostage at the moment of dispute, and it risks implying legal validity the product cannot promise. Charge for presentation and workflow, not access to one's record.

### Gaps
- No willingness-to-pay study; no paid-user counts for competitors; store fees, payment costs and CAC not researched.

## How large are the sides, how much do they overlap, and will people cross over?

### Takeaway
The "sides" are mostly the same people: about 31% of adults live with a self-employed person. Overlap is structural, but crossover in product use is unproven.

### Cited Findings
- [F] Q3 2026: 164.02M adults; 27.22M (16.6%) self-employed in a main or second job; 22.93M of 80.83M households (28.4%) contain one, holding **51.42M adults (31.3%)** — [PNAD microdata, computed here](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)
- [F] 4.70M households contain a project-trade self-employed worker, holding 10.74M adults; about 2.3 adults per such household. 1.25M people are self-employed only in a second job — [same](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)
- [F] People in the labor force borrow from family and friends more than those outside it (18.0% against 11.6%) — [Findex](https://api.worldbank.org/v2/country/BRA/indicator/fin22b.11?format=json&source=28&date=2024)
- [S] 61% of small-business owners mix personal and business accounts — [Sebrae](https://agenciasebrae.com.br/cultura-empreendedora/61-dos-empreendedores-brasileiros-fazem-pagamentos-da-empresa-com-a-conta-pessoal/)
- [S] 7% of small businesses financed themselves through friends or relatives (2023) — [Sebrae](https://agenciasebrae.com.br/wp-content/uploads/2023/09/financiamento-cartao-A4-ago-2023.pdf)
- [U] Payment firms such as PayPal and Cash App began person-to-person and added separate business accounts; no conversion rates found — [PaymentCloud](https://paymentcloudinc.com/blog/cash-app-business-vs-personal/)

### Inferences

| Profile | Service providers and clients | Friends, family, other everyday |
|---|---|---|
| Creator pool | 4.80M core; 9.13M with beauty, mechanics, made-to-order and lessons | about 110M connected urban adults 18-64 (assumption below) |
| Repeats | provider monthly or more; client rare | irregular |
| Trigger | quote accepted, deposit, scope change | awkward moment, often after the fact |
| Pain evidence | anecdotal, high stakes | surveys strong for money, weak otherwise |
| Social cost of asking | low to medium; a recap looks professional | high |
| Pays | provider | rarely |
| Invitee exposure | every job brings a new client | same small circle |
| Found through | trade groups, stores, suppliers, Sebrae, search | word of mouth |

- [I] Overlap supports the no-split decision: a provider is also a sibling, borrower and housemate, and one account is simpler.
- [I] If self-employed adults borrow at the labor-force rate (assumption), about 4.9M people are both self-employed and recent borrowers from family or friends (27.22M x 18.0%).
- [I] Likely direction of crossover is job to personal: a client who accepted a painter's record can reuse it with a relative. The reverse requires a personal user to happen to be a provider (about 1 in 6 adults; about 1 in 30 for project trades).
- [I] **Lead acquisition with providers.** One creator produces many invitations, has a reason to repeat and can pay. Measure crossover as the share of provider-invited clients who create any agreement within 90 days. Do not budget on it before it is observed.

### Gaps
- No evidence on crossover rates in comparable products; no survey of the same respondents across both behaviors.

## What is the bottom-up TAM, SAM and SOM?

### Takeaway
Very large population, small defensible revenue. The base case is **about R$0.8M a year gross at year three** (range about R$0.04M-5.1M), and nearly every multiplier is an assumption.

### Cited Findings
- [F] Inputs from [PNAD Q3 2026 microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip), computed here:

| Group (self-employed main job) | People | Records | Urban 18-64 | Urban 18-54 earning R$2,000+ | Mean R$/month | CNPJ |
|---|---:|---:|---:|---:|---:|---:|
| A. Construction, installation, repair | 3,639,338 | 8,325 | 3,132,888 | 1,659,599 | 2,753 | 19.6% |
| B. Events and creative | 509,140 | 976 | 480,846 | 317,005 | 3,845 | 47.9% |
| C. Knowledge freelance | 646,764 | 1,261 | 623,559 | 488,374 | 6,908 | 60.5% |
| **Core, A+B+C** | **4,795,242** | 10,562 | 4,237,293 | **2,464,978** | | |
| D. Beauty | 2,197,876 | 4,581 | 2,023,314 | 973,958 | 2,278 | 29.4% |
| E. Mechanics and metal | 815,780 | 1,850 | 696,621 | 404,281 | 3,431 | 35.5% |
| F. Made-to-order food and clothing | 936,740 | 2,228 | 730,907 | 205,578 | 1,543 | 17.9% |
| G. Lessons and training | 381,142 | 885 | 355,976 | 216,546 | 3,482 | 36.3% |
| **Extended, A-G** | **9,126,780** | | | | | |

- [F] COD codes used. A: 7111, 7112, 7114, 7115, 7119, 7121-7127, 7131-7133, 7214, 7411, 7412, 7421, 7422, 7522, 7534. B: 3332, 3431, 3432, 3435, 3521, 2652, 2653, 2655, 2659, 2354. C: 2161, 2163, 2166, 2431, 2511-2514, 2519, 2641-2643. D: 5141, 5142. E: 7231, 7233, 7212, 7213. F: 7512, 7531, 7533. G: 2353, 2355, 2356, 2359, 3422, 3423 — [COD list](https://ftp.ibge.gov.br/Censos/Censo_Demografico_2010/metodologia/anexos/anexo_7_ocupacao_cod.pdf)
- [F] Urban adults aged 18-64: 122,542,260 — [same microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip)
- [S] 85% of people 10+ use the internet; 59% at 60+; 16M of the 28M non-users are 60+ — [TIC Domicílios 2025](https://cetic.br/media/docs/publicacoes/2/pt-br/20260511173151/tic_domicilios_2025_resumoexecutivo%20pt.pdf)

### Inferences

#### TAM (theoretical ceilings, not forecasts)
- [I] Participation: 122.54M urban adults 18-64 x 90% online (assumption A1, set above the 85% all-ages rate because non-users concentrate at 60+) = **110.3M possible participants**.
- [I] Professional revenue: 9.13M extended providers x R$180 a year (A2) = **R$1.64B a year**; core only, R$863M. Assumes every provider pays.
- [I] Everyday revenue: 110.3M x 3% ever-payers (A3) x R$120 a year (A4) = **R$397M a year**. A3 has no direct evidence.

#### SAM and year-three SOM: providers
| Step | Low | Base | High | Basis |
|---|---:|---:|---:|---|
| Core, urban, 18-54, R$2,000+ | 2,464,978 | 2,464,978 | 2,464,978 | [F] microdata |
| P1. Negotiate scoped jobs with individuals and would use a digital record | 25% | 40% | 55% | [I]; anchored loosely on 20% app use for finance and 30% spreadsheet |
| **SAM, providers** | 616,245 | 985,991 | 1,355,738 | |
| P2. Active by year three | 1% | 3% | 6% | [I] |
| **Active providers** | 6,162 | 29,580 | 81,344 | |
| P3. Paid share of actives | 5% | 10% | 15% | [I]; actives convert above the 1.5-2.6% of downloads benchmark |
| **Payers** | 308 | 2,958 | 12,202 | |
| P4. Price per year | R$120 | R$180 | R$240 | [I]; anchored on R$10-30/month rivals |
| **SOM revenue** | R$37K | R$532K | R$2.93M | |

#### SAM and year-three SOM: everyone else, everyday use
| Step | Low | Base | High | Basis |
|---|---:|---:|---:|---|
| Connected urban adults 18-64 | 110.3M | 110.3M | 110.3M | A1 |
| E1. Have a consequential informal agreement in a year | 20% | 30% | 40% | [I]; peer borrowing alone is 15.6% |
| E2. Willing to make it explicit in a tool | 10% | 20% | 30% | [I]; **no evidence** |
| **SAM, everyday** | 2.21M | 6.62M | 13.23M | |
| E3. Active by year three | 0.5% | 1.5% | 3% | [I] |
| **Active users** | 11,029 | 99,259 | 397,037 | |
| E4. Paid share of actives | 1% | 2% | 3% | [I] |
| **Payers** | 110 | 1,985 | 11,911 | |
| E5. Price per year | R$60 | R$120 | R$180 | [I] |
| **SOM revenue** | R$7K | R$238K | R$2.14M | |

| Combined | Low | Base | High |
|---|---:|---:|---:|
| Payers | 418 | 4,943 | 24,113 |
| Gross revenue per year | R$44K | R$770K | R$5.07M |
| Provider share of revenue | 84% | 69% | 58% |

- [I] Overlap: the two SOMs are not strictly additive. Core providers are about 3.5% of urban adults 18-64, so double counting is small, but with one subscription per person the total is slightly lower.
- [I] Figures are gross, before store fees, taxes, refunds and support.
- [I] **Reality check:** about 5K payers at year three, if only the 28% annual-plan retention benchmark survives, means roughly 18K gross new payers; at 1.5-2.6% download-to-paid that is about **0.7-1.2M installs**. The base case is therefore not conservative on distribution. It would put the app above the 500K+ band of the largest Brazilian quote apps found.
- [I] Most sensitive assumptions: E2, P2/E3 and retention. Replace them with pilot data first.

### Gaps
- No measured value for P1-P4 or E1-E5. No client-side demand sizing: households hiring per year has only a skewed 2023 panel.

## Which segments rank best, and which is the beachhead?

### Takeaway
Installation, repair and small renovation ranks first on pain and size, with events and creative suppliers effectively tied and easier to reach and charge. Start acquisition with both as a test, and keep the product itself open to anyone.

### Cited Findings
- [F] Segment sizes and incomes are from the [PNAD computation above](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip); household, custody and wedding bases are from [SIDRA 9879](https://servicodados.ibge.gov.br/api/v3/agregados/9879/periodos/2022/variaveis/800?localidades=N1%5Ball%5D&classificacao=460%5Ball%5D) and [SIDRA 5936](https://servicodados.ibge.gov.br/api/v3/agregados/5936/periodos/2025/variaveis/235?localidades=N1%5Ball%5D&classificacao=737%5B0%5D%7C273%5Ball%5D).
- [F] Domestic-work law covers continuous, subordinated, paid, personal household work more than two days a week, so recording a "diarista" agreement can document an employment relationship — [LC 150/2015, art. 1](https://www.planalto.gov.br/ccivil_03/leis/lcp/lcp150.htm)

### Inferences
Scores are judgment [I], 1-5, 5 best; for legal risk 5 means lowest risk. Pain and willingness to pay count double. Gaps of 1-2 points are noise.

| Rank | Segment | Size | Frequency | Pain x2 | WTP x2 | Reachability | Legal safety | Total /40 | Main objection |
|---|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | Installation, repair, small renovation | 5 | 4 | 5 | 3 | 3 | 3 | **31** | low formality and schooling; consumer-law exposure; crowded quote tools |
| 2 | Events and creative suppliers | 2 | 3 | 4 | 4 | 5 | 4 | **30** | small base; templates already used |
| 3 | Knowledge freelancers | 2 | 3 | 4 | 4 | 4 | 4 | **29** | e-signature, proposals and B2B processes compete |
| 4= | Beauty | 5 | 5 | 2 | 2 | 4 | 4 | **26** | needs booking and deposits, not agreements |
| 4= | Mechanics, made-to-order, lessons | 4 | 4 | 3 | 3 | 3 | 3 | **26** | heterogeneous; work-order apps |
| 6 | Co-parenting | 2 | 5 | 4 | 3 | 2 | 1 | **24** | children's data, abuse and court use |
| 7 | Personal loans, name-lending | 5 | 2 | 5 | 1 | 2 | 2 | **23** | off-positioning; usury, collection and shame risks |
| 8= | Shared housing and expenses | 4 | 4 | 2 | 1 | 3 | 4 | **21** | small roommate base; free splitters |
| 8= | Chores and favors | 5 | 5 | 2 | 1 | 1 | 4 | **21** | wrong interaction model |
| 10= | Friend-organized trips and events | 3 | 1 | 2 | 1 | 3 | 4 | **17** | one-off |
| 10= | Borrowed items | 4 | 2 | 2 | 1 | 1 | 4 | **17** | low stakes |

- [I] **Beachhead:** self-employed installers, painters, electricians, cabinetmakers and small renovators who already send WhatsApp quotes, urban, under 55, earning R$2,000+ (group A filtered: 1.66M before digital-fit filter). Prefer installers and finishing trades over masons first: shorter jobs, clearer milestones, somewhat higher CNPJ rates and income.
- [I] **Parallel test:** photographers, event organizers and audiovisual suppliers (group B, 317K filtered). Faster to recruit; one event links several suppliers and one host, the best natural test of crossover.
- [I] **Not in launch marketing:** diaristas (employment-law ambiguity), co-parenting, loans (also barred as a category by the product rules) and the reputation score (gated). General agreements between adults can still be created.

### Gaps
- Legal-risk scores are not legal advice; consumer-law, usury and child-data sources were not reviewed here.
- Reachability and cost per acquisition are untested.

## What are the smartphone OS, device and connectivity realities?

### Takeaway
Android-first by a wide margin, iOS material (roughly 12-26% of web traffic depending on month), phone-only for most users and data-constrained for many. A light invitee web page matters more than either app.

### Cited Findings
- [F] StatCounter mobile OS, Nov 2026: Android 88.5%, iOS 11.5% on the page — [StatCounter](https://gs.statcounter.com/os-market-share/mobile/brazil). Its monthly CSV shows iOS at 15.9% (Nov 2025), 19.9% (Apr 2026), 24.6% (Aug), **26.2% (Oct), then 11.7% (Nov)**; Dec 2025-Nov 2026 average about 20.0% (computed) — [CSV](https://gs.statcounter.com/os-market-share/mobile/chart.php?device=Mobile&device_hidden=mobile&statType_hidden=os_combined&region_hidden=BR&granularity=monthly&statType=Operating%20System&region=Brazil&fromInt=202501&toInt=202611&fromMonthYear=2025-01&toMonthYear=2026-11&csv=1)
- [S] TIC Domicílios 2025, face to face, 27,177 households and 24,535 individuals, Mar-Aug/Sep 2025 — [executive summary](https://cetic.br/media/docs/publicacoes/2/pt-br/20260511173151/tic_domicilios_2025_resumoexecutivo%20pt.pdf):
  - 157M internet users (85% of 10+); 28M non-users, 16M of them 60+.
  - 99% of users go online by phone; **65% only by phone; 87% in classes D/E**.
  - 32% of households have a computer.
  - 52% of phone owners are prepaid.
  - 39% ran out of mobile data in the prior three months.
  - 30% of the population is in the lowest meaningful-connectivity tier.
  - 29% of users report none of the digital skills surveyed; nearly half are below basic.
  - 86% of households have internet, 73% in D/E.
- [S] Phone-only use by class: A 5%, B 35%, C 67%, D/E 87%. 64M people ran out of data at least once in three months — [TIC 2025 launch slides](https://cetic.br/media/analises/tic_domicilios_2025_principais_resultados.pdf). The slides put exhaustion among prepaid users at 68% while the executive summary says 54%; unresolved conflict.
- [F, via aggregator] Oct 2026: 282.2M mobile lines, 41.2% prepaid, about 62% 4G and 26% 5G — [Teleco from Anatel](https://teleco.com.br/ncel.asp)
- [S] WhatsApp is on the home screen of 64.8% of smartphones (2026), up from 53% — [Mobile Time/Opinion Box](https://www.mobiletime.com.br/noticias/09/06/2026/whatsapp-super-panorama/)
- [V] In a search-behavior study 78% search on Android and 12% on iPhone (21% among Gen Z), 2026 — [Optimiza via IM](https://docmanagement.com.br/07/13/2026/o-muro-de-hardware-78-dos-brasileiros-pesquisam-produtos-em-celulares-android-ante-12-em-iphone/)

### Inferences
- [I] The October-to-November StatCounter drop of 14 points in one month is not a credible change in installed base. StatCounter measures page views. Plan on roughly 80/20 Android/iOS, higher iOS for classes A/B and creative freelancers, and revisit with a device-based source.
- [I] Implications: accept without account creation or install; very small page weight; phone-first PDFs; resumable photo upload; audio-friendly creation; visible anti-phishing cues; test on low-end Android with exhausted or throttled data.

### Gaps
- TIC Domicílios 2026 was not found as published by 2026-12-16; 2025 is the newest read.
- No OS split by trade or social class; no 2026 data on device age, storage or Android version.

## How reliable is this research, and what is still missing?

### Takeaway
Labor-market sizing is strong. Demand, willingness to pay, reputation and non-money use are weak and should be presented that way.

### Cited Findings
- [F] Strongest sources: [IBGE microdata](https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Trimestral/Microdados/2026/PNADC_032026.zip), [SIDRA](https://servicodados.ibge.gov.br/api/v3/agregados/6320/metadados), [World Bank Findex](https://api.worldbank.org/v2/country/BRA/indicator/fin22b?format=json&source=28) and [TIC Domicílios](https://cetic.br/media/docs/publicacoes/2/pt-br/20260511173151/tic_domicilios_2025_resumoexecutivo%20pt.pdf).

### Inferences
- [I] Confidence: high on labor sizes and connectivity; medium on money-between-friends prevalence; low on service-dispute prevalence and segment ranking; very low on everyday non-money demand, reputation and SOM.
- [I] Highest-value next research: 20-30 provider interviews and 15 client interviews using last-incident recall; a concierge test sending recap links over WhatsApp; a priced pre-order; a 1,000-person omnibus survey on everyday agreement frequency and willingness to confirm in writing.

### Gaps
Critical gaps, in priority order:
1. Willingness to pay and to accept an invitation: no evidence.
2. Prevalence of service disputes, scope changes, no-shows and non-payment: no credible national data.
3. Everyday non-money agreements: no Brazilian demand data.
4. Interpersonal reputation: no Brazilian demand data.
5. Crossover between paid-job and personal use: no data.
6. Small-claims volume by subject (CNJ), Procon data on individual providers: not obtained.
7. Reddit and other current forum voice: blocked or not found.
8. Datafolha's original table and subgroup size for the 41%: not obtained.
9. MEI law sanction status, and current fiado prevalence: unverified.

Limits on method:
- The shared web-search budget ran out twice. Searches after the late scope change were capped, so non-money and reputation evidence received fewer searches than the original questions.
- The IBGE news site, CNJ, Reclame Aqui and some press pages refused fetches; IBGE figures come from its open-data API and microdata server.
- Install counts are store bands on one day and are global for international apps.
- Items tagged [U] should not be promoted to fact in the final report.
