# Local Identity browser session pilot

**Status:** Planning draft. The owner accepted the pilot scope and platform in the planning request. The design and implementation plan are proposed. This PR is the planning and review record.

**Change path:** Feature for local verification tooling. Identity owns the behavior under test. The local PostgreSQL and browser tools own fixture execution.

**Inspected baseline:** [main at `6c6fe858d0b98e2de47a012755ab83d72c0b9421`](https://github.com/herdifirdausss/mamony-go/commit/6c6fe858d0b98e2de47a012755ab83d72c0b9421).

## G0–G1 Problem and baseline

A maintainer reviewing the MVP needs to run one browser session scenario locally and determine whether it passed, failed, or could not run. GitHub Actions already provisions PostgreSQL, prepares roles and migrations, and invokes the browser tests. Locally, `make integration-local` stops its database fixture after the PostgreSQL gate. The maintainer must arrange a live fixture for the separate browser invocation. The cost in time and setup errors has not been measured. [Local PostgreSQL runner](../../tools/postgrestest/run-local.sh) · [Browser workflow](../../.github/workflows/identity-real-browser-e2e.yml)

The existing session test uses actual Chromium, real PostgreSQL and separate runtime roles, and a loopback HTTPS test mux. It checks password login, cookie and CSRF behavior, session revocation, and response loss after revoke commits. It checks durable Identity events and verifies that both application routers return `404` for the test-only session paths. [Session test](../../internal/modules/identity/internal/integration/browser/browser_session_e2e_integration_test.go) · [Browser driver](../../tools/browsercheck/real_browser_session_e2e.cjs)

The exact baseline passed the [Ubuntu PostgreSQL job](https://github.com/herdifirdausss/mamony-go/actions/runs/52088968556/job/161062941393). That job covers the database gate. The [Chromium job on draft #181](https://github.com/herdifirdausss/mamony-go/actions/runs/52755071170/job/163281467404) provides separate comparison evidence on its own test-only head. macOS ARM64 before-change browser execution is **NOT RUN**. Docker was unavailable during discovery. Before PR A starts, run the existing manual session path on macOS ARM64 and capture the prerequisites, commands, outcome, and limits.

The [roadmap](../roadmap.md#simulated-pilot) tracks the Ledger gate for simulated money flows. This pilot exercises the existing synthetic session boundary and has no dependency on completing the money flows.

## G2 Product requirements

**Owner decision.** The pilot covers browser sessions on macOS ARM64. Use the existing Ubuntu CI workflows for comparison. The existing CI job covers a broader browser suite.

**Outcome.** From a clean checkout with documented prerequisites, a maintainer runs one local command and obtains an actionable result for a synthetic login, session use, and logout. The result proves whether a revoked session remains unusable when the browser loses the logout response after commit.

**Scope.** Use synthetic accounts, local disposable PostgreSQL, actual Chromium, and the existing session test. Include fixture bootstrap and verified cleanup. Public Identity activation, email verification through the browser, password change, external providers, and financial flows are outside this pilot. The existing [Identity contract](../contracts/identity.md#password-login-and-browser-sessions) supplies the relevant behavior from IAM-03, IAM-08, and IAM-11. The following criteria apply to pilot tooling and evidence. They do not amend those requirements.

| Criterion | Observable acceptance | Required evidence |
|---|---|---|
| One command and a fresh fixture | With prerequisites present, one command runs the database gate and session scenario. Two consecutive runs use independently created fixtures and leave neither container behind. | Commands, tool versions, distinct container IDs or equivalent fixture identifiers, exact test result, durations, and cleanup verification. |
| Real session behavior | Valid credentials create a usable session. Wrong credentials leave the browser without a session. The existing CSRF and cookie assertions pass. A valid logout revokes the session. When the response is dropped after commit, the remaining cookie cannot resolve a session. | Named Chromium test PASS and the existing PostgreSQL assertion of two created and two revoked session events in the fixture. Both application routers retain their session-route 404 coverage. |
| Actionable verdict | A missing prerequisite returns nonzero with `NOT RUN`. An attempted run that cannot prove the required outcome returns nonzero with `FAIL`. `PASS` requires successful bootstrap, the exact non-skipped browser test, and verified cleanup. | Cases for missing tooling, failed test, no matching test or skipped test, interruption, and cleanup failure. Verify exit status and output from the public runner entry point. |
| Synthetic confinement | The command creates its own loopback database and uses fixture roles. Caller-supplied database connection values never select the test target. The result omits DSNs, passwords, cookies, and CSRF values. | Environment-isolation test with a harmless decoy database target, listener inspection, and redaction checks on successful and failed runs using synthetic sentinels. |

## G3 Technical design and failure handling

**Proposed entry point.** Add `make identity-session-pilot` as an explicit local command. Preflight the repository Go pin, Docker availability, PostgreSQL client, compatible Node and the Playwright package and Chromium revision used by the [browser workflow](../../.github/workflows/identity-real-browser-e2e.yml). The runbook will state the versions actually verified on macOS ARM64. Tools are installed separately from the pilot execution.

**Execution.**

1. Reuse the existing disposable PostgreSQL setup, generated fixture connection values, and `make integration` bootstrap and role gate. Keep the fixture alive through the browser invocation. Keep the default `make integration-local` path covered by a regression check.
2. Run only `TestIdentityZBrowserSessionE2E` from the [browser integration package](../../internal/modules/identity/internal/integration/browser), with the existing integration and browser build tags and `-count=1`. Retain the existing scenario and assertions. Use the exact test's structured Go result plus process exit status. A package-level PASS, zero matches, or a skip cannot establish a successful run.
3. Apply bounded startup and test deadlines using existing fixture bounds where applicable. Stop the process on cancellation and handle normal clean-up paths and catchable termination signals. Clean only resources created by this run. Record cleanup outcome before publishing the final verdict. If cleanup cannot be verified, emit `FAIL` and identify the owned fixture without credentials. Forced termination or loss of the Docker daemon can prevent automatic cleanup. Document how to identify and remove only that fixture.
4. Emit the commit SHA, platform, versions, elapsed time, exact test name, verdict, and sanitized failure category. Record database and browser results as separate stages. Keep raw environment dumps and secret-bearing browser artifacts out of the report.

**Authority and threat assumptions.** The caller controls the local shell environment and can supply stale database settings. The runner owns the container and generated connection values. Identity and its restricted PostgreSQL roles own session issuance and revocation. Trust the checkout, installed tooling, Docker daemon, and disposable database admin. The pilot does not evaluate a compromised local host or production ingress. Database role separation and browser route confinement are verified in the fixture. No schema, application API, credential policy, or CI changes are proposed.

**Trade-offs.** A runbook-only flow leaves the maintainer responsible for fixture lifetime and interpretation of results. A standalone demo server requires a new runtime entry point. Reusing the existing fixture and browser harness keeps the scenario within the current test boundary. A single local run is the support scope. Record elapsed time and resource use to inform later scope decisions. The pilot makes no production load or parallel execution claim.

## G4 Milestones, PRs, and review order

| Milestone | Planned PR and dependencies | End-to-end exit evidence |
|---|---|---|
| M1 — Run the real session scenario locally | **A — Local session entry point.** Requires the manual macOS baseline and design review. Reuse fixture setup and connect the named browser test to the live fixture. Keep exact named-test verification and success-path cleanup in this first slice. | One macOS ARM64 invocation shows database gate PASS, the named Chromium test PASS with its durable checks, and fixture cleanup. The existing `make integration-local` invocation still passes. |
| M2 — Make incomplete runs visible | **B — Failure and cleanup verification.** Depends on A. Add focused tests and any necessary fixes for preflight and test reporting, environment isolation, bounded failure, and cleanup. | The same entry point fails correctly for missing tools, a failed or skipped test or zero matches, an interrupted run, and failed cleanup. A harmless decoy target receives no database connection. Two normal invocations use fresh fixtures and leave no containers. |
| M3 — Accept the operator workflow | **C — Local runbook and integrated evidence.** Depends on A and B. Document prerequisites, outcomes, and cleanup recovery. Attach a clean-checkout handoff pinned to the integrated candidate. | A maintainer follows the runbook and reproduces success and one safe `NOT RUN` case on macOS ARM64. Link applicable existing Ubuntu CI results for that candidate and describe the environment difference. |

Each implementation draft maps the listed criteria to the exact test and command, the head SHA, the outcome, and residual risk. Base branches and test evidence must be explicit for dependent PRs. Integration acceptance uses a candidate containing A, B, and C together.

## Quality gates and current evidence

| Gate | Evidence required to proceed | Current status |
|---|---|---|
| G0–G1 Intake and research | Confirm the user workflow gap against the baseline. Retain the existing exact-SHA CI link and record the manual macOS browser baseline. | Source and baseline CI inspected. Local reproduction **NOT RUN**. |
| G2 Scope and acceptance criteria | Record the owner's scope decision. Review the scenario and observable requirements before PR A. | Scope and platform accepted. Detailed criteria proposed. |
| G3 Design | Review fixture ownership, refusal paths, cleanup, and the expected production route inventory. Reclassify work that would change authorization, runtime exposure, or migration semantics. | Design proposed. |
| G4 Work plan | Confirm A, B, and C cover each criterion and that the dependencies yield one integrated candidate. | Plan proposed. |
| G5 Verification | Run targeted positive and negative checks, the actual macOS browser and PostgreSQL fixture, and `make check`. Report fixture or environment blocks explicitly. | Implementation and candidate tests **NOT RUN**. |
| G6 Candidate review | Review diff and assertions, verify required checks, and inspect exact-SHA end-to-end results and cleanup evidence. A failed applicable gate blocks acceptance. | Waiting for the integrated candidate. |
| G7 Pilot acceptance | On the authorized candidate, a maintainer repeats the documented positive and negative scenarios and records whether the verdict is sufficient to decide what happened. Record residual issues and the follow-up owner. | Waiting for candidate and maintainer acceptance. |

See the [change lifecycle](../development-workflow.md#lifecycle-and-quality-gates) and [test evidence policy](../testing.md#test-evidence-for-ai-changes). This planning record does not authorize starting A, B, or C.
