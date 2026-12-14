# X-07 PR A — Architecture scan coverage

**PROPOSED — implementation blocked pending verification and ordinary Critical design acceptance.** Owner approved planning scope on 2026-12-14. Baseline [9ab911e](https://github.com/herdifirdausss/mamony-go/commit/9ab911ee1985e42fd98a0dbe571ee1f67cadd534). No reliance on governance proposal #160.

## Baseline and gap

The complete recursive tree lists 294 Go files, 64 with integration/browser-related filename matches. Filenames are not build constraints; exhaustive content inventory is NOT RUN. Make architecture invokes archcheck, which runs go list -json ./... and checks production, internal and external test imports. Make archlint invokes pinned go-arch-lint v1.19.2 with integration,browser_e2e via GOFLAGS. Neither combined tags nor filename matching proves coverage of negated constraints. Preserve all 39 existing rule cases and both tools.

## Proposed design

Run each checker separately for default, integration, and integration,browser_e2e configurations, retaining existing combined scan. Explicitly control effective tags (including inherited GOFLAGS and GOENV); reject conflicting tag inputs rather than silently dropping checks. Preserve other supported Go settings, document supported GOOS/GOARCH/CGO configurations, and expand matrix if inventory finds additional supported constraints. Verify actual go-arch-lint tag handling with pinned binary; do not assume it matches go list. Report configuration and nonempty package inventory; any failed subprocess, malformed JSON, empty inventory or violation must fail the target. Do not widen vendor/component allowlists, relax imports or remove existing checks. No runtime, SQL, governance, migrationlab, CI trigger or required-check name changes in PR A.

## Acceptance evidence before implementation

| ID | Evidence | Status |
|---|---|---|
| A1 | Full checkout inventory of go:build, legacy +build and OS/architecture filename constraints; reconcile supported matrix and Go environment | NOT RUN |
| A2 | go list package and GoFiles/TestGoFiles/XTestGoFiles/IgnoredGoFiles inventories for each configuration; explain differences | NOT RUN |
| A3 | Pinned go-arch-lint actual tag behavior and nonempty scan evidence for each configuration | NOT RUN |
| A4 | Independent technical design acceptance under ordinary G3; owner scope approval already supplied | NOT ESTABLISHED |

## Implementation acceptance

Keep default checks and all 39 rule cases. Add targeted scanner regression fixtures for default, integration-only and combined-only forbidden imports, valid fixtures, conflicting GOFLAGS, subprocess failure and empty output; no false PASS. Run make architecture, make archlint, make check and applicable CI with exact candidate; compare before/after package inventories and verify no weakened rules. Independent exact-candidate G6 review and owner manual merge required. PR B adds broader executable negative fixtures; PR C adds main push trigger separately. No test execution or implementation claimed here.

X-03 adoption remains unestablished; X-04 retirement deletion remains blocked; Issue #105 stays open. Production readiness NOT ACCEPTED.
