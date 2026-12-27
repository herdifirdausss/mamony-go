# Routine PR evidence guide

Use this guide to prepare a Routine draft under the [change lifecycle](../development-workflow.md#choose-a-change-path). Copy the evidence table into the [PR description](../../.github/pull_request_template.md). Put any unresolved classification or contract decision back through the lifecycle before implementation.

## From task to draft

1. **Set the scope.** Record the issue or brief, base commit, affected files, and expected observable behavior. List the existing behavior and assertions the change must preserve. Use accepted criterion IDs where available.
2. **Verify that the test detects the problem.** Reproduce a reported bug on the baseline when practical. For added coverage, a controlled fixture or temporary local simulation can show that the new test catches the intended regression. Record the baseline and candidate outcomes separately.
3. **Verify the candidate.** Run targeted tests and `make check`. Use the [testing strategy](../testing.md) for additional checks such as race, repeat, or PostgreSQL integration tests. Inspect the diff against the target for removed assertions, skipped cases, or changes to checks. Record the commands, fixtures, and results.
4. **Prepare the human review.** Put the full head and target SHAs in the draft. Link relevant CI on that head and report any evidence from an earlier revision separately. Give the reviewer one specific decision and explain the remaining limits. Recheck the diff and affected evidence if the head or target moves.

## Copyable evidence table

| Criterion | Test | Evidence | Remaining risk |
|---|---|---|---|
| [Expected outcome or invariant] | [Named case, input, and fixture] | [Status, command, revision, and observed effect] | [Input or condition outside the fixture] |
| [Invalid input or regression to detect] | [Named negative case or reproduction] | [Observed failure on baseline or simulation, and result on the candidate] | [Remaining condition or limitation] |
| [Existing behavior to preserve] | [Existing test and diff comparison] | [Test outcome and link to changed assertions or fixtures] | [Behavior the evidence leaves open] |
| [Checks on the proposed revision] | [Targeted command, `make check`, applicable checks and CI] | [Local and CI results with exact head SHA and links] | [Pending or unexecuted checks and their reasons] |

Use `PASS` or `FAIL` for observed results. Use `NOT RUN` with a reason for an applicable check that has yet to run. Label a deliberate reproduction or simulation failure and identify the tree it exercised. Preserve first failures when a rerun passes, with links to both attempts. For a documentation-only change, use concrete checks such as link validation and rendered readability.

## Worked examples

- **Test coverage.** In [#171](https://github.com/herdifirdausss/mamony-go/pull/171), the criterion was to reject a heading that existed only in the linking document. A local Go overlay made the checker search both documents. The old test passed under the overlay. The new case caught the simulated defect and passed against the real checker. The covered links are local Markdown fragments.
- **Bug reproduction.** In [#170](https://github.com/herdifirdausss/mamony-go/pull/170), disposable PostgreSQL reproduced 10 admissions across adjacent minutes. The same-minute control and corrected fixture verified eight. The original CI log lacked bucket timestamps, so the result established a reproducible cause of the symptom while leaving the cause of the original run open.
