# ISSUE-001 — evaluator: opened input files are not closed
Legacy-ID: 2026-001

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: https://github.com/mikefarah/yq/issues/2796
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Reliability
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `readStream` hides opened files behind `*bufio.Reader`, so downstream close type switches cannot close them.

## Reach-and-Impact

Reach [S]: `readDocuments` and `streamEvaluator.EvaluateFiles` consume the affected readers.
Impact [O]: A local `strace` reproduction observed input files remaining open until process exit; broader impact is not measured.

## Evidence

- [S] `readStream`, `readDocuments`, and `streamEvaluator.EvaluateFiles` — reader ownership prevents the close type switches from matching.
- [O] Local `strace` reproduction — input files remained open until process exit.
- [S] https://github.com/mikefarah/yq/issues/2796 — related upstream report.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Complete current upstream prior-art review remains to be recorded.

- https://github.com/mikefarah/yq/issues/2796 — Related; same reported lifecycle problem.

Contribution fit: https://github.com/mikefarah/yq/issues/2796 — existing upstream issue owns the reported root cause.

## Proposed-Change

Return or otherwise retain explicit file ownership until evaluation completes, then close every opened input deterministically.

## Scope-and-Constraints

- Preserve: streaming evaluation, reader behavior, error propagation, and file ordering.
- Exclude: unrelated evaluator refactors and broad resource-management cleanup.
- Cost: requires lifecycle changes across reader and evaluator boundaries.

## Verification

- Re-run the existing `strace` reproduction and a multi-file stress case after a scoped fix.

## Publication-Blockers

- Current upstream implementation and duplicate status require focused revalidation.

## Next-Action

Summary: Revalidate file lifecycle
Action: Reproduce and inspect current upstream ownership and close paths.
Done-When: Reproduction, current source anchors, and duplicate status are recorded.
