# Research notes

**Checked:** 2026-12-16
**Purpose:** Primary-source checks supporting the proposed technology and risk boundaries. This is product/engineering research, not legal advice or a market-size report.

## Platform and runtime evidence

- **React Native / Expo:** The React Native documentation recommends using a framework for new applications and describes Expo as a production-grade React Native framework. Expo documents one TypeScript/JavaScript project running on native devices and EAS Build producing installable iOS and Android binaries. This supports a shared React Native codebase for real mobile applications, not a webview-only strategy.
  Sources: [React Native: Get Started](https://reactnative.dev/docs/environment-setup), [Expo documentation](https://docs.expo.dev/), [EAS Build introduction](https://docs.expo.dev/build/introduction/).
- **Go:** The official release history lists Go 1.27.5, released 2026-12-08, and states that each major release is supported until two newer major releases exist. Select the newest supported patch release at implementation time; do not pin this research snapshot as an evergreen version recommendation.
  Source: [Go release history](https://go.dev/doc/devel/release).
- **PostgreSQL:** The official policy says major versions receive five years of support. Select a currently supported major version that is available from the chosen managed provider, and review its patch/EOL schedule during deployment planning.
  Source: [PostgreSQL versioning policy](https://www.postgresql.org/support/versioning/).

## Brazil privacy and legal boundaries

- **LGPD security:** Brazil's LGPD requires controllers/processors to adopt technical and administrative security measures to protect personal data (including Article 46). The ANPD small-agent security guide recommends measures such as access controls and MFA, and discusses minimizing exposure and protecting data. Treat privacy/security as architecture requirements, not post-launch cleanup.
  Sources: [Lei 13.709/2018 (LGPD), Planalto](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2018/lei/l13709.htm), [ANPD security guide for small processing agents](https://www.gov.br/anpd/pt-br/documentos-e-publicacoes/guia-vf.pdf/@@download/file).
- **Electronic evidence:** MP 2.200-2/2001 Article 10 recognizes electronic documents and allows alternative methods to establish authorship and integrity where admitted by the parties or accepted by the person against whom the document is presented. This does not mean every click-through agreement is automatically valid or enforceable in every context.
  Source: [MP 2.200-2/2001, Planalto](https://www.planalto.gov.br/ccivil_03/mpv/antigas_2001/2200-2.htm).
- **Electronic execution:** The supplied product brief cites CPC Article 784, §4 for electronic executive instruments under specified conditions. Preserve this as a legal-review question, not a product guarantee; counsel should assess each agreement type, evidence/identity controls, and the current statutory text before any “enforceable” marketing.
  Source: [Lei 13.105/2015 (CPC), Planalto](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm).
- **Regulated lending:** CMN Resolution 5.050/2022 describes Sociedade de Empréstimo entre Pessoas and regulates lending/financing between people through an electronic platform. The product should remain a software recordkeeping tool at first: no lender-borrower matching, credit provision, custody, repayment guarantee, or financial intermediation. Obtain Brazilian regulatory counsel before expanding this boundary.
  Source: [Banco Central: Resolução CMN 5.050](https://www.bcb.gov.br/estabilidadefinanceira/exibenormativo?numero=5050&tipo=RESOLU%C3%87%C3%83O%20CMN).
- **Access-log retention:** Marco Civil da Internet Article 15 contains a six-month application-access-log retention rule for qualifying providers of applications with economic activity. Do not conflate access logs with full agreement audit histories; have counsel determine applicability and exact fields, security, and retention/deletion requirements for the service.
  Source: [Lei 12.965/2014 (Marco Civil), Planalto](https://www.planalto.gov.br/ccivil_03/_ato2011-2014/2014/lei/l12965.htm).

## App-store requirements

- **Apple:** Apps that support account creation must offer account deletion within the app; the review guidelines also address privacy disclosures and data retention/deletion policies.
  Source: [Apple App Review Guidelines](https://developer.apple.com/app-store/review/guidelines/).
- **Google Play:** If an app permits account creation, developers must provide an in-app deletion path and a web resource where users can request account/data deletion.
  Source: [Google Play: app-account deletion requirements](https://support.google.com/googleplay/android-developer/answer/13327111?hl=en).

Plan deletion and privacy disclosures into the product design for both mobile platforms. Shared agreement records make deletion semantics non-trivial; the product must explain what is removed, anonymized, or retained and why.

## Claims from the supplied business brief

The supplied brief includes market-size figures, competitor descriptions/pricing, launch dates, surveys, and legal/news claims. This architecture review did not independently verify those claims. Treat them as hypotheses until the team validates original sources, dates, methodology, competitor availability, and trademark status. None is needed to justify the technical baseline above.

## What this research does not decide

- Whether the working name is available as a trademark or domain.
- Whether a particular agreement is valid, enforceable, or eligible for an electronic-signature method.
- Whether the exact product workflow is outside financial regulation.
- Which cloud, OTP, messaging, AI, identity, or e-signature vendor is suitable.
- Whether a specific data location or retention schedule meets legal obligations.

These require further supplier review, customer discovery, and qualified Brazilian legal advice.
