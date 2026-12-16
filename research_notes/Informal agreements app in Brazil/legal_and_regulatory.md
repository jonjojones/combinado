# Brazilian legal and regulatory constraints for an informal-agreement recording app

**Research date:** 2026-12-16. **Not legal advice.**

**Scope, as revised on 16 Dec 2026 by the owner (relayed by the research coordinator):**

- General everyday agreements between any people. Not a lending app, no loan category, no money movement, no personal/professional split.
- Revenue from subscriptions, documentation and professional tools.
- No WhatsApp Business features.
- Decline, block and report are in the MVP.
- Reputation ("social scoring in a way") is under consideration and is question 0.

Law follows the facts, not the category. A person can still write a loan or a consumer service into a general agreement, so questions 2 and 3 remain relevant as limits on a general tool.

How to read these notes:

- **[SETTLED]**: statutory or regulatory text, read in the source or an official consolidation. "Settled" refers to the text, not to every application of it.
- **[CASE LAW]**: a court decision. Each entry says whether the judgment itself, an official summary or press coverage was read.
- **[GUIDANCE]**: regulator guidance.
- **[CONTESTED]**: open or disputed.
- **[INFERENCE]**: this researcher's reasoning, kept in the Inferences subsections.
- **UNVERIFIED in primary text**: the point rests on a summary, commentary or press report. Do not treat it as confirmed law. The critical gaps are listed at the end of question 8.
- Every date in a link label is the date of the act, decision or publication. "Current to 16 Dec 2026" means that the linked consolidation was retrieved on that date. It does not guarantee that the publisher had loaded every amendment.
- Statutes were mostly read in the Câmara dos Deputados consolidations, because direct downloads from Planalto timed out. Some Planalto pages were read only through a summarizing fetch tool and are labelled UNVERIFIED in primary text.
- Portuguese quotations are verbatim from the retrieved text, apart from whitespace and ellipses.

## 0. Priority question: what are the Brazilian limits on reputation or "social scoring" built from agreements?

### Takeaway
No Brazilian statute in force bans private social scoring by name, and the pending AI bill's social-scoring ban covers only public authorities. General law still makes **(b) public negative history unlawful in practice, (a) a public score very high risk, (c) a counterparty-only score risky, and (d) a private, positive record shared by the person the only design with a clear lawful path, subject to conditions.**

### Cited Findings

**Constitution, honour and defamation**

- [SETTLED] "São invioláveis a intimidade, a vida privada, a honra e a imagem das pessoas, assegurado o direito a indenização pelo dano material ou moral decorrente de sua violação" (art. 5, X). There is also a proportional right of reply (V), and expression is free but anonymity is barred (IV). [Constituição, 5 Oct 1988, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/consti/1988/constituicao-1988-5-outubro-1988-322142-normaatualizada-pl.html)
- [SETTLED] A person can demand that a threat or injury to personality rights cease, plus damages (art. 12). A name cannot be used in publications that "a exponham ao desprezo público, ainda quando não haja intenção difamatória" (art. 17). Private life is inviolable (art. 21). Exclusively moral harm and abuse of a right are unlawful and compensable (arts. 186, 187, 927). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] "Difamar alguém, imputando-lhe fato ofensivo à sua reputação" is a crime, and **truth is a defence only for a public official's official conduct** (art. 139). Calumny and injury are separate crimes (arts. 138, 140). Penalties rise by a third for means facilitating dissemination or victims over 60 (art. 141, III-IV) and **triple on social networks** (§2). [Código Penal](https://www2.camara.leg.br/legin/fed/declei/1940-1949/decreto-lei-2848-7-dezembro-1940-412868-normaatualizada-pe.html)

**LGPD**

