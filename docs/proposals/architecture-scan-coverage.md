# X-07 PR A — Architecture scan coverage

**PROPOSED — revised by execution evidence; implementation remains blocked pending ordinary Critical design acceptance.** Owner approved planning scope on 2026-12-14. Baseline [9ab911e](https://github.com/herdifirdausss/mamony-go/commit/9ab911ee1985e42fd98a0dbe571ee1f67cadd534). No reliance on governance proposal #160.

## Baseline and gap

The complete recursive tree lists 294 Go files, 64 with integration/browser-related filename matches. Filenames are not build constraints; exhaustive content inventory is NOT RUN. Make architecture invokes archcheck, which runs go list -json ./... and checks production, internal and external test imports. Make archlint invokes pinned go-arch-lint v1.19.2 with integration,browser_e2e via GOFLAGS. Neither combined tags nor filename matching proves coverage of negated constraints. Preserve all 39 existing rule cases and both tools.

## Original proposed design (historical; revised below)

Run each checker separately for default, integration, and integration,browser_e2e configurations, retaining existing combined scan. Explicitly control effective tags (including inherited GOFLAGS and GOENV); reject conflicting tag inputs rather than silently dropping checks. Preserve other supported Go settings, document supported GOOS/GOARCH/CGO configurations, and expand matrix if inventory finds additional supported constraints. Verify actual go-arch-lint tag handling with pinned binary; do not assume it matches go list. Report configuration and nonempty package inventory; any failed subprocess, malformed JSON, empty inventory or violation must fail the target. Do not widen vendor/component allowlists, relax imports or remove existing checks. No runtime, SQL, governance, migrationlab, CI trigger or required-check name changes in PR A.

## Original acceptance evidence before implementation (historical)

| ID | Evidence | Status |
|---|---|---|
| A1 | Full checkout inventory of go:build, legacy +build and OS/architecture filename constraints; reconcile supported matrix and Go environment | NOT RUN |
| A2 | go list package and GoFiles/TestGoFiles/XTestGoFiles/IgnoredGoFiles inventories for each configuration; explain differences | NOT RUN |
| A3 | Pinned go-arch-lint actual tag behavior and nonempty scan evidence for each configuration | NOT RUN |
| A4 | Independent technical design acceptance under ordinary G3; owner scope approval already supplied | NOT ESTABLISHED |

## Original implementation acceptance (historical)

Keep default checks and all 39 rule cases. Add targeted scanner regression fixtures for default, integration-only and combined-only forbidden imports, valid fixtures, conflicting GOFLAGS, subprocess failure and empty output; no false PASS. Run make architecture, make archlint, make check and applicable CI with exact candidate; compare before/after package inventories and verify no weakened rules. Independent exact-candidate G6 review and owner manual merge required. PR B adds broader executable negative fixtures; PR C adds main push trigger separately. No test execution or implementation claimed here.

X-03 adoption remains unestablished; X-04 retirement deletion remains blocked; Issue #105 stays open. Production readiness NOT ACCEPTED.

## Evidence-driven revision (2026-12-14)

The original three-configuration design above is historical, not implementation authorization. PR #163 merged the proposal only. Evidence-only branch runs [49335885213](https://github.com/herdifirdausss/mamony-go/actions/runs/49335885213) and [49337692721](https://github.com/herdifirdausss/mamony-go/actions/runs/49337692721) both failed overall and uploaded raw artifacts. ZIP SHA-256 verified against GitHub metadata: first artifact 16781927198: 25b0ac002df338c3fe95852b5adcb5e9414c68b0859a665c4f716e8b7a945765; corrective artifact 16781953224: b2eda3ef8c17f6e5f1e80ff32aa6fd3afa3ac1a34bcbba149a3489a408383b38. Artifacts expire; links are not durable independent archives.

Go 1.27.5, linux/amd64, CGO enabled; pinned go-arch-lint v1.19.2. Tracked inventory: 294 Go files, 60 integration, four integration && browser_e2e, one integration && identity_perf, 229 without explicit constraints; no OS/architecture suffix matches. This is not proof across every Go platform.

| Configuration | Packages | Active source/test files | go list | archcheck | archlint |
|---|---:|---:|---|---|---|
| default | 32 | 229 | PASS | PASS | FAIL |
| integration | 35 | 289 | PASS | PASS | FAIL |
| integration,browser_e2e | 36 | 293 | PASS | PASS | PASS |
| integration,identity_perf | 35 | 290 | PASS | PASS | FAIL |
| integration,browser_e2e,identity_perf | 36 | 294 | PASS | PASS | PASS |

Three linter failures are deep-scan package loading errors (build constraints exclude all Go files), not demonstrated forbidden dependencies. First-run linter fixture configuration was invalid for the minimal module; do not count it as negative-test evidence. Corrective fixtures: archcheck matched 9/9 tag-aware expectations; linter rejected all nine combinations with forbidden-import diagnostics observed in the corrective evidence, matching only 3/9 original tag-aware expectations. Treat this as observed static component-import behavior, not proof of every linter subsystem or source-level implementation.

### Revised candidate design

Run archcheck in all five configurations, preserving default, existing 39 cases, fail-closed loading and explicit GOFLAGS/GOENV control. Keep existing combined-tag go-arch-lint enforcement, deepScan and all allowlists unchanged; evaluate all-tags as an additive check only after independent acceptance and repeatable evidence. Do not require linter success on configurations known to fail loading, suppress those errors, or weaken deep scan. PR B must distinguish tag-aware custom scanner fixtures from static linter component-import fixtures, include clean controls and diagnostic assertions, and preserve existing tests. PR C remains separate main-push trigger work.

A1 tracked constraint inventory PASS for recorded checkout; A2 five package inventories PASS; A3 pinned behavior characterized with limitations (not a five-configuration linter PASS); A4 independent design acceptance NOT ESTABLISHED. Exact implementation candidate checks NOT RUN. No production source, existing CI, governance or migrationlab changes authorized by this revision. X-03/X-04 blockers and open #105 retained; production NOT ACCEPTED.
