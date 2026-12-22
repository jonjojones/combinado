# Reputation score: design B

**Status:** design B approved by the owner on 2026-12-16. It may be built behind a feature flag that is off by default. It has not been reviewed by counsel and must not run on real user data until it is. Evidence is from synthetic data only.

**Correction, 2026-12-16:** when B was approved, the reference code counted disputes in the per-person weight, so a dispute could move or erase a score, contrary to this document and to what the owner was told. The code is fixed, `test_invariant.py` guards it, and the numbers below come from the corrected code.

**Not the shareable history.** The proposed "Combinado Score" (D29) is a set of factual counts by context, described in [ARCHITECTURE.md, section 8](ARCHITECTURE.md#8-combinado-score-factual-history-stage-9). It is separate from this design and waits for the same legal gate.

## What it measures

The probability that a person does what they explicitly agreed to do, with uncertainty. It does not measure character, wealth, or creditworthiness.

## Pipeline

1. **Eligible events.** Only promises in a version both sides accepted, after the person opted in. Decline, counter-proposal, block, report, agreed cancellation, agreed renegotiation, and silence are never inputs.
2. **Sealed two-sided confirmation.** Each side answers before seeing the other's answer. Both say kept: positive. Both say missed: miss. Disagreement: no effect. A miss that is repaired and confirmed becomes kept.
3. **Saturation per person.** `n` outcomes with the same person weigh `2 * (1 - 0.5^n)` in total, split by their proportions.
4. **Voucher graph.** A confirmation counts only from an established account. An account becomes established after confirmed agreements with 3 distinct established accounts, starting from a founding cohort.
5. **Bayesian estimate.** With weighted kept `k` and missed `m`: `a = 3 + k`, `b = 1 + m`, `score = 100 * max(0, a/(a+b) - 0.84 * sqrt(ab / ((a+b)^2 (a+b+1))))`.
6. **Minimum evidence.** Below 3 established counterparties or 2 units of evidence the state is "em formação", never a low score.
7. **Disclosure.** The owner sees the number, its reasons, and a correction path. They may share only a positive tier by revocable link. No tier, not opted in, and not shared look identical to everyone else. No search, ranking, or way to request someone's score.

Never use promises to pay money (kept or missed), amounts, money punctuality, demographics, location, contacts, agreement text, AI inference, or subscription status.

## Designs compared

100 synthetic runs of 2,400 honest users, seeds 100-199. The maximum achievable rank correlation with this amount of data was about 0.67.

| Metric | A: disputes can count | **B: disputes never count (approved)** | C: positive facts only |
|---|---|---|---|
| Rank correlation with true reliability | 0.63 | **0.61** | 0.14 |
| Unreliable people in top-30% tier | 3.4% | **4.4%** | 12.5% |
| Percentile points lost to 5 false accusers | 45.2 | **0.0** | 0.0 |
| Mean percentile of unreliable serial disputers | 45 | **61** | 42 |

## Attacks

Measured with design B on the same runs (column `B` of `sim2.py`).

| Attack | Plain percentage: reaches top 20% | Layered: reaches top 20% |
|---|---|---|
| Two friends, 50 fakes each | 100% | 0% |
| Ring of 8 | 100% | 0% |
| 40 fake accounts | 100% | 0% |
| 60 fakes vouching for each other | 100% | 0% |
| Fake farm plus 3 real friends | 100% | 0% |
| 15 real established people paid to lie | 100% | **100%** |
| Farm vouched for by 3 real insiders | 100% | **100%** |

## Known weaknesses

- **Paid or colluding real people beat it.** Rate limits, vouching budgets, and anomaly review may raise the cost; none was tested.
- **Disputing a genuine miss hides it.** This is the price of making disputes safe. Repair credit should reduce the incentive; untested.
- **Cold start.** The vouching rule needed 10 founding accounts per community of 100. With 3 it established about 3% of users.
- **Coverage.** About 17% of simulated honest users had no score.
- **Pressure to share or to confirm** cannot be solved by the formula.
- **Synthetic world.** Parameters and results say nothing yet about real behavior.

## Legal gate

The legal research considered a private, positive-only record lawful with conditions and advised against scores, percentages, and collecting signals for a future score. B goes beyond that advice because confirmed misses affect it. Before any computation on real data, including a shadow test, it requires:

- counsel's written opinion on LGPD arts. 6, 7, 18, 20, CDC art. 43, and Cadastro Positivo;
- an impact report (RIPD), separate opt-in, explanation, correction, and human review;
- terms forbidding use for credit, employment, housing, or insurance decisions;
- the owner's approval of a shadow test.

Before it is switched on it also requires a shadow evaluation with consenting beta users, preset accuracy and fairness thresholds, and the owner's approval to switch it on.

## Reproduce

    python3 tools/scoring-simulation/test_invariant.py   # must pass: disputes never move B
    python3 tools/scoring-simulation/sim.py   # first iteration, superseded; not design B
    python3 tools/scoring-simulation/sim2.py  # attacks
    python3 tools/scoring-simulation/sim3.py  # design comparison
