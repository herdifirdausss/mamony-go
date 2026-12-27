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

## Verification plan for issue 13

**PROPOSED addendum · 27 December 2026 · Ordinary Critical review for adoption.** This addendum covers evidence and decisions only. The [merged lifecycle](../development-workflow.md#governance-changes) remains in force. The owner decides policy and scope. A qualified independent human reviews governance and security implications. A trusted administrator owns the enforcement evidence. No reviewer acceptance, change to settings, probe, merge or activation is recorded here.

### G1 — Evidence on the current target

Reviewed [main bd28186](https://github.com/herdifirdausss/mamony-go/commit/bd28186a3cfb5db9c2deff8125457d298901444e), lifecycle blob `a5fe586213be9cd0b1e177417d4c2d5da99c75e6`. The [#13 owner record](https://github.com/herdifirdausss/mamony-go/issues/13#issuecomment-7239179316) distinguishes inclusion, adoption and mechanical enforcement. The merged [#160](https://github.com/herdifirdausss/mamony-go/pull/160) proposal is still prospective. No submitted approval was found in the review lists for #89, #95 or #160–162. A comment or lack of a visible review cannot establish what happened outside GitHub.

| Record checked | Observation at review | Remaining uncertainty |
|---|---|---|
| [Ruleset 27980365](https://github.com/herdifirdausss/mamony-go/rules/27980365), [effective main rules](https://api.github.com/repos/herdifirdausss/mamony-go/rules/branches/main) | Main-only ruleset active, no exclusions or listed bypass actors. Current reader bypass reported never. PR and resolved threads required. Non-fast-forward updates and deletion restricted. Strict, up-to-date checks from integration 15368. | Configuration readback gives no new negative enforcement result. A separate classic branch-protection lookup returned 404 while branch metadata reported protected and the rules endpoint returned active rules. |
| Review parameters and [repository](https://api.github.com/repos/herdifirdausss/mamony-go) | Zero required approvals. Stale dismissal, last-push approval and code-owner review are off. Auto-merge is disabled. | Independent human acceptance cannot be inferred from merge eligibility. A review count alone would still need a qualified reviewer and scope check. |
| [Workflow defaults](https://api.github.com/repos/herdifirdausss/mamony-go/actions/permissions/workflow) and [Actions policy](https://api.github.com/repos/herdifirdausss/mamony-go/actions/permissions) | Read-only default and Actions PR approval disabled. Actions enabled, allowed actions set to all and repository-wide SHA pinning requirement off. The five workflows declare `contents: read` and their external action references are pinned. | This closes a readback gap only. Effective permissions for each job and protection against subsequent configuration changes still require evidence. The initial query returned no events. See the later #165 observation below. |
| [Workflow files](../../.github/workflows/) | Required contexts are `foundation`, `lint`, `vulnerability`, `tooling`, `postgresql`, `browser-contract` and `chromium-postgresql`. | A green context does not show which assertions ran. Preserve required names, source, strictness and evidence of actual execution. |

**Post-merge observation.** [PR #165](https://github.com/herdifirdausss/mamony-go/pull/165) advanced main to [6c6fe85](https://github.com/herdifirdausss/mamony-go/commit/6c6fe858d0b98e2de47a012755ab83d72c0b9421). Its two parents match the previous target and the reviewed head. Only the blocker references changed. The effective rules readback was unchanged. [Rule suite 6120469523](https://api.github.com/repos/herdifirdausss/mamony-go/rulesets/rule-suites/6120469523) records a pass on this update for the PR, required checks, non-fast-forward and deletion rules. This supplies a positive example for GOV-04. There was no rejection test, and this record cannot establish independent review or protection against weakened assertions.

GitHub documents [active rule lookup](https://docs.github.com/en/rest/repos/rules#get-rules-for-a-branch), [review controls](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets) and [workflow permission fields](https://docs.github.com/en/rest/actions/permissions#get-default-workflow-permissions-for-a-repository). The repository readback above is a dated observation. A trusted administrator should verify it again on the reviewed target.

### G2 — Decision and acceptance criteria

**Recommended immediate path.** Keep ordinary Critical G3 and G6. Seek a qualified reviewer now. Prospective simplification is optional. It is not required to continue Routine work or to use the ordinary Critical process for [#105](https://github.com/herdifirdausss/mamony-go/issues/105). Do not require a human approval on every PR until a viable independent reviewer is available and the owner has separately approved the settings change. A mandatory reviewer with no eligible reviewer could block all PRs.

| Existing requirement | Status and missing evidence | Acceptance test for a separately authorized review |
|---|---|---|
| GOV-01 | PARTIAL. Preserve the [#13 historical evidence](https://github.com/herdifirdausss/mamony-go/issues/13). No new write probes. | Establish equivalence of an isolated target first. With a harmless fixture verify a compliant PR can proceed. Record refusal of direct and non-fast-forward updates, deletion, stale base, missing context and one failed context with all other conditions satisfied. Keep main-specific proof separate. |
| GOV-02 | UNSATISFIED. Current threshold is zero. | With an eligible independent human, compare a reviewed positive control with no review, author-only, automation-only, stale review and last-pusher-only cases. Require a documented human refusal for every invalid case. Verify platform rejection separately before claiming mechanical enforcement. |
| GOV-03 | PARTIAL. Independent protection of review controls is unestablished. | Require separate review of workflows, test assertions and fixtures, required-test roster, build scripts, review policy, templates and security instructions. On an isolated harmless example, show that removing a required assertion or changing its meaning blocks approval even if context names are unchanged. Verify a legitimate additive change still passes. |
| GOV-04 | PARTIAL. Effective rules and Actions defaults were readable. One successful main update observed. Independent administrative disposition and missing denial cases remain open. | Administrator records rule ID, target, settings, relevant events, date and independent review. Compare the effective rule and exact job source with intended configuration. Missing events, visibility or inconsistent evidence keep the affected claim open. |

The above tests are **NOT RUN** in this review. Use an owner-approved isolated fixture and harmless sample controls. Never disable a real required check or attempt an unapproved write against main. If an isolated equivalent is used, record every difference, clean up only the authorized test resources and keep any unproven main behavior explicit.

### How to evaluate enforcement

**Before a probe**, the trusted administrator records a dated comparison of main and the authorized isolated target. Capture ref patterns and exclusions, effective rules and enforcement mode, bypass actors, test actor permissions, merge methods, review thresholds and freshness, thread resolution, status contexts and source IDs, strictness, workflow revisions and permissions. A spare branch outside the main-only ruleset has no presumed coverage. Identify every difference and the claims it affects. If a relevant difference is unexplained, stop that comparison. A stricter experimental review rule tests only a proposed configuration.

**For each case**, record the target and head SHAs, actor role, expected decision, positive control, single changed condition, observed decision and attributable evidence. Keep two independent fields.

| Decision | Evidence that supports it | Limit |
|---|---|---|
| GitHub allowed, refused or unobserved | Administrator links the attempt, exact revision, applicable rule and response or event. Require a successful control under the same conditions. | An unrelated rejection, an unavailable action or a reviewer declining to proceed proves no rule denial. |
| Human accepted, refused or review pending | Independent reviewer identifies the governing clause, inspects the diff and executed assertions, and records a dated finding and decision. | A green job, an approval count or an administrative readback cannot establish this judgment. |

**GOV-02.** Expect an independent reviewer to reject each invalid approval case even where the current zero threshold permits progress. Record a mechanical gap if the platform permits it.

**GOV-03.** Compare a trusted baseline with both an additive fixture and a removed or weakened assertion under the same job name. Link the changed assertion to its AC and inspect the actual test results. Require the reviewer to refuse the weakened variant even if all jobs pass. Claim automated protection only with a separate observed refusal attributable to that control.

The administrator records cleanup and residual differences. Keep GOV-01/04 partial where main-specific evidence is missing.

### G3 — Design for independent review

A contributor with change access can alter policy, workflows or tests. Trust the independent reviewer to compare the diff with the governing requirements and the administrator to control repository settings. Do not give the proposed diff authority over its own approval. A compromised administrator or colluding reviewers remain outside this assurance. Keep approval records attributable and exclude credentials, private reviewer information and workflow tokens.

**Proposed reviewer eligibility test.** The owner records the reviewer’s remit and availability in #13. The reviewer confirms relevant expertise, independence from authorship and conflicts, and the scope of the engagement. Owner self-review and AI review do not qualify. A one-time external assessment covers only its recorded subject and revisions. It grants no ongoing maintainer role or solo eligibility. If a qualified independent person becomes available for continuing maintenance and review, suspend any solo exception and reassess under the [existing exit conditions](../development-workflow.md#g7--production-acceptance-and-exit-conditions). Use ordinary gates whenever availability or independence is uncertain. Reassess on a role change and before relying on any exception.

1. **Choose the review path.** The owner may retain ordinary Critical review indefinitely. To pursue prospective solo eligibility, authorize a policy-only draft separately. An independent reviewer evaluates current obligations, historical deviations and the exact replacement. If no reviewer is available, keep that route blocked.
2. **Compare obligations before any adoption.** Inspect `AGENTS.md`, the lifecycle, engineering and testing guidance, feature proposal and PR templates, context-pack and PR-evidence skills. Record old and proposed clauses side by side. Preserve the bounded scope, accepted ACs and design, negative tests, containment, independent-review limits, exact head and target, separate owner merge, test integrity, expiry and production gates. Reject changes that replace these with CI alone.
3. **Separate settings from policy.** If the owner elects mechanical enforcement, propose a dedicated administrative change after reviewer availability. Assess at least one independent approval, dismissal of stale approvals, approval of the latest reviewable push, and protection of review-critical files. Preserve existing checks and restrictions. Check reviewer independence and qualifications explicitly. Review lockout, recovery access and rollback before applying any setting. Record a pre-change export. On unexpected refusal or loss of protection, suspend affected merges and escalate to the owner for a separately approved recovery decision.
4. **Preserve historical truth.** Only contemporaneous evidence for the revised #89 candidate and [actual #95 pair](https://github.com/herdifirdausss/mamony-go/issues/13#issuecomment-7197932147) can resolve their historical gaps. Verify actual actors, scope, time, revisions and link to the merge. Without that evidence keep both gaps open. New decisions operate prospectively.

### G4–G7 — Review packet and stop conditions

**Decision requested now.** Ask a governance and Actions reviewer to accept or reject this verification method. Record the proposed reviewer classification, limits of the isolated comparison, evidence required for each refusal and remaining blind spots. A conditional decision leaves the listed conditions open. This plan contains no replacement policy diff. Its review cannot satisfy GOV-X03-01 for adoption.

**Separate adoption candidate.** If authorized later, attach a table with one row per existing obligation. Include the source path, revision and clause, exact proposed replacement or deletion, effect on enforcement, evidence and reviewer disposition. Trace each obligation in step 2 above to its surviving text. Missing coverage, unresolved weakening or a changed target stops adoption pending renewed review. Preserve the #89 and #95 gaps regardless of prospective disposition. Apply the following steps to that candidate.

| Existing step | Deliverable and stop condition |
|---|---|
| GOV-X03-01 | Record reviewer, role, independence, date, governing source hashes, full candidate and target SHAs, reviewed paths, findings and explicit acceptance or refusal. Missing independent review stops adoption. |
| GOV-X03-03 | Compare obligations, proposed changes and removed language. Flag any missing control. Resolve conflicts under existing policy. Include evidence for the negative cases above where enforcement is claimed. |
| GOV-X03-04 | Run `make docs`, `make skills`, `make check` and the seven applicable checks. Review actual tests and workflow changes, skipped cases and residual risks. Recheck any changed head or target. |
| GOV-X03-02 | Only after the above review, the owner records an explicit decision on the exact policy candidate and target, proposed effective date and scope in #13. No automatic application to earlier work or unrelated settings. |
| GOV-X03-05 | Verify the actual merge, parents, tree, effective text, post-merge checks and settings. If evidence diverges, keep ordinary review. Record the effective scope, unresolved findings and hard production gate. |

Under either path, changes to policy, security controls, required checks and access remain separately governed. Before any production-capable use, obtain independent human acceptance for the exact candidate, satisfy applicable GOV and recovery gates and obtain separate owner activation approval. No merge or release is authorized by this plan.
