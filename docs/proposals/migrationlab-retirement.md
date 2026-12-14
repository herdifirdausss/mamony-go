# X-04 — Migrationlab retirement proposal and archive manifest

**PROPOSED / DELETION BLOCKED.** Inspected main [9ab911e](https://github.com/herdifirdausss/mamony-go/commit/9ab911ee1985e42fd98a0dbe571ee1f67cadd534) on 2026-12-14. OD-02 retains effective DEC-01; PR A [#161](https://github.com/herdifirdausss/mamony-go/pull/161) merged with five successful workflows, but reviews, issue comments and inline review comments returned empty. Independent technical acceptance is NOT ESTABLISHED. Ordinary Critical G3/G6 applies; #160 is not adopted policy. No source or test deletion authorized by this document.

## Immutable source archive manifest

Archive is Git history, not a new executable package or independent backup. All six paths were retrieved at the pinned commit and their blob identities match the historical #105 record. Each link points to the exact source revision.

| Path (under tools/migrationlab/internal/journal) | Git blob SHA | Bytes |
|---|---|---:|
| [snapshot.go](https://github.com/herdifirdausss/mamony-go/blob/9ab911ee1985e42fd98a0dbe571ee1f67cadd534/tools/migrationlab/internal/journal/snapshot.go) | `32a9b126f32a3dfc2773524798e03a4e9a8863b8` | 18241 |
| [snapshot_test.go](https://github.com/herdifirdausss/mamony-go/blob/9ab911ee1985e42fd98a0dbe571ee1f67cadd534/tools/migrationlab/internal/journal/snapshot_test.go) | `bb5b7580cce990c82c3f6c914c0a20682e70d531` | 31460 |
| [store.go](https://github.com/herdifirdausss/mamony-go/blob/9ab911ee1985e42fd98a0dbe571ee1f67cadd534/tools/migrationlab/internal/journal/store.go) | `b1f2c2eff2be076783ee31e6b34a1dbddd29122b` | 46124 |
| [store_test.go](https://github.com/herdifirdausss/mamony-go/blob/9ab911ee1985e42fd98a0dbe571ee1f67cadd534/tools/migrationlab/internal/journal/store_test.go) | `71c53d49018af3d430508dfe96c840fa4af1c38c` | 58267 |
| [transitions.go](https://github.com/herdifirdausss/mamony-go/blob/9ab911ee1985e42fd98a0dbe571ee1f67cadd534/tools/migrationlab/internal/journal/transitions.go) | `d3acdab0afb9ad2b56f8b2788af62128386f295e` | 23546 |
| [transitions_test.go](https://github.com/herdifirdausss/mamony-go/blob/9ab911ee1985e42fd98a0dbe571ee1f67cadd534/tools/migrationlab/internal/journal/transitions_test.go) | `5bb540b63b0f1b6fa509ddfd08394f076876239e` | 22761 |

Total 200399 bytes. Git blob IDs are not SQL SHA-256 fingerprints. Preserve historical [#123](https://github.com/herdifirdausss/mamony-go/pull/123), [#140 G7](https://github.com/herdifirdausss/mamony-go/pull/140#issuecomment-7235431007), [STOP record](https://github.com/herdifirdausss/mamony-go/issues/105#issuecomment-7237565254), [structural preflight](https://github.com/herdifirdausss/mamony-go/issues/105#issuecomment-7237656167), [native proposal](native-pgx-migration-executor.md) and [ADR-0042](../adr/0042-context-aware-migration-executor.md). Do not rewrite history or claim independent custody.

## Dependency and test assessment

Complete recursive tree (not truncated) contains only the six journal files under migrationlab, no sibling package or controller. All six direct import blocks are standard library only. Go internal scope excludes imports from outside tools/migrationlab. Default-branch indexed searches for migrationlab and its import path returned no results; index is stale/incomplete (TestJournal returned earlier revision). This is NOT exhaustive inbound textual dependency proof. Inspected Makefile, archcheck, testgate, CI workflow files, lint configuration targeted matches. No explicit journal requirement found in named PostgreSQL testgate; generic unit/race/repeat/coverage/build/lint/architecture checks include package via repository-wide patterns. No claim that deleting tests preserves total coverage.

Five top-level research tests: TestSnapshotValidation, TestSnapshotCapacity, TestJournalPublication, TestJournalRestartReview, TestJournalTransitions. Historical 175 named cases verified at pre-merge candidate; not a new recount or run. 48 original proposed cases unexecuted; separate 20 structural cases limited local evidence (Go 1.23.2 vs historical repository 1.27.4), publication HOLD. Independent acquisition STOP, H1/H2 BLOCKED, 12 actual storage cases and 39 native ACs NOT RUN. Keep all historical criteria and dispositions.

## Future deletion candidate (not implemented)

Exact allowlist: six manifest paths only, plus separately reviewed documentation reference reconciliation if necessary. No edits to active migration runner, verifier, SQL, dependencies, testgate, architecture/lint config, workflows or security tests. No replacement stub, skipped test or relaxed gate. Preserve archive links and active-engine negative tests, including TestRepositoryMigrationFiles, TestPostgresPlatformMigration, TestPostgresIdentityMigration and Ledger K2a migration/privilege/restore/containment tests.

| Gate | Evidence required | Status |
|---|---|---|
| RET-01 | Independent qualified human acceptance of #161 disposition and exact retirement design under ordinary policy; owner authorizes exact scope | BLOCKED |
| RET-02 | Six pinned source blobs and historical links | Static source identity PASS; exhaustive link validation NOT RUN |
| RET-03 | Full checkout git grep of paths/imports/test names and tooling references; go list -deps -test across default/integration/browser_e2e configurations; compare before/after dependency graph | NOT RUN |
| RET-04 | Reviewer confirms research-only test removal and unchanged active security assertions, required named tests and CI configuration | BLOCKED |
| RET-05 | Exact deletion diff, make check, race, archlint, integration-local and applicable CI; verify required test execution, no weakened assertions | NOT RUN |
| RET-06 | Independent exact-candidate review and owner manual merge under existing policy | BLOCKED |

If any inbound consumer, active security obligation or archive access gap is found, stop and revise scope; no automatic deletion. Keep [#105](https://github.com/herdifirdausss/mamony-go/issues/105) OPEN as Ledger runtime/production prerequisite. Caller cancellation, total deadline, split dirty/body/clean transactions, unknown COMMIT, exact-target verification, cleanup and restart-safe quarantine remain unresolved or unproven. Actual in-flight cancellation and process-kill experiments NOT RUN. PR C hardening requires separate accepted design. Production readiness NOT ACCEPTED.

This proposal adds documentation only. No tests executed locally; no policy adoption, issue closure, source removal or merge authorized.
