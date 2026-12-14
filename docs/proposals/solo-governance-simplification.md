# Prospective solo governance simplification — X-03

**PROPOSED — not effective, not adopted.** OD-03 authorizes preparation of this proposal, not independent acceptance or adoption. Governance change (Feature planning; ordinary Critical policy-review gate for adoption). Baseline [main 1a9f2ae](https://github.com/herdifirdausss/mamony-go/commit/1a9f2ae2d8249815f17b06e83862d3577ee8a9e7), inspected 2026-12-14.

## Evidence and problem

- [Issue #13 reconciliation](https://github.com/herdifirdausss/mamony-go/issues/13#issuecomment-7239179316) distinguishes checked-in policy, historical adoption eligibility and mechanical enforcement. Ordinary Critical gates apply while eligibility is uncertain.
- [PR #89](https://github.com/herdifirdausss/mamony-go/pull/89): earlier owner approval c76ba43 did not transfer to revised 76ae315. Observed merge is not proof of valid adoption. Preserve the historical evidence gap.
- [PR #95 checkpoint](https://github.com/herdifirdausss/mamony-go/pull/95#issuecomment-7197835537): old pair 72a12bde/d23e7cdb did not authorize merged d10a983b/8610d26a. Preserve the gap and bounded technical evidence separately. #87 deviations remain separate.
- [Ruleset 27980365](https://github.com/herdifirdausss/mamony-go/rules/27980365) readback: active main-only, PR and conversation resolution, deletion/non-fast-forward restrictions, strict seven required checks (foundation, lint, vulnerability, tooling, postgresql, browser-contract, chromium-postgresql; integration 15368), zero required approvals. GOV-01/04 remain PARTIAL, GOV-02 unsatisfied, GOV-03 not established. No new enforcement probes or admin settings verification.
- Repeated narrative and historical bookkeeping increase review cost. Neither a green CI nor owner/agent review establishes independent acceptance.

## Options and proposed decision

A: retain ordinary Critical path until independent review is available; safest fallback but blocks affected Critical work.
B: prospectively adopt a compact bounded solo mode under the existing governance-change gate; recommended OD-03 direction. Preserve the substantive existing containment and review conditions; reduce duplicate records, not evidence.
C: blanket pre-production waiver or automatic merge; rejected because synthetic labels and CI cannot prove containment or prevent weakened tests.

## Proposed workflow after valid adoption only

| Gate | Compact record | Stop condition |
|---|---|---|
| G0–G4 | One issue/PR context pack with accepted scope/ACs, design, threat model, owner decision, allowed packages, containment and negative tests. | Unknown semantics, unaccepted scope, unknown environment or reviewer eligibility. |
| G5 | Draft candidate, disposable synthetic data/funds/credentials/providers; exact evidence and code/test review. | Missing mandatory tests, unexplained assertion removal, live access, weakened controls. |
| G6 | One final owner decision recording exact head AND target, containment, review, required checks and residual risks. Owner manually merges. | Changed head/target requires recheck and renewed authorization; unresolved synthetic blockers, unknown containment, failed checks or policy change. |
| G7 | Record actual merge and outstanding production blockers; no activation. | Hard Production Gate below. |

Routine/Feature work follows existing paths. Independent Critical acceptance may be deferred only for a duly adopted, eligible bounded synthetic scope. No standing blanket approval. Use ordinary gates if eligibility is uncertain. Historical governance gaps remain open as evidence issues; after valid prospective adoption they need not independently block an otherwise eligible new synthetic slice, but cannot waive any in-scope blocker. No retroactive approval, status promotion or issue closure. B0/B1/B2, A06–A08, RC-02–06 and #105 holds are not retired by this proposal; owning records require separate evidence/disposition.

## Hard Production Gate

Before real users/funds/data/credentials, live providers, production-capable release or activation: independent qualified human technical acceptance of exact candidate, closure of applicable security/recovery/contract blockers, verified GOV-02 independent review enforcement and GOV-03 anti-weakening controls, applicable GOV-01/04 evidence, review of deferred Critical candidates, and separate explicit owner activation approval. No AI or owner self-review substitutes for independence. Suspend solo mode on independent maintainer availability, material trust-boundary change, automation/deployment or uncertain environment. No change to CI, rulesets, tests, access or runtime authorized.

## X-02 deduplication design

Keep [development workflow](../development-workflow.md) canonical. Proposed replacement for repeated governance summaries in AGENTS.md, context-pack and PR-evidence skills, engineering/testing guidance and templates: "Apply the canonical change lifecycle, including ordinary Critical gates, bounded solo eligibility, exact-candidate owner merge and separate production acceptance. If eligibility is uncertain, stop the affected slice at the ordinary gate. Policy changes cannot authorize themselves." Preserve task-specific checklists, nine context-pack fields, all eight skills, evidence fields and anti-test-weakening instructions. Do not replace normative text until the exact replacement diff is reviewed under current policy. Keep [Active Blockers](../current-state.md#active-blockers) as navigation, not authority; preserve historical anchors.

## Acceptance and adoption plan

| ID | Required evidence | Status |
|---|---|---|
| GOV-X03-01 | Independent qualified human review of current policy, proposed exact replacement diff and historical gaps; reviewer identity/role, independence, date, head/target, findings and disposition. | NOT RUN |
| GOV-X03-02 | Owner explicitly adopts exact reviewed policy candidate under existing policy; record prospective effective date in #13. | BLOCKED pending review |
| GOV-X03-03 | Compare old/new obligations and supporting instructions; no self-authorization, no loss of containment, exact pair, test integrity or production gates. | Proposed; final diff NOT RUN |
| GOV-X03-04 | All applicable exact-candidate checks; docs/skills and links; no runtime/SQL/CI/ruleset changes. | Pending |
| GOV-X03-05 | Verify actual merged policy and record prospective scope; preserve #89/#95 historical gaps and GOV statuses. | NOT RUN |

This proposal-only PR does not edit governing instructions. A subsequent dedicated policy diff requires independent review and explicit owner adoption under the current policy. If independent review is unavailable, retain ordinary gates and continue nonblocked work. No automatic merge, policy adoption or production approval. Production readiness **NOT ACCEPTED**.