- [SETTLED] The law is founded on informational self-determination and on "inviolabilidade da intimidade, da honra e da imagem" (art. 2, II and IV). Data used to form "perfil comportamental de determinada pessoa natural, se identificada" may count as personal data (art. 12, §2). [LGPD, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Art. 6 requires specific purposes "sem possibilidade de tratamento posterior de forma incompatível", the minimum "pertinentes, proporcionais e não excessivos", accuracy, transparency and free access. It also contains non-discrimination and accountability principles. [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Art. 7 requires a basis for each purpose. Contract covers what is necessary to that contract, and legitimate interest yields to the subject's rights. Consent is "manifestação livre, informada e inequívoca" for a determined purpose (art. 5, XII) and is revocable (art. 8, §5). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Art. 18 gives access, correction, blocking or deletion of excessive or unlawful data, deletion of consent-based data, and opposition. [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Art. 20 gives review of solely automated decisions affecting a person's interests, "incluídas as decisões destinadas a definir o seu perfil pessoal, profissional, de consumo e de crédito ou os aspectos de sua personalidade". Criteria and procedures must be explained on request, and the ANPD may audit for discrimination if trade secrecy is invoked. [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Art. 21: "Os dados pessoais referentes ao exercício regular de direitos pelo titular não podem ser utilizados em seu prejuízo." The ANPD may require an impact report (art. 38). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)

**CDC art. 43: consumer database**

- [SETTLED] A consumer may access "cadastros, fichas, registros e dados pessoais e de consumo arquivados sobre ele" and their sources (caput). Records must be objective, clear and true, with no negative information older than five years (§1). Opening a record the consumer did not request is notified in writing (§2). Corrections go to recipients within five business days (§3). "Os bancos de dados e cadastros relativos a consumidores, os serviços de proteção ao crédito e congêneres são considerados entidades de caráter público" (§4). [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] Those exposed to these practices are equated with consumers, "determináveis ou não" (art. 29). Obstructing access and failing to correct known inaccuracies are crimes (arts. 72-73). Exposing a debtor to ridicule is barred and can be criminal (arts. 42, 71). [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)

**Cadastro Positivo: credit database**

- [UNVERIFIED in primary text: short extracts by fetch tool from the official page] The law governs "formação e consulta a bancos de dados com informações de adimplemento [...] para formação de histórico de crédito" (art. 1). A database is data stored "com a finalidade de subsidiar a concessão de crédito" and similar financially risky transactions (art. 2, I). Use is limited to credit-risk analysis or supporting credit, installment sales and transactions with financial risk to the inquirer (art. 7). Scores may not use data unrelated to credit risk, sensitive data, relatives' data or the exercise of rights (art. 7-A). Database, source and inquirer are "responsáveis, objetiva e solidariamente" (art. 16). [Lei 12.414, 9 Jun 2011, amended 2019](https://www.planalto.gov.br/ccivil_03/_ato2011-2014/2011/lei/l12414.htm)
- [UNVERIFIED in primary text: fetch-tool extraction of the official page] A manager must meet economic, technical and governance requirements, including "patrimônio líquido mínimo de R$ 100.000.000,00". [Decreto 9.936, 24 Jul 2019, art. 2](https://www.planalto.gov.br/ccivil_03/_ato2019-2022/2019/decreto/D9936.htm)

**STJ**

- [CASE LAW, judgment read] REsp 2.115.461/SP, Terceira Turma, judged 8 Oct 2024, unanimous on the merits: a Cadastro Positivo manager "somente pode disponibilizar a terceiros consulentes" the score, without consent, and the credit history with specific prior authorization. Underlying registration and payment data may go only to other authorized databases. Wrongful disclosure gave strict liability and presumed moral damage. It also distinguishes credit scoring, which "não constitui banco de dados", from the database behind it. [Judgment copy, published 14 Oct 2024](https://www.conjur.com.br/wp-content/uploads/2024/10/STJ_202304537984_tipo_integra_275287318.pdf)
- [CASE LAW, official news read] REsp 2.201.694, Terceira Turma by majority, reported 5 Sep 2025, followed the same approach to disclosure and presumed damage. [STJ, 5 Sep 2025](https://www.stj.jus.br/sites/portalp/paginas/comunicacao/noticias/2025/05092025-disponibilizacao-indevida-de-informacoes-pessoais-em-banco-de-dados-gera-dano-moral-presumido.aspx)
- [CONTESTED, UNVERIFIED in primary text: press] REsp 2.221.650, Quarta Turma, reported 13 Feb 2026, held that damage is not presumed for non-sensitive data in a positive registry. [LEX, 13 Feb 2026](https://www.lex.com.br/disponibilizacao-nao-autorizada-de-dados-pessoais-nao-sensiveis-em-cadastro-positivo-nao-gera-dano-moral-presumido/)
- [CONTESTED, pending] **Tema 1.404**, affected on 23 Dec 2025, will decide whether credit-database managers may disclose or sell non-sensitive data without notice or consent and whether damage is presumed. The court page retrieved shows no thesis yet. [TJMG precedent record, 7 Jan 2026](https://www.tjmg.jus.br/portal-tjmg/jurisprudencia/precedentes-qualificados-e-acoes-coletivas/detalhes-de-recurso-repetitivo-8ACC80D09B101BA1019B9A02561F60B6-00.htm)
- [CASE LAW, binding thesis, read in court summary] Tema 710 (REsp 1.419.697, 12 Nov 2014) and Súmula 550: credit scoring is lawful without consent, but must respect privacy and "máxima transparência" and explain data and sources on request. Excessive or sensitive data, or refusal based on wrong data, can create "responsabilidade objetiva e solidária" of provider, database, source and inquirer. The permission concerns **credit-risk scoring** and is not a general license to rate people. [TJAM precedent summary](https://www.tjam.jus.br/index.php/enciclopedia-de-precedentes/direito-do-consumidor/do-cadastro-positivo-ou-crediscore)
- [CASE LAW, UNVERIFIED in primary text: informativo mirror] REsp 2.135.783/DF, Terceira Turma, 18 Jun 2024: data behind a driver's platform profile is personal data. The person "deve ser informado sobre a razão da suspensão de seu perfil" and may seek review of automated professional-profile decisions. Serious conduct can justify immediate suspension with a later defence. [Informativo 817 summary](https://juris.damasio.com.br/jurisprudencia/julgado/817/suspensao-imediata-do-perfil-de-motorista-de-aplicativo-por-infracao-grave-e-recredenciamento-apos-defesa)
- [CASE LAW, first instance, court news] A Santa Catarina judge awarded R$2,000 against a creditor who posted an **admitted** debt on social media with insults and a warning to others. [TJSC, 2 Feb 2023](https://www.tjsc.jus.br/web/imprensa/-/postagem-de-cobranca-em-rede-social-com-xingamentos-ao-devedor-resulta-em-indenizacao)

**PL 2338/2023: exact text and status**

- [PENDING BILL, text read] The Senate-approved text received by the Câmara on 17 Mar 2025 reads: "Art. 13. São vedados o desenvolvimento, a implementação e o uso de sistemas de IA: [...] II − **pelo poder público**, para avaliar, classificar ou ranquear as pessoas naturais, com base no seu comportamento social ou em atributos da sua personalidade, por meio de pontuação universal, para o acesso a bens e serviços e políticas públicas, de forma ilegítima ou desproporcional;" (emphasis added). **It does not ban private scoring.** [Senate text received by the Câmara, 17 Mar 2025, pp. 8-9](https://www.camara.leg.br/proposicoesWeb/prop_mostrarintegra?codteor=2868197)
- [PENDING BILL, text read] Art. 13, I, "c" bans AI assessing personality or past behaviour to predict crimes, infractions or recidivism. Art. 14 makes high-risk the AI used for "avaliação do desempenho e do comportamento das pessoas afetadas nas áreas de emprego, gestão de trabalhadores e **acesso ao emprego por conta própria**" (III; emphasis added), and for eligibility for essential private or public services (IV). An AI system is one that "infere" outputs from inputs (art. 4, I). [Senate text](https://www.camara.leg.br/proposicoesWeb/prop_mostrarintegra?codteor=2868197)
- [SETTLED, status] The bill is not law: "Aguardando Parecer", not reached in plenary on 14-15 Dec 2026, with urgency requested on 15 Dec. No committee report or substitute appears among the 396 procedural entries retrieved, so the Senate wording is the operative draft found. [Câmara history, read 16 Dec 2026](https://dadosabertos.camara.leg.br/api/v2/proposicoes/2487262/tramitacoes)

**ECA Digital profiling**

- [SETTLED] "Perfilamento" is any processing, "automatizada ou não", evaluating aspects of a person to classify them and infer "comportamento, situação econômica" and other traits. For minors it is **prohibited for advertising targeting** (art. 22), as are "perfis comportamentais" built for that purpose, including from grouped data (art. 26). Covered services must default to the most protective privacy setting (art. 7). These articles are not a general ban on adult reputation. [Lei 15.211, 17 Sep 2025](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)

### Inferences

**When does an agreement history become a regulated database?**

| Situation | CDC 43 | Cadastro Positivo |
|---|---|---|
| Each party sees only their own agreements | Access and correction can already apply, because the app holds consumers' personal and consumption data. It is not a referral database | No |
| Subject downloads or shares their own completion record | Likely access and correction duties. Weak case for "entidade de caráter público" while the subject controls disclosure | Generally no, if not built or marketed to support credit |
| App aggregates across agreements and shows third parties whom to trust | **Likely a consumer database or congênere**, including for non-account invitees (art. 29): notice, access, correction, five-year limit, public-character duties | Depends on data and purpose |
| It shows payment punctuality or amounts so people can decide on credit, paying later, advances or other financial risk | Yes | **Likely yes.** Manager requirements, including R$100 million equity, make this unworkable for the product |
| It sells or supplies checks to lenders, landlords, employers or payment firms | Yes | Likely where financial risk is assessed. Employment or tenancy screening adds separate discrimination risks |

The test is content, purpose and actual use. Calling it "reputação", making it free, omitting CPF or limiting viewers does not avoid it.

**Comparison of the four designs**

| Design | Verdict | Why | Minimum conditions |
|---|---|---|---|
| **(a) Public numeric score** | **Very high risk. Not banned by name, likely unlawful as a default. Do not build** | Incompatible reuse of private contract data, no contract necessity, weak legitimate-interest balance, honour harm, likely CDC 43 database, possible credit database, art. 20 | Even opt-in leaves stigma for those unscored and doubtful free consent. No reliable path found for a default or invitee score |
| **(b) Public negative history** | **Unlawful in practice. Treat as prohibited** | CC 17, CP 139 (truth generally no defence), CDC 42 and 71, LGPD 6, 7 and 21. Unadjudicated allegations from an interested party | None practical. A regulated credit bureau is a different, non-public business |
| **(c) Score visible only to counterparties** | **Risky. Conditionally lawful at most, not for MVP** | Anyone can become a counterparty by sending an invitation. It is still profiling and disclosure, likely CDC 43, and possibly credit-risk scoring | Separate opt-in before computation, no effect from refusal, shown only after the subject approves that viewer, no payment or negative inputs, explanation, human review, correction sent to recipients, impact report, counsel sign-off. With these conditions it becomes close to (d) |
| **(d) Private positive record the person chooses to share** | **Lawful with conditions. Recommended if the owner wants reputation** | Closest to self-determination and access to one's own data | All conditions below |

**Conditions for (d)**

1. It is off by default and has its own purpose and consent. It is not bundled into signup, acceptance or a subscription, and invitees are never enrolled.
2. Only the subject sees it or shares it, per recipient, through an expiring and revocable link. No search, directory, indexing, ranking or lookup by phone or email.
3. Use plain facts such as "N acordos concluídos com confirmação das partes" and a period. No number out of 100, percentage, stars, tier, denominator, "confiável" or prediction.
4. **No payment punctuality, amounts, debts, defaults or income.** These move it toward credit history.
5. Declines, counteroffers, cancellations, withdrawals, disputes, blocks, reports filed or received, deletion requests and non-sharing have **no effect and are not shown**. LGPD 21 protects the exercise of rights, and allegations are not facts.
6. It reveals no counterparty name, text, category, evidence or small-number detail that identifies them. Including an agreement uses only a confirmation the counterparty was told could be counted, with an objection route. Counsel should decide whether their separate consent is needed.
7. Absence is neutral and invisible. No "sem histórico" badge, and no product feature, price, limit or acceptance step may require a record. Terms prohibit demanding it for credit, employment or housing.
8. Provide access, the exact counting rule, correction within five business days, notice to share recipients where possible, human review of exclusions, and deletion on opt-out.
9. No minors. No AI, inference or enrichment.
10. Safety reports may support restriction of an account after review, with reason and appeal. They stay separate from reputation and are never disclosed as a mark.
11. Never sell it or sell checks on other people. Subscriptions must not improve, repair or boost it. Paid export formatting is lower risk, but access to one's own data stays free.
12. Complete an impact report, including collusion, coercion to share and exclusion effects, before release.

**Other conclusions**

- The AI bill is a poor compass. A rule-based private count may be outside it entirely and still be unlawful under present law. An AI reputation used to access self-employed work could become high-risk if the bill passes.
- Consent to share does not license the platform to compute a wider profile, nor cure defamation or false data.
- A conflict for the owner: the project rules say "Never create public debtor lists, credit scores, or default public ratings." (a), (b) and a payment-based (c) breach them. (d) can fit only as a non-score, opt-in record, and still needs an explicit owner decision. These notes do not change those rules.
- MVP recommendation: ship no reputation. Retain agreement events only for their own purpose. Do not collect signals "for a future score", because later reuse would need a compatible purpose or a new basis.

### Gaps
- No ANPD decision or STJ judgment was found on reputation built from private agreements, on (d), or on private non-credit negative lists.
- No STJ judgment on online public debtor shaming was retrieved. The TJSC case is first instance.
- Tema 1.404 is pending, and whether it was decided in the last days could not be checked on the STJ's system.
- Lei 12.414 and Decreto 9.936 were extracted by a fetch tool, not read raw.

## 1. What is click acceptance worth as evidence, and what does omitting CPF cost?

### Takeaway
A clicked acceptance can form a valid contract and is admissible evidence. It is not automatically an executive title, and if authenticity is challenged the party producing the record generally has to prove it. Omitting CPF does not invalidate the agreement. It weakens attribution and makes suing the right person harder.

### Cited Findings

**Formation**

- [SETTLED] No special form by default: "A validade da declaração de vontade não dependerá de forma especial, senão quando a lei expressamente a exigir" (art. 107). Validity requires "agente capaz", a lawful and determinable object, and a form not prohibited by law (art. 104). [Código Civil, 10 Jan 2002, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] A proposal binds its maker: "A proposta de contrato obriga o proponente, se o contrário não resultar dos termos dela, da natureza do negócio, ou das circunstâncias do caso" (art. 427). A retraction works if it reaches the other party before or together with the proposal (art. 428, IV). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] "A aceitação fora do prazo, com adições, restrições, ou modificações, importará nova proposta" (art. 431). Contracts between absent parties are generally formed "desde que a aceitação é expedida" (art. 434). Silence can amount to assent only in limited circumstances (art. 111). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)

**CPC as currently worded**

- [SETTLED] Art. 411: "Considera-se autêntico o documento quando: I - o tabelião reconhecer a firma do signatário; II - a autoria estiver identificada por qualquer outro meio legal de certificação, inclusive eletrônico, nos termos da lei; III - não houver impugnação da parte contra quem foi produzido o documento." [CPC, 16 Mar 2015, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] Art. 422: a mechanical or other reproduction proves the facts shown "se a sua conformidade com o documento original não for impugnada". If challenged, digital photographs and internet images need "a respectiva autenticação eletrônica ou, não sendo possível, realizada perícia" (§1). The article also covers "a forma impressa de mensagem eletrônica" (§3). [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] Art. 441: "Serão admitidos documentos eletrônicos produzidos e conservados com a observância da legislação específica." Art. 440 lets the judge assess the weight of an unconverted electronic document, with the parties assured access to its content. [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] A private document loses its force when "for impugnada sua autenticidade e enquanto não se comprovar sua veracidade" (art. 428, I). When authenticity is challenged, the burden falls on "à parte que produziu o documento" (art. 429, II). [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] Art. 784, §4, added by Lei 14.620 of 13 Jul 2023: "Nos títulos executivos constituídos ou atestados por meio eletrônico, é admitida qualquer modalidade de assinatura eletrônica prevista em lei, dispensada a assinatura de testemunhas quando sua integridade for conferida por provedor de assinatura." The general route for a private document remains "assinado pelo devedor e por 2 (duas) testemunhas" (art. 784, III). [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] "Prova escrita sem eficácia de título executivo" can support an ação monitória against a "devedor capaz" for money, goods, or obligations to do or not do (art. 700). [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] Agreed changes to the burden of proof are limited (art. 373, §3), and courts may refuse procedural conventions inserted abusively in adhesion contracts (art. 190, sole paragraph). [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)

**Electronic documents and signatures**

- [SETTLED] MP 2.200-2, art. 10, §2: "O disposto nesta Medida Provisória não obsta a utilização de outro meio de comprovação da autoria e integridade de documentos em forma eletrônica, inclusive os que utilizem certificados não emitidos pela ICP-Brasil, desde que admitido pelas partes como válido ou aceito pela pessoa a quem for oposto o documento." Only ICP-Brasil documents receive the §1 statutory presumption. [MP 2.200-2, 24 Aug 2001](https://www2.camara.leg.br/legin/fed/medpro/2001/medidaprovisoria-2200-2-24-agosto-2001-391394-normaatualizada-pe.html)
- [SETTLED] Lei 14.063's signature chapter "não se aplica [...] à interação: a) entre pessoas naturais ou entre pessoas jurídicas de direito privado" (art. 2, sole paragraph, II). Its simple, advanced and qualified categories are therefore a vocabulary for this product, not a compliance scheme. An advanced signature is uniquely associated with the signer, uses creation data under exclusive control "com elevado nível de confiança", and makes later change detectable (art. 4, II). [Lei 14.063, 23 Sep 2020](https://www2.camara.leg.br/legin/fed/lei/2020/lei-14063-23-setembro-2020-790659-normaatualizada-pl.html)

**STJ**

- [CASE LAW, judgment read] REsp 2.150.278/PR, Terceira Turma, unanimous, 24 Sep 2024: a credit instrument signed through a non-ICP provider may be enforced. Authenticity depends on "o número e a natureza dos fatores de autenticação", with login, password, message codes and biometrics given as examples. Integrity can be shown by hashing. The challenge belongs to the party, not to the judge acting alone. The reasoning (para. 29) describes a simple signature as generally single-factor and an advanced one as multi-factor, mentioning email confirmations and SMS codes. [REsp 2.150.278, 24 Sep 2024](https://processo.stj.jus.br/SCON/GetInteiroTeorDoAcordao?dt=&num_registro=202402128921)
- [CASE LAW, same judgment] Paras. 23-24 describe the waiver of two witnesses for electronic contracts as having moved from exceptional (REsp 1.495.920, 2018) toward a general rule. Para. 58 ties §4 to integrity "conferida por provedor de assinatura". [REsp 2.150.278](https://processo.stj.jus.br/SCON/GetInteiroTeorDoAcordao?dt=&num_registro=202402128921)
- [CASE LAW, official summary read] REsp 2.205.708/PR, Quarta Turma, unanimous, 4 Nov 2025: a judge may not reject a signed electronic credit instrument on their own motion merely because it lacks ICP-Brasil. §4 accepts any signature modality where the provider confirms integrity. [STJ Informativo 871, 18 Nov 2025](https://scon.stj.jus.br/jurisprudencia/externo/informativo/?acao=pesquisar&amp=&aplicacao=informativo&amp=&livre=%40CNOT%3D%27021938%27); [IRIB summary, 14 Jan 2026](https://www.irib.org.br/informativo-de-jurisprudencia-do-stj-destaca-direito-real-de-habitacao-e-integridade-de-documentos-eletronicos/)
- [CASE LAW, UNVERIFIED in primary text: press] REsp 2.197.156, Terceira Turma, reported March 2026: a generic denial did not void a non-ICP digital loan, and acceptance of the method could be tacit through conduct. The evidence was much stronger than this product will have: selfie, photo of a driving licence, geolocation, personal data and device use, with no fraud indicators. [LEX, 18 Mar 2026](https://www.lex.com.br/terceira-turma-valida-emprestimo-digital-com-assinatura-em-plataforma-nao-certificada-pela-icp-brasil/); [ConJur, 23 Mar 2026](https://www.conjur.com.br/2026-mar-23/questionamento-generico-de-assinatura-digital-nao-invalida-contrato//?print=1)
- [CASE LAW, UNVERIFIED in primary text: press] Terceira Turma, reported 1 Apr 2026: a power of attorney generally needs no ICP-Brasil, but on reasoned doubt or signs of abusive litigation a judge may require a qualified signature. The appeal was dismissed, so flexibility has limits. [ConJur, 1 Apr 2026](https://www.conjur.com.br/2026-abr-01/procuracao-sem-icp-e-valida-se-nao-houver-duvida-sobre-autenticidade//?print=1)
- [CASE LAW, binding thesis within bank contracts, read in TJDFT's summary] Tema 1.061 puts the burden of proving a challenged signature on the financial institution that produced the contract. TJDFT applied it to electronic signatures on 30 Jul 2025. [TJDFT on Tema 1.061](https://www.tjdft.jus.br/consultas/jurisprudencia/jurisprudencia-em-temas/precedentes-qualificados-na-visao-do-tjdft/direito-civil/contrato-bancario/tema-1061-do-stj)

**Identification without CPF**

- [SETTLED] A complaint must state names, civil status, profession, "o número de inscrição no Cadastro de Pessoas Físicas", email and address of both parties (art. 319, II). The plaintiff may ask the judge for searches (§1). The complaint is not dismissed if service is possible (§2) or if obtaining the data would make access to justice impossible or excessively burdensome (§3). [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] A quittance states amount and kind of debt, debtor or payer, time and place, and bears the creditor's signature, but is still valid without these "se de seus termos ou das circunstâncias resultar haver sido paga a dívida" (art. 320). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [GUIDANCE] A typed CPF without evidence of truth and ownership "equipara-se à autodeclaração" for age-assurance purposes. [ANPD age-assurance guide, 9 Dec 2026, p. 16](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-mecanismos-de-afericao-de-idade.pdf/@@display-file/file)

### Inferences

| Evidence level | Likely value | What it does not establish |
|---|---|---|
| Link opened | Evidence of delivery or access at most | Assent or identity |
| Click with no verification | Admissible, easy to deny | Who clicked |
| **Planned: click + OTP to phone or email + exact snapshot + method clause + later conduct** | A documentary record, plausible support for an ordinary or monitória action | Civil identity, the ICP presumption, a secure claim to executive-title status |
| The same plus a verified CPF or a selfie and document | Stronger attribution, closer to REsp 2.197.156 | Immunity from challenge |
| External signature provider | Best fit for art. 784, §4 | Validity of unlawful terms or capacity |

- [CONTESTED] "Provedor de assinatura" is not defined in §4. The STJ authorities retrieved involve signature platforms or financial institutions with authentication reports. None holds that a record-keeping app qualifies. A product that says it is not a signature service should not also claim §4.
- [INFERENCE] The STJ's multi-factor language helps OTP, but it is reasoning about a credit co-operative's platform. An invite link and an OTP received on the same phone may amount to one factor. Do not label the flow "assinatura avançada".
- [INFERENCE] The creator chooses the invitee's phone number. If the creator typed a number they control, they could "accept" for the other person. Record who supplied the destination, show the verified channel to both sides, and treat later independent conduct (payment, messages, confirmation) as corroboration.
- [INFERENCE] The acceptance text should contain a separate, plain clause in which each person accepts this electronic method as proof of authorship and integrity between them, tracking MP art. 10, §2. The clause cannot help against someone who proves they never clicked.
- [INFERENCE] What omitting CPF costs:
  1. No cost to formal validity.
  2. Homonyms and recycled phone numbers make attribution contestable.
  3. The claimant must find CPF and address elsewhere or ask for court searches.
  4. Consumer collection documents cannot comply with CDC 42-A without the supplier's CPF or CNPJ (question 3).
  5. A typed, unverified CPF would fix items 3-4 far more than item 2.
- [INFERENCE] A low-data mitigation is a declared full name, verified channel, optional city and UF, and an export telling users to keep the Pix receipt and their own identification of the counterparty.
- [INFERENCE] Revoking an invitation link is not necessarily a legal retraction of a proposal. The invitation must state either an expiry and a right to withdraw before acceptance, or that nothing binds until both confirm. A counterproposal must clear the other side's acceptance.
- [INFERENCE] A hash held only by the platform detects inconsistency. It does not prove that the platform did not alter the record. Give both parties an identical copy at acceptance, which creates independent copies.

### Gaps
- No STJ decision was found on OTP-only acceptance between two individuals on a neutral, non-signature app.
- The judgments in REsp 2.197.156 and the 2026 power-of-attorney case were not read.
- AgInt nos EDcl no AgInt no AREsp 2.880.886 (reportedly published 12 Jun 2026, on missing witnesses) could not be retrieved and is not relied on.
- Lower-court practice on §4 was not surveyed.

## 2. If a general agreement records a loan between individuals, what are the limits, and should interest or penalty fields exist?

### Takeaway
With no loan category, the product needs no loan workflow, but users can still describe loans in a general agreement. Interest between individuals is still capped by the usury decree, and since 2024 the calculation is variable and disputed. **Version 1 should have no interest, penalty, late-fee or accrual fields or calculators**, and must never match, fund, collect or route money.

### Cited Findings

**Interest after Lei 14.905/2024**

- [SETTLED] Art. 591: "Destinando-se o mútuo a fins econômicos, presumem-se devidos juros." If no rate is agreed, "aplica-se a taxa legal prevista no art. 406". [Código Civil, as amended 28 Jun 2024](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] Art. 406, §1: "A taxa legal corresponderá à taxa referencial do Sistema Especial de Liquidação e de Custódia (Selic), deduzido o índice de atualização monetária de que trata o parágrafo único do art. 389". A negative result counts as zero (§3). IPCA is the default index (art. 389, sole paragraph). Default also brings interest, indexation and lawyers' fees (art. 389). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] The monthly calculation uses the prior month's Selic and IPCA-15. [Resolução CMN 5.171, 29 Aug 2024](https://www.bcb.gov.br/api/conteudo/app/normativos/exibenormativo?p1=RESOLU%C3%87%C3%83O%20CMN&p2=5171)
- [SETTLED, data] Published legal rate, percent per month: Sep 2026 1.499119; Oct 2026 0.379020; Nov 2026 0.749583; Dec 2026 0.747751. [Banco Central series 29543, retrieved 16 Dec 2026](https://api.bcb.gov.br/dados/serie/bcdata.sgs.29543/dados/ultimos/4?formato=json)
- [UNVERIFIED in primary text: fetch-tool extraction of the official page] Lei 14.905, art. 3 removes the usury decree only for obligations "contratadas entre pessoas jurídicas", "representadas por títulos de crédito ou valores mobiliários", contracted with financial institutions and other listed lenders, or made in financial, capital or securities markets. An ordinary contract between individuals is not excepted. [Lei 14.905, 28 Jun 2024 (via fetch summary)](https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2024/lei/l14905.htm)
- [SETTLED] Decreto 22.626, art. 1: "É vedado [...] estipular em quaisquer contratos taxas de juros superiores ao dobro da taxa legal". §3 requires the rate to be stipulated in a public or private writing and otherwise supplies 6% a year from suit or protest. Art. 4 bars interest on interest, save annual accumulation. Art. 5 allows only a 1% increase for default. [Decreto 22.626, 7 Apr 1933, consolidated](https://www2.camara.leg.br/legin/fed/decret/1930-1939/decreto-22626-7-abril-1933-503405-normaatualizada-pe.html)
- [SETTLED] On penalties the same decree says "Não é válida a cláusula penal superior á importancia de 10 % do valor da divida" (art. 9) and makes penalties collectable only if suit is brought (art. 8). Art. 11 declares an infringing contract null. Art. 13 criminalizes concealment of the true rate and names "o agente e o intermediário" as co-authors. [Decreto 22.626](https://www2.camara.leg.br/legin/fed/decret/1930-1939/decreto-22626-7-abril-1933-503405-normaatualizada-pe.html)
- [SETTLED] General civil law caps a penalty at the principal obligation (art. 412) and requires reduction where partly performed or manifestly excessive (art. 413). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] Agiotagem as a crime: "cobrar juros, comissões ou descontos percentuais, sobre dívidas em dinheiro, superiores à taxa permitida por lei" carries six months to two years' detention plus a fine. It also covers "procuradores, mandatário ou mediadores que intervierem na operação usurária" (art. 4, a and §1). [Lei 1.521, 26 Dec 1951](https://www2.camara.leg.br/legin/fed/lei/1950-1959/lei-1521-26-dezembro-1951-362018-normaatualizada-pl.html)
- [CASE LAW, pre-2024, UNVERIFIED in primary text: summaries] REsp 1.987.016/RS, Terceira Turma, judged 6 Sep 2022: non-financial lenders were limited to 12% a year with annual capitalization. For usurious private loans "deve apenas haver a redução dos juros estipulados para o limite legal, conservando-se o negócio jurídico". This softens the literal nullity in art. 11. [Judgment summary, 2022](https://informativos.trilhante.com.br/julgados/stj-resp-1987016-rs); [LEX, 7 Nov 2022](https://www.lex.com.br/faturizadoras-podem-emprestar-dinheiro-nos-mesmos-moldes-dos-particulares-define-terceira-turma/)
- [CONTESTED] A 2026 commentary says natural-person contracts remain capped at twice the legal rate, but that the law does not say whether to measure at signing or in each period, and that a zero legal rate could produce a zero cap and criminal exposure. [Migalhas, 5 Oct 2026](https://www.migalhas.com.br/depeso/465275/taxa-legal-de-juros-teto-variavel-taxa-zero-e-autonomia-privada)
- [CONTESTED] An earlier commentary argues that most loans lost their cap, "ressalvadas eventuais operações com pessoas naturais, não representadas em títulos de crédito". [Marlon Tomazette, 4 Jul 2024](https://cnbsp.org.br/2024/07/04/artigo-vou-pagar-quanto-a-nova-disciplina-dos-juros-remuneratorios-nos-contratos-de-mutuo-em-razao-da-lei-14-905-24-por-marlon-tomazette/)

**Form, proof, term, limitation**

- [SETTLED] A money loan is mútuo (art. 586) and has no special written form (art. 107). Documents and witnesses are among the admissible proofs (art. 212). Testimony is admissible as subsidiary or complementary to writing whatever the value (art. 227, sole paragraph). The old caput of art. 227 was revoked by the 2015 CPC. [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] "A prova testemunhal é sempre admissível, não dispondo a lei de modo diverso" (art. 442). Where written proof is required, testimony is allowed with "começo de prova por escrito" from the opposing party (art. 444), or where writing was morally or materially unobtainable, as with kinship (art. 445). The claimant proves the constitutive fact (art. 373, I). [CPC](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html)
- [SETTLED] With no agreed term, a money loan runs "de trinta dias, pelo menos" (art. 592, II). Collection of liquid debts in an instrument prescribes in five years (art. 206, §5, I). The parties cannot alter limitation periods (art. 192). An unequivocal acknowledgement by the debtor interrupts limitation, once only (art. 202, VI). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [CASE LAW, official news read, judgment UNVERIFIED in primary text] REsp 2.241.623, Terceira Turma, reported 7 Oct 2026: for a dateless money loan, limitation starts when the 30 days expire, not at a later demand. A 2017 loan sued on in 2024 was time-barred. "Vencido o prazo de 30 dias, a obrigação de restituição se torna exigível." [STJ, 7 Oct 2026](https://www.stj.jus.br/sites/portalp/Paginas/Comunicacao/Noticias/2026/07102026-No-emprestimo-de-dinheiro-sem-data-de-devolucao--prescricao-comeca-a-correr-30-dias-apos-o-contrato.aspx)
- [SETTLED] With principal and interest outstanding, payment goes first to interest unless agreed otherwise (art. 354). A simulated deal is null, although the concealed deal may survive (art. 167). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)

**Licensing boundary**

- [SETTLED] Peer lending through a platform is defined as "operações de intermediação financeira em que recursos financeiros coletados dos credores são direcionados aos devedores, após negociação em plataforma eletrônica" (art. 16). It "somente podem ser realizadas por sociedades de empréstimo entre pessoas" (art. 17). A plataforma eletrônica is a system that "conecta credores e devedores" (art. 2, II). In the SEP procedure funds pass through the SEP and it is party to or issuer or beneficiary of the instruments (art. 19). [Resolução CMN 5.050, 25 Nov 2022, amended through 2025](https://www.bcb.gov.br/api/conteudo/app/normativos/exibenormativo?p1=RESOLU%C3%87%C3%83O%20CMN&p2=5050)
- [UNVERIFIED in primary text: fetch-tool extraction of the official page] A financial institution is one with "coleta, intermediação ou aplicação de recursos financeiros próprios ou de terceiros" as principal or accessory activity, or custody of third-party value. Individuals doing so "de forma permanente ou eventual" are equated (art. 17). Prior authorization is required (art. 18). [Lei 4.595, 31 Dec 1964 (via fetch summary)](https://www.planalto.gov.br/ccivil_03/leis/l4595.htm)
- [UNVERIFIED in primary text: fetch-tool extraction of the official page] Operating a financial institution without authorization carries one to four years' imprisonment plus a fine (art. 16). [Lei 7.492, 16 Jun 1986 (via fetch summary)](https://www.planalto.gov.br/ccivil_03/leis/l7492.htm)
- [SETTLED] The 25 Nov 2026 CMN vote 86/2026 that appears in searches amends credit-operation rules for financial institutions (Resolução 5.004). It is not an amendment to the SEP regime. [Voto CMN 86/2026, 25 Nov 2026](https://normativos.bcb.gov.br/Votos/CMN/202686/Voto_do_CMN_86_2026.pdf)

### Inferences
- [INFERENCE] Twice the published monthly legal rate is about 3.00% for Sep, **0.76% for Oct**, 1.50% for Nov and 1.50% for Dec 2026. The familiar "1% ao mês" would have exceeded a period-by-period cap in October. A static validator such as "maximum 1%" or "maximum 12% a year" is therefore unsafe, and a dynamic one would encode a disputed legal theory.
- [INFERENCE] Under the revised scope there is no loan template, lender or borrower role, principal field or loan marketing. A general agreement may have optional fixed amounts and dates, entered by the users, in integer centavos of BRL, plus payment-evidence and confirmation events.
- [INFERENCE] Never compute an amount from a rate, add to an amount after a due date, or generate installments with an increment. The app cannot detect interest hidden inside user-entered totals. It should state that it does not assess or endorse terms, forbid usury in its terms, and act on reports.
- [INFERENCE] Do not say "nunca haverá juros". Statutory default interest and indexation can arise even for a zero-interest loan.
- [INFERENCE] Free text can still contain interest. State that the product does not support such terms, do not calculate, remind about or restate them as amounts due, and give counsel the question whether to block obvious patterns.
- [INFERENCE] Do not generate promissory notes or other credit instruments. They change both the usury analysis and the product's character.
- [INFERENCE] Debtor actions such as "confirmo o saldo" can be acknowledgements that restart limitation. Label them plainly. Never turn "recebi o lembrete" or a view into an acknowledgement.
- [INFERENCE] Recording an existing bilateral loan, without funds, matching, scoring, pricing, guarantee or success fee, falls outside the art. 16 operation, which requires collected and redirected funds. This is a reasoned boundary, not a Banco Central ruling. Risk rises with discovery of lenders, rate suggestion, Pix initiation, revenue tied to loan value or recovery, and tools or marketing aimed at repeat lenders.
- [INFERENCE] A repeat-lender pattern (one creator with many interest-bearing debtors) is the agiotagem misuse case. Terms of use should forbid it. Detection should avoid creating debtor profiles or scores.

### Gaps
- No post-30-Aug-2024 STJ holding was found on how twice the variable legal rate is measured between individuals.
- No reliable decision was retrieved on whether a Pix receipt alone proves a loan rather than a gift.
- No Banco Central opinion on pure record-keeping apps was found.
- Income-tax and ITCMD treatment of private loans and forgiven debts was not researched.

## 3. What limits reminders, and what consumer rules apply to service agreements?

### Takeaway
Reminders are lawful if neutral, accurate and restrained. In consumer relationships collection is constrained by criminal as well as civil rules. A freelancer who habitually sells services to end users is normally a supplier, which brings quote, information, change and, for distance contracts, seven-day withdrawal rules. CDC 42-A directly conflicts with a strict no-CPF design if the app produces collection documents.

### Cited Findings

**Scope**

- [SETTLED] A supplier includes any natural person who carries on service provision, and a service is paid activity in the consumer market, excluding employment (art. 3). A consumer is the end recipient (art. 2). [CDC, 11 Sep 1990, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)

**Reminders and collection**

- [SETTLED] Art. 42: "Na cobrança de débitos, o consumidor inadimplente não será exposto a ridículo, nem será submetido a qualquer tipo de constrangimento ou ameaça." Undue amounts paid are repayable double, save justified error (sole paragraph). [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] Art. 71 criminalizes collection using threat, coercion, false or misleading statements or any procedure that "exponha o consumidor, injustificadamente, a ridículo ou interfira com seu trabalho, descanso ou lazer". The penalty is three months to one year plus a fine. [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] Art. 42-A: "Em todos os documentos de cobrança de débitos apresentados ao consumidor, deverão constar o nome, o endereço e o número de inscrição no Cadastro de Pessoas Físicas - CPF ou no Cadastro Nacional de Pessoa Jurídica - CNPJ do fornecedor". [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] Suppliers may not pass on "informação depreciativa" about a consumer exercising rights (art. 39, VII). Consumer databases carry access, notice and correction duties and a five-year limit on negative information (art. 43). [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] Outside consumer relations, repeated pursuit that invades or disturbs "sua esfera de liberdade ou privacidade" can be stalking (art. 147-A). Threats (art. 147), disclosure of a private document without just cause (art. 153) and self-help (art. 345) are also offences. [Código Penal, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/declei/1940-1949/decreto-lei-2848-7-dezembro-1940-412868-normaatualizada-pe.html)
- [SETTLED] Suing for a debt already paid, without crediting it, can cost double the amount, and asking for more than is due can cost the excess amount claimed (art. 940). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)

**Quotes, formation, withdrawal**

- [SETTLED] Art. 40: the supplier must give a "orçamento prévio discriminando o valor da mão-de-obra, dos materiais e equipamentos a serem empregados, as condições de pagamento, bem como as datas de início e término dos serviços". It is valid for ten days from receipt unless agreed otherwise (§1). Once approved it changes only by free negotiation (§2). The consumer does not bear unquoted third-party costs (§3). [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] It is abusive to perform services "sem a prévia elaboração de orçamento e autorização expressa do consumidor", subject to prior practice between the parties (art. 39, VI), or to fail to set a deadline (art. 39, XII). Unilateral price or content changes are void (art. 51, X and XIII). Consumers are not bound by terms they could not know or understand (art. 46). Written statements and pre-contracts bind the supplier (art. 48). [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] Art. 49: "O consumidor pode desistir do contrato, no prazo de 7 dias a contar de sua assinatura ou do ato de recebimento do produto ou serviço, sempre que a contratação [...] ocorrer fora do estabelecimento comercial, especialmente por telefone ou a domicílio." Amounts paid are refunded immediately, indexed. The text has no express exception for custom or started services. [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] For e-commerce, the medium must show the supplier's name and, "quando houver", CPF or CNPJ, physical and electronic address, total price and full conditions (art. 2). The supplier must give a summary, error correction, immediate confirmation of acceptance, a storable copy, and a service channel answering within five days (art. 4). It must explain withdrawal, allow it through the same tool and confirm receipt immediately (art. 5). [Decreto 7.962, 15 Mar 2013](https://www2.camara.leg.br/legin/fed/decret/2013/decreto-7962-15-marco-2013-775557-publicacaooriginal-139266-pe.html)
- [SETTLED] Where a supplier grants credit or financing, late-payment fines cannot exceed 2% of the installment (art. 52, §1). [CDC](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html)
- [SETTLED] A non-employment service contract cannot be agreed for more than four years (art. 598). Open-ended ones end on statutory notice (art. 599). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)

### Inferences
- [INFERENCE] Reminder rules to build:
  - send only to the verified participant, never to family, employer, guarantors or groups;
  - send no debt reminder before acceptance, only a capped invitation nudge with opt-out;
  - use neutral wording, with no amount or counterparty in lock-screen or SMS previews;
  - use fixed templates, with no creator free text in platform-sent messages;
  - cap frequency, provide snooze and mute, and keep quiet hours (for example 08:00-20:00 local, no Sundays or holidays, as a product default rather than a statute);
  - suppress on "paid, awaiting confirmation", dispute, withdrawal, cancellation, completion or possible limitation;
  - never threaten registries, police, suit or publicity;
  - log template and send time, not content.
- [INFERENCE] Automatic reminders that state a consumer's amount due may be "documentos de cobrança". Options, for the owner to decide:
  - (A) keep them as bilateral calendar notices, with no demand, amount-due statement or payment instruction, and have counsel confirm;
  - (B) approve optional supplier CPF/CNPJ and address fields on documents a user chooses to generate, never required from invitees and with no account-level split;
  - (C) exclude consumer-debt collection.

  Start with A. B would depart from the current no-CPF decision.
- [INFERENCE] The app itself is a supplier to its users (including free users if it profits indirectly), so its own terms, sales and cancellations must comply independently of users' agreements.
- [INFERENCE] With no personal/professional split, do not build a supplier classification. A general agreement can offer optional fields for description, price breakdown, start and end dates, expiry and conditions, with a short notice that consumer rights apply whenever one side habitually supplies and the other is the end recipient. Decline and cancellation or withdrawal notices must be available to everyone without the app ruling on their legal effect.
- [INFERENCE] Removing the split does not remove the CDC. It shifts responsibility to users and to clear notices. "Professional tools" (branded exports, saved templates, client organization) will attract habitual suppliers and make CDC 40, 42-A and 49 more relevant. Review those tools before selling them.
- [INFERENCE] The app's own subscriptions are distance consumer contracts. They need clear price and renewal terms, electronic cancellation and the seven-day withdrawal route with refund, across web and stores. Ending a subscription should not remove access to agreements already made or to personal-data export.
- [INFERENCE] Decline, block and report: declining needs no reason and creates no negative mark. Blocking stops invitations, nudges and free text from that person but does not cancel an accepted agreement or erase either party's record. Offer a neutral way to deliver cancellation and withdrawal notices despite a block. Reports are private, acknowledged, reasoned and appealable, and are not acceptance, dispute or proof.
- [CONTESTED] Whether art. 49 reaches a service negotiated in person and merely confirmed in the app, or a bespoke service already performed. Record the facts and do not decide eligibility automatically. A waiver checkbox should not be assumed valid.

### Gaps
- No federal statute fixing collection-message hours was verified. State and municipal laws and any 2026 bills were not surveyed.
- 2026 case law on art. 49 and personalized services was not retrieved.
- Whether a platform sending reminders for creditors counts as a collection agent is unresolved.

## 4. LGPD: what bases, invitee rules, deletion, transfers, incidents, DPO and regulator status apply?

### Takeaway
The app is fully covered even where its individual users are exempt. Use contract and legitimate interest rather than blanket consent, give invitees notice at first contact, and design append-only history so content and identity can be restricted or erased. The ANPD is now a regulatory agency that also enforces ECA Digital and Marco Civil platform duties.

### Cited Findings

**Regulator**

- [SETTLED] Art. 55-A now creates the "Agência Nacional de Proteção de Dados (ANPD), autarquia de natureza especial", with functional, technical, decision-making, administrative and financial autonomy, under MP 1.317 of 17 Sep 2025 converted into Lei 15.352 of 25 Feb 2026. [LGPD, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] The agency regulates and enforces ECA Digital (Decreto 12.622/2025; Decreto 12.880/2026) and received a new structure by Decreto 12.881/2026. [ANPD ECA Digital page, modified 14 Dec 2026](https://www.gov.br/anpd/pt-br/assuntos/eca-digital)
- [SETTLED] It also enforces application-provider duties under the Marco Civil regulation (art. 19-A). [Decreto 12.975, 20 May 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html)
- [SETTLED] LGPD fines reach 2% of Brazilian group revenue, capped at R$50 million per infraction, alongside blocking, deletion and suspension (art. 52). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)

**Scope and bases**

- [SETTLED] The exemption is only for processing "realizado por pessoa natural para fins exclusivamente particulares e não econômicos" (art. 4, I). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Contract basis: "quando necessário para a execução de contrato ou de procedimentos preliminares relacionados a contrato do qual seja parte o titular, a pedido do titular dos dados" (art. 7, V). Others include legal obligation (II), regular exercise of rights in judicial, administrative or arbitral proceedings (VI), and legitimate interests of the controller or a third party, unless the subject's rights prevail (IX). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Legitimate interest allows only strictly necessary data, requires transparency and may trigger an impact-report request (art. 10). Processing records are required, especially for that basis (art. 37). Privacy notices need purpose, duration, controller, contact, sharing and rights (art. 9). Security applies "desde a fase de concepção" (art. 46, §2). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [GUIDANCE] The ANPD recommends a three-stage balancing test. The controller must be able to show that processing is reasonably expected, considering prior relationship and whether data came from a third party, and must give the subject the means to judge this. [ANPD legitimate-interest guide, Feb 2024 (public-body mirror), pp. 22-23, 29-33](https://tce.pb.gov.br/wp-content/uploads/2025/03/guia_legitimo_interesse.pdf)
- [GUIDANCE] Enunciado 1 of 22 May 2023: children's and adolescents' data "poderá ser realizado com base nas hipóteses legais previstas no art. 7º ou no art. 11 [...] desde que observado e prevalecente o seu melhor interesse". [Quoted in the ANPD guide, Feb 2024](https://tce.pb.gov.br/wp-content/uploads/2025/03/guia_legitimo_interesse.pdf)
- [SETTLED] Sensitive data needs an art. 11 basis, which can include the regular exercise of rights "inclusive em contrato". [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)

**Rights and deletion**

- [SETTLED] Access is immediate in simplified form, or within 15 days in a complete statement (art. 19). Rights include correction, anonymization, blocking or deletion of excessive or unlawful data (art. 18, III-IV). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] Art. 18, VI is "eliminação dos dados pessoais tratados com o consentimento do titular, exceto nas hipóteses previstas no art. 16". After processing ends, retention is allowed for legal obligation, research, lawful transfer to a third party, or anonymized use exclusive to the controller (art. 16). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] The Marco Civil adds a broader right: "exclusão definitiva dos dados pessoais que tiver fornecido a determinada aplicação de internet, a seu requerimento, ao término da relação entre as partes, ressalvadas as hipóteses de guarda obrigatória de registros previstas nesta Lei e na que dispõe sobre a proteção de dados pessoais" (art. 7, X). It also speaks of "consentimento expresso" for processing (art. 7, IX). [Marco Civil, 23 Apr 2014, amended 2018](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html)
- [SETTLED] Providers must keep the least data possible and delete it when the purpose or the legal retention period ends (art. 13, §2). [Decreto 8.771, 11 May 2016, consolidated](https://www2.camara.leg.br/legin/fed/decret/2016/decreto-8771-11-maio-2016-783094-normaatualizada-pe.html)

**Transfers**

- [SETTLED] Transfers abroad need an art. 33 mechanism, such as adequacy, clauses, specific highlighted consent, or necessity under art. 7, II, V or VI. [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [UNVERIFIED in primary text: fetch-tool extraction of the official page] Exporter-to-importer movement is a transfer, while direct collection from the data subject from abroad is not. Standard clauses are valid only if adopted "integral e sem alteração do texto" (Annex I, art. 16). A request for the clauses is answered within 15 days (art. 17, §1). The 12-month adaptation period from August 2024 has expired. [Resolução CD/ANPD 19, 23 Aug 2024](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/resolucao-cd-anpd-no-19-de-23-de-agosto-de-2024)
- [SETTLED] The only adequacy decision listed is the European Union's (Resolução 32 of 26 Jan 2026). No foreign clauses have been recognized as equivalent, and the United States is not listed. [ANPD international-transfer page, retrieved 16 Dec 2026](https://www.gov.br/anpd/pt-br/assuntos/assuntos-internacionais/international-affairs)

**Incidents**

- [SETTLED] Incidents "que possa acarretar risco ou dano relevante" must be notified to the ANPD and data subjects (art. 48). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED] The deadline is three business days, with supplements within 20 business days. [ANPD incident page, modified 28 Nov 2026](https://www.gov.br/anpd/pt-br/canais_atendimento/agente-de-tratamento/comunicado-de-incidente-de-seguranca-cis)
- [SETTLED, official published text read] An incident is notifiable where it can significantly affect rights **and** involves at least one of: "dados pessoais sensíveis"; data of "crianças, de adolescentes ou de idosos"; "dados financeiros"; "dados de autenticação em sistemas"; data under legal, judicial or professional secrecy; or large-scale data (art. 5). "Dado financeiro" expressly includes transaction data "inclusive para contratação de serviços e aquisição de produtos". [Resolução CD/ANPD 15, 24 Apr 2024, as published 26 Apr 2024, in the ANPD case file, pp. 1029-1030](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/documentos/rcis___anonimizado_final_ocultado_2_parte3.pdf/@@display-file/file)
- [SETTLED, official published text read] Both the ANPD (art. 6) and data subjects (art. 9) are notified within three business days from knowledge that the incident affected personal data. The ANPD notice can be supplemented within 20 business days. These periods double for eligible small agents (art. 6, §8; art. 9, §6). A declaration that subjects were notified follows within three business days after that deadline (art. 9, §4). Every incident, notified or not, is recorded for at least five years (art. 10). [Resolução CD/ANPD 15](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/documentos/rcis___anonimizado_final_ocultado_2_parte3.pdf/@@display-file/file)

**DPO and small agents**

- [SETTLED] "O controlador deverá indicar encarregado", with identity and contact published (art. 41). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED, official published text read] A DPO is appointed "por ato formal", meaning a written, dated and signed document, and may be a natural or legal person. Exempt small agents must provide a channel (art. 3). A substitute is formally designated (art. 4), and conflicts of interest must be avoided (art. 21). [Resolução CD/ANPD 18, 16 Jul 2024, as published 17 Jul 2024, in the ANPD case file, p. 1228](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/processo_integra_-resolucao_cd_anpd_no_18_2024.pdf/@@display-file/file)
- [SETTLED] Small agents, including startups within revenue limits, "não são obrigados a indicar o encarregado" but must provide a channel (art. 11), and get double deadlines for rights and incidents (art. 14). They **lose all this** for high-risk processing (art. 3). High risk is one general criterion (large scale, or able to significantly affect rights, expressly including material or moral harm, reputation and financial fraud) plus one specific criterion (emerging technology, surveillance, solely automated decisions, or sensitive, minors' **or elderly people's** data) (art. 4). [Resolução CD/ANPD 2, 27 Jan 2022, amended 2024](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/resolucao-cd-anpd-no-2-de-27-de-janeiro-de-2022)

### Inferences

Proposed legal-basis map:

| Processing | Proposed basis | Condition |
|---|---|---|
| Creator account, OTP, own agreements | Contract (7, V) | Only necessary fields |
| Invitee name and channel before they respond | Legitimate interest of creator and controller (7, IX) | Balancing test. The invitee has not requested anything, so V is doubtful |
| Invitee after acting | Contract (7, V) | Separate terms of service from agreement acceptance |
| Counterparty's copy after one account is deleted | Contract with the remaining user; legitimate interest; exercise of rights where genuinely applicable | Documented retention limit |
| Marco Civil logs | Legal obligation (7, II) | Six months, segregated |
| Security and fraud | Legitimate interest | No profiling or scores |
| Marketing, optional analytics | Consent | Separate and revocable |
| Third-party AI on agreement text | None presumed | Separate assessment, notice, processor terms, transfer mechanism |

- [INFERENCE] The platform is at least controller for accounts, security, notifications and retention. A professional user is also a controller for customer data. Calling the platform a mere processor is not safe, because it sets the essential means and serves both sides.
- [INFERENCE] The first invitation screen needs, before any action: who supplied the data, what is held, why, the retention period, "não conheço esta pessoa", object or decline, and deletion. Purge unanswered invitations on a short schedule (proposal: 30 days). Show full terms only after OTP to the intended channel, because a forwarded link would otherwise disclose financial data. This tightens the current "view without account" design without requiring an account or install.
- [INFERENCE] Deletion must be a matrix, not one switch:
  - unaccepted drafts and invitations: delete;
  - the departing user's credentials, devices, preferences and unused evidence: delete;
  - accepted versions: withdraw from the departing user, and keep only what the counterparty legitimately needs, for a fixed period, with explanation;
  - when the last participant leaves or the period ends: delete or truly anonymize;
  - logs: six months;
  - legal holds: specific and time-limited.
- [INFERENCE] Consider five years after the final due date or completion as a retention **hypothesis** tied to CC 206, §5, I. It is not a legal retention duty, and the 10-year residual period (CC 205) may apply to some claims.
- [INFERENCE] "Append-only" and erasure are compatible only if designed from day one:
  - event skeletons hold opaque IDs, with no names, phones, terms or free text;
  - content and identity live in separately encrypted, erasable stores with per-record keys;
  - tombstones and restriction states are events;
  - backups expire.

  Plain hashes of phone numbers or short agreement texts can be reversed by guessing and may remain personal data, so use keyed hashes.
- [INFERENCE] Almost any material breach of this database involves financial or authentication data, so plan for notification. Plan around three business days even if six might be available.
- [INFERENCE] Do not count on the small-agent exemption. Elderly users plus financial and reputational harm can meet both high-risk criteria. Name a DPO before public launch.
- [INFERENCE] Free text and receipts will sometimes contain CPF, health or third-party data despite non-collection. Warn, restrict and allow redaction. "No CPF" is not true of evidence files.
- [INFERENCE] SMS, email, crash, push and cloud vendors can all create transfers even with a São Paulo database. Inventory each and execute the Brazilian clauses.

### Gaps
- No ANPD decision was found on deleting bilateral records or on the interaction of Marco Civil art. 7, IX and X with LGPD bases.
- The search for November-December 2026 ANPD resolutions was not exhaustive.

## 5. ECA Digital and minors: does it apply, what age assurance is required, and can minors contract?

### Takeaway
ECA Digital has been in force since 17 March 2026. It applies only to child-directed or "likely access" services, so a narrow 18+ agreement ledger has a credible out-of-scope position, but self-labelling does not decide it. **Adding generative AI drafting changes this, because ANPD guidance presumes such systems are likely-access.** Capacity rules independently justify adults only.

### Cited Findings

**In force, scope**

- [SETTLED] "Esta Lei entra em vigor em 17 de março de 2026" (art. 41-A, added by Lei 15.352 of 25 Feb 2026). [Lei 15.211, 17 Sep 2025, current to 16 Dec 2026](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)
- [SETTLED] It covers IT products "direcionado a crianças e a adolescentes no País ou de acesso provável por eles" (art. 1). Likely access is:
  - "I - suficiente probabilidade de uso e atratividade";
  - "II - considerável facilidade ao acesso e utilização";
  - "III - significativo grau de risco à privacidade, à segurança ou ao desenvolvimento biopsicossocial [...] especialmente no caso de produtos ou serviços que tenham por finalidade permitir a interação social e o compartilhamento de informações em larga escala".

  [Lei 15.211](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)
- [GUIDANCE] The three criteria are cumulative: "é necessária a presença concomitante dos três requisitos." The provider's self-assessment does not bind the ANPD. The test looks at real use, not stated audience. Age gates adopted to comply do not take a service out of scope. Indicators include content of interest to minors, attractive design, advertising to them, similarity to covered services and evidence of actual use. [ANPD providers' guide, Oct 2026, pp. 29-41, 68](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file)
- [GUIDANCE] Presumed likely-access categories include social networks, app stores, games and "sistemas capazes de geração de conteúdo e interação com usuários a partir de instruções em linguagem natural". The presumption is rebuttable with reasons. [ANPD providers' guide, Oct 2026, pp. 30-31, 69](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file)
- [SETTLED] For covered generative systems the decree requires synthetic-nature transparency, prevention of behavioural manipulation, algorithmic risk assessment and safeguards (art. 11). [Decreto 12.880, 18 Mar 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12880-18-marco-2026-798813-publicacaooriginal-178481-pe.html)

**Obligations if in scope**

- [SETTLED] Most protective privacy by default (art. 7), age-appropriate experiences (art. 10), technical measures to receive age signals and own measures against inappropriate access (art. 14), risk information and, in some cases, an impact report (art. 16), parental supervision (art. 17), accounts "de até 16 (dezesseis) anos" linked to a guardian (art. 24), violation reporting (art. 28), and a legal representative in Brazil (art. 40). [Lei 15.211](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)
- [SETTLED] Arts. 6, 17-20, 27-29, 31, 32 and 40 are modulated by functionality, control over content, user numbers and size (art. 39). Art. 34, §2 requires proportional treatment by nature, risk and model. Semi-annual reports apply only above one million child and adolescent users (art. 31). [Lei 15.211](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)
- [SETTLED] Covered providers must avoid excessive notifications and similar compulsive-use mechanisms (art. 9), offer a free reporting mechanism (art. 41) and perform a safety and health impact assessment with a public summary (art. 47). [Decreto 12.880](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12880-18-marco-2026-798813-publicacaooriginal-178481-pe.html)
- [SETTLED] Fines reach 10% of Brazilian group revenue or, without revenue, R$10-1,000 per registered user, up to R$50 million per infraction. Courts may suspend or prohibit the activity (art. 35). [Lei 15.211](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)

**Age assurance**

- [SETTLED] Art. 9 requires "mecanismos confiáveis de verificação de idade a cada acesso [...] vedada a autodeclaração" for content, products or services "impróprio, inadequado ou proibido" for under-18s. §2 defines improper or inadequate as pornographic or "quaisquer outros vedados pela legislação vigente". [Lei 15.211](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)
- [SETTLED] The decree separates improper or inadequate (risk-based) from prohibited ("expressamente vedado [...] por determinação legal específica") (art. 2). It requires verification for prohibited items (art. 15). The list is weapons, alcohol, tobacco, dependence-causing products, fireworks, gambling, loot boxes, pornography, escort services, sexual-dating services, and anything else prohibited by law. Agreements and loans are not listed. [Decreto 12.880](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12880-18-marco-2026-798813-publicacaooriginal-178481-pe.html)
- [SETTLED] Providers of improper, inadequate or prohibited offerings within scope must receive store signals. Those reachable by browser "deverão aferir a idade" and may use third-party signals (art. 26, §2). Age data is single-purpose and document images cannot be retained (art. 24, III and §3). Users can contest results (art. 27). [Decreto 12.880](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12880-18-marco-2026-798813-publicacaooriginal-178481-pe.html)
- [GUIDANCE, new on 9 Dec 2026] Three tiers: prohibited is high risk and needs reliable verification; improper or inadequate is generally moderate and may need assurance; "os demais casos podem ser considerados como de baixo risco, situação em que não há necessidade de proceder à aferição etária dos usuários" (p. 43). Self-declaration appears as the low-risk method in Figure 10. [ANPD age-assurance guide, 9 Dec 2026](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-mecanismos-de-afericao-de-idade.pdf/@@display-file/file)
- [GUIDANCE] "É possível que os fornecedores optem por não receber o sinal de idade" in some contexts, and in lower-risk or smaller-provider cases the signal alone may suffice (p. 28). Where signals conflict, the younger age prevails (p. 29). The account-linking duty is read as ending on the 16th birthday (p. 19). [ANPD age-assurance guide](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-mecanismos-de-afericao-de-idade.pdf/@@display-file/file)
- [GUIDANCE] Adaptation runs to **17 Mar 2027**, and enforcement of age-assurance solutions starts **18 Mar 2027**. Existing monitoring continues. This does not postpone the law. [ANPD news, 9 Dec 2026](https://www.gov.br/anpd/pt-br/assuntos/noticias/anpd-publica-guia-sobre-mecanismos-de-afericao-de-idade-e-estende-prazo-para-plataformas-se-adaptarem-a-implantacao-dessas-solucoes); [ANPD timeline, modified 14 Dec 2026](https://www.gov.br/anpd/pt-br/assuntos/eca-digital)

**App-store signals**

- [SETTLED] Stores and operating systems must assess age, provide a signal by API and obtain parental consent for minors' downloads, with no presumed authorization (art. 12). [Lei 15.211](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html)
- [GUIDANCE] The signal excludes exact birth date and identity, and "não é necessário solicitar o consentimento dos usuários para a emissão e envio" (pp. 24-25). [ANPD age-assurance guide](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-mecanismos-de-afericao-de-idade.pdf/@@display-file/file)
- [PLATFORM RULE] Since 24 Feb 2026 Apple blocks 18+ app downloads in Brazil until it confirms adulthood. It offers a Declared Age Range API, described in that announcement as beta and consent-based, and says developers may have independent duties. [Apple Developer, Feb 2026](https://developer.apple.com/news/?id=f5zj08ey)
- [PLATFORM RULE] Google's Play Age Signals API is described as beta, works only for apps updated by Play, and may not be used for advertising, analytics or profiling. [Google overview, retrieved 16 Dec 2026](https://developer.android.com/google/play/age-signals/overview). Version 0.0.6 (Nov 2026) can report whether "MANDATORY_SHARING" applies to the user. [Release notes](https://developer.android.com/google/play/age-signals/release-notes)

**Capacity and minors' data**

- [SETTLED] Under 16 is absolutely incapable (art. 3) and the act is null (art. 166, I). Ages 16-17 are relatively incapable (art. 4, I) and the act is voidable (art. 171, I). A 16-17-year-old cannot rely on age if they "dolosamente a ocultou quando inquirido pela outra parte, ou se, no ato de obrigar-se, declarou-se maior" (art. 180). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] "O mútuo feito a pessoa menor, sem prévia autorização daquele sob cuja guarda estiver, não pode ser reavido nem do mutuário, nem de seus fiadores" (art. 588), subject to the art. 589 exceptions. Payments to an incapable person may be unrecoverable (art. 181). [Código Civil](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] Processing minors' data must serve their best interest, and children's data has specific parental-consent rules (art. 14). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)

### Inferences

Likely-access test applied to this product:

| Criterion | V1 without AI, discovery or social features | What would change it |
|---|---|---|
| Probability and attractiveness | Low | Shared-expense marketing to students, playful design, evidence of teen use |
| Ease of access | **High** (free link, no install, OTP only) | Cannot be argued away with a checkbox |
| Significant risk | Moderate to arguable (contracts, debts, financial data), but closed and bilateral | Chat, search for people, public profiles, AI, aggressive reminders |
| Overall | Credibly out of scope, because all three are needed | Generative AI creates a presumption |

- [INFERENCE] Recommended for V1:
  - 18+ terms;
  - a neutral "Declaro ter 18 anos ou mais" for both sides at acceptance, stored as a boolean, timestamp and text version (no birth date), which also supports CC 180 for 16-17-year-olds;
  - no document or biometric checks;
  - a written likely-access memo before beta;
  - a report-a-minor route with suspension and deletion;
  - an age-signal adapter seam, without integrating by default;
  - review after any evidence of minors' use.
- [INFERENCE] A self-declaration does not cure nullity for under-16s and does not exclude ECA Digital.
- [CONTESTED] A literal reading of art. 9, §1 could demand non-declaratory verification for anything "inadequate" for minors. The decree and 9 Dec guide are more proportionate. An 18+ store rating or a claim that the service is unsuitable for minors could itself invite the stricter reading. Choose the store rating with counsel and describe 18+ as a capacity condition.
- [INFERENCE] Keep AI drafting off until it has its own ECA, LGPD and transfer assessment. "AI is only a proposal" does not avoid the presumption.

### Gaps
- The Board act formalizing the 17 Mar 2027 date was not retrieved. The date comes from ANPD news.
- Google's regional applicability for Brazil and the exact Apple value returned for Brazilian adults were not confirmed. Both APIs need device testing.
- No ANPD example addresses agreement ledgers, invoicing or personal-finance tools.

## 6. Marco Civil, the STF art. 19 ruling and other 2026 changes: what matters?

### Takeaway
Two 2026 changes affect the build. Access logs must include the source port where needed for identification, and every application provider now has representative, notice-channel and terms duties under Decreto 12.975. The AI bill is **not law** as of today. The tax reform matters only if the product starts to look like an intermediary platform.

### Cited Findings

**Logs**

- [SETTLED] Art. 15: "O provedor de aplicações de internet constituído na forma de pessoa jurídica e que exerça essa atividade de forma organizada, profissionalmente e com fins econômicos deverá manter os respectivos registros de acesso a aplicações de internet, sob sigilo, em ambiente controlado e de segurança, pelo prazo de 6 (seis) meses". Authorities may request longer preservation, but disclosure needs a court order (§§2-3). An access record is date and time of use from a given IP (art. 5, VIII). [Marco Civil, 23 Apr 2014](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html)
- [SETTLED, new] Art. 15-A: IP retention "abrangerá a porta lógica de origem associada sempre que necessário para a identificação inequívoca do terminal de origem ou do próximo enlace de rede", without prior request. The decree was published 21 May 2026 and took effect 60 days later. [Decreto 12.975, 20 May 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html)
- [SETTLED] Log security requires strict access, authentication (for example two-factor), an inventory of every staff access with time, duration, person and file, and encryption or equivalent (art. 13). A provider that does not collect cadastral data tells the requesting authority so and need not supply it (art. 11, §1). [Decreto 8.771, 11 May 2016](https://www2.camara.leg.br/legin/fed/decret/2016/decreto-8771-11-maio-2016-783094-normaatualizada-pe.html)
- [SETTLED] Brazilian law applies when any processing act occurs in Brazil or a foreign company offers service to the Brazilian public (art. 11). Private-communication content needs a court order (art. 10, §2). [Marco Civil](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html)

**Art. 19**

- [CASE LAW, UNVERIFIED in primary text: InternetLab summary] In June 2025 the STF partly invalidated art. 19 (Temas 987 and 533), effective prospectively from publication of the minutes on 5 Aug 2025. On 17 Jun 2026 it partly granted clarification motions. The revised thesis generally applies notice-based liability for crimes and unlawful acts with a reasonable-doubt defence, presumes fault for paid ads and artificial distribution, and **keeps art. 19 (court order first) for honour offences, email, closed meetings, private interpersonal messaging and, residually, providers that do not interfere in the communicative and informational flow**. Systemic-care duties received 60 days from publication of the minutes. [InternetLab analysis, 2026](https://internetlab.org.br/pt/noticias/como-ficou-a-responsabilidade-de-intermediarios-apos-os-embargos-e-o-decreto-no-12-975-2026/)
- [SETTLED] The unamended statutory text still says liability arises only "após ordem judicial específica" (art. 19) and must now be read with the STF thesis. [Marco Civil](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html)
- [SETTLED, new] Decreto 12.975 requires providers to:
  - "constituir e manter sede e representante legal no País", the representative being a legal entity with published contact (art. 16-A, I and sole paragraph);
  - offer a "canal de denúncia permanente e de fácil acesso" (art. 16-A, II);
  - acknowledge notices and give reasons (art. 16-E);
  - remove notified criminal content other than honour offences, unless there is reasonable doubt (art. 16-G);
  - publish terms covering notices, due process and annual transparency reports (art. 20-A).

  Its exemptions from arts. 16-B to 16-J are narrow (email, interpersonal messaging, restricted audiovisual meetings) and **do not repeat the STF's residual non-interference category**. The ANPD may create lighter rules for small providers (art. 16-P). [Decreto 12.975](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html)

**Other 2026 developments**

- [SETTLED, status] **AI bill PL 2338/2023 is pending.** The Câmara plenary failed to reach it on 14 and 15 Dec 2026, and an urgency request was filed at 19:52 on 15 Dec. This was the latest entry when the record was re-read at the end of this research on 16 Dec 2026. [Câmara status, 15 Dec 2026](https://dadosabertos.camara.leg.br/api/v2/proposicoes/2487262); [procedural history](https://dadosabertos.camara.leg.br/api/v2/proposicoes/2487262/tramitacoes)
- [SETTLED] Automated-decision review already exists, expressly including consumption and credit profiles (art. 20). [LGPD](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html)
- [SETTLED, status] The digital-markets bill PL 4675/2025 passed the Câmara and was sent to the Senate on 9 Dec 2026. It targets systemically relevant firms and is irrelevant at this scale. [Câmara status, 9 Dec 2026](https://dadosabertos.camara.leg.br/api/v2/proposicoes/2562481)
- [SETTLED, status] Civil Code reform PL 4/2025 is pending in the Senate. On 14 Dec 2026 it was forwarded "para providências relativas ao final de legislatura". [Senate process record, updated 15 Dec 2026](https://legis.senado.leg.br/dadosabertos/processo/8786015)
- [SETTLED] The Civil Code changed as recently as 9 Dec 2026 (Lei 15.579), but that change adds a limitation period for reparation to child victims of sexual crimes and does not affect this product's contract rules. [Código Civil, art. 206, §6](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)
- [SETTLED] Tax reform, art. 22, §1: a digital platform both "atua como intermediária entre fornecedores e adquirentes" **and** controls one or more of "cobrança; [...] pagamento; [...] definição dos termos e condições; ou [...] entrega". Platforms report operations and identify suppliers (§5) and can be jointly liable (as amended by LC 227 of 13 Jan 2026). A nanoempreendedor (an individual below half the MEI revenue limit, outside MEI) is not an IBS/CBS contributor (art. 26, IV). [LC 214, 16 Jan 2025, amended 2026](https://www2.camara.leg.br/legin/fed/leicom/2025/leicomplementar-214-16-janeiro-2025-796905-normaatualizada-pl.html)
- [SETTLED] "É obrigatória a acessibilidade nos sítios da internet mantidos por empresas com sede ou representação comercial no País", following international best practice, with a highlighted symbol (art. 63). [LBI, 6 Jul 2015](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13146-6-julho-2015-781174-normaatualizada-pl.html)

### Inferences
- [INFERENCE] Capture client IP **and source port** at the TLS edge and propagate them through load balancer and CDN. Whether a candidate provider exposes the port is UNVERIFIED and should be an infrastructure selection criterion. Keep application logs at six months, separate from acceptance evidence, which should hold only the minimum network data justified for proof.
- [INFERENCE] A private ledger with no distribution or recommendation has a good argument for the STF residual exception, and structured records resemble private communications. The decree's narrower list leaves uncertainty, so build the channel and procedure anyway.
- [INFERENCE] Moderation collides with immutability. A notified unlawful term, abusive attachment or doxxing needs an auditable "content unavailable" state that blocks display without rewriting history or falsifying what was accepted.
- [INFERENCE] For tax, avoid matching, checkout, payment initiation, success fees, acting as collector and mandatory commercial terms. Optional templates are probably not "definição dos termos e condições", and the intermediary element should be missing, but "cobrança" reminders are the grey edge.

### Gaps
- The STF acórdão on the clarification motions was not read, as the STF news site refused access. Publication of the minutes and the exact residual wording should be checked.
- UNVERIFIED: whether any legislative-decree proposal to suspend Decreto 12.975 is pending. The [Câmara consolidation of Decreto 8.771](https://www2.camara.leg.br/legin/fed/decret/2016/decreto-8771-11-maio-2016-783094-normaatualizada-pe.html), re-read on 16 Dec 2026, includes art. 15-A and showed no suspension note.
- The 2027 fiscal-document duties of individual service providers were not verified.

## 7. What are the product and data-model requirements, and what does each block?

### Takeaway
None of the findings requires abandoning the product or collecting CPF from everyone. A small set of schema decisions must precede development: proposal semantics, acceptance evidence, erasable content under append-only events, exclusion of interest, and log capture. Most legal documents and operations must exist before real-user beta, because these laws have no beta exemption.

### Cited Findings

**Blocks** means the earliest stage that should not proceed without it. "Development" means the schema or architecture of the affected feature. "Beta" means any test with real people's data. "Public launch" means general availability. "Feature" means only before that optional feature. **Confidence** is in the legal premise. The product response is always this researcher's inference.

| # | Requirement | Source | Confidence | Product and data-model impact | Blocks |
|---|---|---|---|---|---|
| 1 | Explicit offer, expiry, withdrawal and counter-offer semantics | [CC 427-434, 2002](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html) | High | `proposal_expires_at`, `withdrawn_at`, `supersedes_version_id`, binding-moment text. Link revocation is a separate event. No silent acceptance | **Development** |
| 2 | Attributable acceptance of an exact, intact version | [CPC 411, 428, 429, 2015](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html); [REsp 2.150.278, 2024](https://processo.stj.jus.br/SCON/GetInteiroTeorDoAcordao?dt=&num_registro=202402128921) | High | Version ID, canonical terms, rendered-template version, keyed hash, server time, affirmative text, channel snapshot, who supplied it, challenge ID and result (never the OTP), session reference | **Development** |
| 3 | Parties admit the proof method | [MP 2.200-2, art. 10 §2, 2001](https://www2.camara.leg.br/legin/fed/medpro/2001/medidaprovisoria-2200-2-24-agosto-2001-391394-normaatualizada-pe.html) | High | `method_clause_version`, accepted separately by each participant. Identical copy to both | **Development** |
| 4 | No claim of signature, identity or executive title | [CPC 784 III and §4, 2023 wording](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html) | Medium (application untested) | Copy, export footer, marketing. `verification_level` means channel control only | Beta |
| 5 | Capacity: adults only | [CC 3, 4, 180, 588, 2002](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html) | High | 18+ attestation per participant with text version. No birth date. Minor-report workflow | **Development** |
| 6 | No interest, penalty or accrual in general agreements | [Decreto 22.626, 1933](https://www2.camara.leg.br/legin/fed/decret/1930-1939/decreto-22626-7-abril-1933-503405-normaatualizada-pe.html); [Lei 1.521, 1951](https://www2.camara.leg.br/legin/fed/lei/1950-1959/lei-1521-26-dezembro-1951-362018-normaatualizada-pl.html) | High that risk exists; contested ceiling | Fixed amounts only. No rate fields, calculators or automatic increases. Terms forbid usury | **Development** |
| 7 | No loan category | Owner scope, 16 Dec 2026; loan rules still apply by substance ([CC 586, 592, 2002](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html)) | High | No loan template, roles or marketing. Optional due date. Make no claim that an undated debt never expires | **Development** |
| 8 | Payment claim differs from quittance and debt acknowledgement | [CC 202 VI, 320, 2002](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html) | High | Separate `payment_reported`, `creditor_confirmed`, `disputed` and `balance_acknowledged` events, with effect disclosed | **Development** |
| 9 | Stay outside financial intermediation | [CMN 5.050, arts. 16-17, 2022](https://www.bcb.gov.br/api/conteudo/app/normativos/exibenormativo?p1=RESOLU%C3%87%C3%83O%20CMN&p2=5050); [Lei 4.595, art. 17, 1964](https://www.planalto.gov.br/ccivil_03/leis/l4595.htm) | Medium | No funds, matching, scoring, pricing, guarantee or success fee. Counsel sign-off | Public launch; any money feature |
| 10 | Consumer quote rules apply by fact | [CDC 39, 40, 1990](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html) | High | Optional breakdown, dates and expiry in the general form, with a notice. No user split | Professional tools |
| 11 | Withdrawal and copy | [CDC 49, 1990](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html); [Decreto 7.962, 2013](https://www2.camara.leg.br/legin/fed/decret/2013/decreto-7962-15-marco-2013-775557-publicacaooriginal-139266-pe.html) | High rule; contested edge cases | Notice event for any participant, receipt, downloadable copy, no eligibility ruling | Beta |
| 12 | No abusive collection | [CDC 42, 71, 1990](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html); [CP 147-A, 2021](https://www2.camara.leg.br/legin/fed/declei/1940-1949/decreto-lei-2848-7-dezembro-1940-412868-normaatualizada-pe.html) | High | Template-only, participant-only, caps, quiet hours, mute, dispute suppression | Reminder feature in beta |
| 13 | CPF/CNPJ and address on consumer collection documents | [CDC 42-A, 2009](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html); [Decreto 7.962 art. 2, 2013](https://www2.camara.leg.br/legin/fed/decret/2013/decreto-7962-15-marco-2013-775557-publicacaooriginal-139266-pe.html) | High rule; medium applicability | **Conflict with no-CPF.** No demand documents, or owner-approved optional fields on generated documents | Reminder beta; documentation and professional tools |
| 14 | Legal-basis map, processing record, balancing test | [LGPD 7, 10, 37, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | High | Purpose and retention class per field. Documents maintained | Beta |
| 15 | Invitee notice and minimal pre-response data | [LGPD 6, 9, 10, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | High | First-screen notice, wrong-person and object action, OTP before full terms, short TTL | **Development** (flow); beta |
| 16 | Deletion compatible with append-only history | [LGPD 16, 18, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html); [MCI 7 X, 2014](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html) | High rights; contested shared records | PII-free event skeleton, erasable encrypted payloads, per-participant visibility, retention class, legal hold, tombstones | **Development** |
| 17 | Security by design | [LGPD 46, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | High | Per-object authorization, encryption, admin audit, redacted logs | **Development** |
| 18 | Rights handling | [LGPD 18-19, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | High | Export, correction without rewriting versions, request log, 15-day complete access | Beta manually; public launch productized |
| 19 | International-transfer mechanism | [Res. ANPD 19, 2024](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/resolucao-cd-anpd-no-19-de-23-de-agosto-de-2024) | High | Vendor inventory, unaltered clauses or EU adequacy, notice | Beta |
| 20 | Incident response | [Res. ANPD 15, 2024](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/documentos/rcis___anonimizado_final_ocultado_2_parte3.pdf/@@display-file/file) | High | Three-business-day runbook, five-year incident register | Beta |
| 21 | DPO or justified exemption | [LGPD 41, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html); [Res. ANPD 2, 2022](https://www.gov.br/anpd/pt-br/acesso-a-informacao/institucional/atos-normativos/regulamentacoes_anpd/resolucao-cd-anpd-no-2-de-27-de-janeiro-de-2022) | High rule; medium exemption | Channel at beta. Named DPO recommended | Public launch (channel: beta) |
| 22 | ECA scope assessment | [Lei 15.211 art. 1, 2025](https://www2.camara.leg.br/legin/fed/lei/2025/lei-15211-17-setembro-2025-797997-normaatualizada-pl.html); [ANPD guide, Oct 2026](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file) | Medium | Written memo, adult positioning, no child-attractive design, signal adapter if conclusion changes | Beta |
| 23 | Age-assurance readiness by 17 Mar 2027 if in scope | [ANPD, 9 Dec 2026](https://www.gov.br/anpd/pt-br/assuntos/noticias/anpd-publica-guia-sobre-mecanismos-de-afericao-de-idade-e-estende-prazo-para-plataformas-se-adaptarem-a-implantacao-dessas-solucoes) | Medium | Risk tier, proportionate method, contest route, single-purpose age attribute | Public launch |
| 24 | AI triggers likely-access presumption | [Decreto 12.880 art. 11, 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12880-18-marco-2026-798813-publicacaooriginal-178481-pe.html); [ANPD guide, Oct 2026](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file) | High for guidance | Feature off. Separate assessment, disclosure, safeguards | AI feature only |
| 25 | Six-month logs with source port | [MCI 15, 2014](https://www2.camara.leg.br/legin/fed/lei/2014/lei-12965-23-abril-2014-778630-normaatualizada-pl.html); [Decreto 12.975 art. 15-A, 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) | High | Separate store of time, IP, port, account reference. Staff-access inventory, auto-expiry, hold | Development (edge choice); beta |
| 26 | Representative, notice channel, terms | [Decreto 12.975 arts. 16-A, 20-A, 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) | High text; medium reach | Brazilian entity, published contact, abuse form, reasons and appeal, annual report | Public launch (basic channel: beta) |
| 27 | Ability to make content unavailable | [Decreto 12.975 art. 16-G, 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) | High text; contested reach | `restriction` event and display state independent of version immutability | **Development** |
| 28 | Web accessibility | [LBI 63, 2015](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13146-6-julho-2015-781174-normaatualizada-pl.html) | High | Accessible invitation and acceptance, symbol, screen-reader tests | Public launch (design earlier) |
| 29 | Avoid tax-platform status | [LC 214 art. 22, 2025/26](https://www2.camara.leg.br/legin/fed/leicom/2025/leicomplementar-214-16-janeiro-2025-796905-normaatualizada-pl.html) | Medium | No intermediation, checkout or recovery fee | Monetization or money features |
| 30 | No public debtor data or scores | [CDC 42, 43, 1990](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html); [LGPD 6, 20, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | High | No public pages, indexing, cross-agreement reliability metrics | **Development** |
| 31 | No public score or negative history | [CC 17, 2002](https://www2.camara.leg.br/legin/fed/lei/2002/lei-10406-10-janeiro-2002-432893-normaatualizada-pl.html); [CP 139, 1940](https://www2.camara.leg.br/legin/fed/declei/1940-1949/decreto-lei-2848-7-dezembro-1940-412868-normaatualizada-pe.html); [LGPD 6, 7, 21, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | High | No aggregate on people, lookup, badge or exposure of disputes | **Development** |
| 32 | Do not become a consumer or credit database | [CDC 43, 1990](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html); [Lei 12.414, 2011](https://www.planalto.gov.br/ccivil_03/_ato2011-2014/2011/lei/l12414.htm) | Medium | No cross-agreement payment metrics, third-party checks or data sale | **Development** |
| 33 | Any reputation record is design (d) only | [LGPD 8, 18, 20, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | Medium | Separate opt-in, derived and deletable store, revocable share grant, impact report, owner and counsel approval | Reputation feature only |
| 34 | Decline without penalty | [LGPD 21, 2018](https://www2.camara.leg.br/legin/fed/lei/2018/lei-13709-14-agosto-2018-787077-normaatualizada-pl.html) | Medium | Optional private reason, no counter or signal | **Development** (MVP) |
| 35 | Block and report | [Decreto 12.975 arts. 16-A, 16-E, 2026](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html) | High text; medium reach | Block relation, report with status, reason and appeal, restriction event, neutral route for legal notices, no effect on accepted versions | **Development** (MVP); beta |
| 36 | The app's own subscriptions | [CDC 49, 1990](https://www2.camara.leg.br/legin/fed/lei/1990/lei-8078-11-setembro-1990-365086-normaatualizada-pl.html); [Decreto 7.962, 2013](https://www2.camara.leg.br/legin/fed/decret/2013/decreto-7962-15-marco-2013-775557-publicacaooriginal-139266-pe.html) | High | Clear renewal, cancellation, withdrawal and refund. Free invitee acceptance and data access | Monetization |

### Inferences

Minimum data model implied by the table:

| Entity | Keep | Deliberately omit |
|---|---|---|
| Participant | Opaque ID, declared name, verified channel, who supplied it, adult attestation | CPF by default, birth date, document, selfie, location |
| AgreementVersion | Canonical payload reference, template version, keyed digest, predecessor, expiry, retention class | Mutable terms |
| Acceptance | Participant, version, method-clause version, affirmative text, server time, channel-control result, minimal session reference | OTP value, "identity verified" |
| Event | Opaque actor and object IDs, type, time, digest | Names, phone, amounts, free text |
| Obligation (one general type) | Description, responsible participant, optional fixed BRL amount and date, optional breakdown | Loan or professional category, interest, penalty, index, accrual, eligibility ruling |
| Block | Blocker, blocked, time | Public visibility, effect on accepted terms |
| Report | Reporter, object, category, status, reason, appeal, retention | Disclosure as reputation, automatic guilt |
| Reputation | Nothing in MVP. If approved later: opt-in, derived record and share grants in a separate deletable store | Score, negatives, payment data, block or report inputs |
| Payment | Reporter, amount, date, private evidence, confirmation or dispute | Pix key, bank credentials, initiation |
| Reminder | Template, schedule, recipient participant, mute and suppression state | Free text, third-party recipient |
| RetentionControl | Class, trigger, expiry, hold reason and expiry, deletion or restriction events | Indefinite default |
| AccessLog (separate) | UTC time, IP, source port, minimal account reference | Agreement text, tokens, full invite URL |

Where current project decisions need the owner's attention:

1. **No CPF versus CDC 42-A.** Keep no-CPF generally and decide whether generated collection documents may carry optional supplier details, without an account split.
2. **Revocable link versus binding proposal.** Revocation alone does not define contractual withdrawal.
3. **Append-only history versus deletion and takedown.** Application-level immutability must allow payload erasure and display restriction.
4. **View without account versus confidentiality.** OTP before full terms can preserve no-account and no-install.
5. **AI later versus ECA Digital.** The feature can change the regulatory perimeter of the whole service.
6. **Port logging.** The existing documentation's six-month note predates or omits the May 2026 port rule.
7. **Multiple participants.** Every affected person must accept.
8. **Reputation versus the no-score rule.** Only question 0's design (d) can fit, and it needs an explicit owner decision.
9. **Block versus legal notices.** The project documents updated on 16 Dec 2026 already reflect the new scope and say a block stops all invitations and notifications from that person. Keep that for nudges and messages, but decide how a cancellation or withdrawal notice on an existing agreement still reaches the other party, for example as a passive entry in the record.

### Gaps
- The blocking stages are risk judgments, not statutory gates.
- Employment misclassification, sector-regulated services (health, construction, legal), agreements involving real estate or domestic violence, tax on loans and trademark were outside this research.

## 8. What should be put to Brazilian counsel?

### Takeaway
Seek an opinion on questions 23-26 before any reputation signal is designed. Seek a short opinion on questions 1-7 and 27 before the schema is frozen and 8-15 before real-user beta. The rest can wait for public launch or the relevant feature.

### Cited Findings
- The open points behind these questions are, principally, the undefined "provedor de assinatura" in [CPC 784 §4, 2023](https://www2.camara.leg.br/legin/fed/lei/2015/lei-13105-16-marco-2015-780273-normaatualizada-pl.html), the variable usury ceiling discussed in [Migalhas, 5 Oct 2026](https://www.migalhas.com.br/depeso/465275/taxa-legal-de-juros-teto-variavel-taxa-zero-e-autonomia-privada), the non-binding self-assessment in the [ANPD providers' guide, Oct 2026](https://www.gov.br/anpd/pt-br/centrais-de-conteudo/materiais-educativos-e-publicacoes/guia-fornecedores-de-produtos-ou-servicos-de-tecnologia-da-informacao.pdf/@@display-file/file), and the gap between the [STF thesis of 17 Jun 2026](https://internetlab.org.br/pt/noticias/como-ficou-a-responsabilidade-de-intermediarios-apos-os-embargos-e-o-decreto-no-12-975-2026/) and [Decreto 12.975's exemptions](https://www2.camara.leg.br/legin/fed/decret/2026/decreto-12975-20-maio-2026-799136-publicacaooriginal-179396-pe.html).

### Inferences

**Before the schema is frozen**

1. At what moment should the agreement bind, and what wording makes a sent invitation withdrawable under CC 427-428?
2. Is the proposed OTP, snapshot and method-clause package adequate prova escrita for a monitória in the target states? What single addition most improves it without CPF?
3. Could the operator be a "provedor de assinatura" despite disclaiming that role? Does that create benefit, duty or liability?
4. Which retention periods and bases justify keeping a counterparty's copy after deletion, given LGPD 16 and Marco Civil 7, X? Does per-record key destruction suffice as elimination?
5. With no loan category, is excluding rate fields and calculators enough if users write a loan or interest in free text? Is there any duty to block, warn or suspend, given usury "intermediário" and "mediador" liability?
6. Which events amount to acknowledgement (CC 202, VI) or quittance (CC 320), and how should each be worded?
7. What acceptance is required for more than two participants, and is liability several or joint by default in each template?

**Before beta**

8. Are neutral automatic reminders "cobrança" or "documentos de cobrança" under CDC 42-A? Is the platform then a collection agent?
9. Without a personal/professional split, what notices suffice, and when does CDC 49 apply to services negotiated in person or on chat and confirmed in the app, and what happens after an authorized early start?
10. Is the platform controller, joint controller or processor for each flow? Approve the balancing test for invitee data.
11. Does the service lose small-agent treatment because of elderly users and financial data?
12. Confirm the likely-access conclusion, the store age rating, whether self-declaration is enough, and whether the art. 9, §1 literal reading is a material risk.
13. How should under-16 and 16-17-year-old accounts and already-accepted agreements be handled when discovered?
14. What exactly must the six-month log contain, and may any IP and port be copied into longer-lived acceptance evidence?
15. Which vendor flows are international transfers, and are the standard clauses properly executed for each?

**Before public launch or the feature**

16. Does the STF residual exception cover a private ledger notwithstanding Decreto 12.975? Which duties apply to a small provider, including representative and annual report?
17. Give a written opinion that the business and pricing model is outside Lei 4.595, Lei 7.492 and the SEP regime, and list the features that would change it.
18. Could templates and reminders make the operator a digital platform under LC 214, art. 22?
19. Approve public copy: "registro", "aceite", "comprovante", and prohibited claims such as "validade jurídica garantida", "assinatura", "título executivo" and "identidade verificada".
20. Which state or municipal collection and consumer rules apply in launch markets?
21. For AI drafting: is the ECA presumption rebuttable here, what impact assessments are needed, and what changes if PL 2338 passes?
22. What procedure applies to subpoenas, protective orders and abuse reports where the app is being used to harass a counterparty?

**Before any reputation feature, and before collecting data for one**

23. Does design (d) avoid CDC 43 public-character and Cadastro Positivo status, and which facts would reverse that?
24. May a counterparty's confirmation count toward someone else's shareable record on notice and objection, or is separate consent needed?
25. Can consent be free where counterparties pressure people to share? What restrictions on use and what impact report are required?
26. How may safety reports and account restrictions be retained and disclosed without becoming a negative list or defamation?
27. Do block and report need an exception so that withdrawal, cancellation and other legal notices still reach the blocked person?

### Gaps

**Critical gaps, all UNVERIFIED. None has been filled from memory.**

| Gap | Why it matters | Who or what closes it | Needed before |
|---|---|---|---|
| Tema 1.404 outcome, and any ruling on non-credit reputation from private agreements | Decides liability for disclosure and profiling | Counsel, STJ and ANPD records | Any reputation feature |
| Primary text of Lei 12.414 and Decreto 9.936 | Defines the credit-database perimeter | Read on Planalto | Any reputation feature |
| Post-Lei 14.905 STJ holding on the usury ceiling between individuals | Determines whether interest could ever be offered safely | Counsel, STJ case-law search | Any interest feature |
| Primary text of Lei 14.905 art. 3, Lei 4.595 arts. 17-18 and Lei 7.492 art. 16 | These were machine-extracted from official pages, not read raw | Read on Planalto | Counsel's perimeter opinion |
| STJ or state-court ruling on OTP-only acceptance and on §4 without a signature provider | Sets the real evidential and enforcement value | Counsel | Marketing claims |
| CDC 49 case law on bespoke or already-started services | Decides withdrawal handling | Counsel | Beta; professional tools |
| Whether neutral app reminders are CDC 42-A collection documents, and state or municipal hour rules | Could force CPF/CNPJ or change reminder rules | Counsel | Reminder beta |
| STF clarification judgment, its publication date and the residual exception's wording | Sets liability and moderation duties | STF judgment | Public launch |
| Any suspension or ANPD modulation of Decreto 12.975 | Sets small-provider duties | Congress and ANPD records | Public launch |
| ANPD Board act behind the 17 Mar 2027 age-assurance date | The date currently rests on ANPD news | ANPD deliberation | Public launch |
| ANPD resolutions issued in Nov-Dec 2026 | The regulation index read today may lag | Official Gazette | Beta |
| 2027 invoicing and platform-reporting start dates | Affects freelancers and any monetization | Tax counsel | Monetization |

- Research limits: the shared web-search quota was exhausted repeatedly. Five late searches were refused. Six later searches on reputation succeeded, and the other checks used direct retrieval of known pages. Some official sources (Official Gazette links, STF news, some STJ judgment links) could not be retrieved.
- Counsel should re-check the AI bill and every item above immediately before launch.
