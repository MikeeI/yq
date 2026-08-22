# ISSUE-001 — evaluator: opened input files are not closed
Legacy-ID: 2026-001

State: Implementing
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: https://github.com/mikefarah/yq/issues/2796
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Reliability
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`; upstream fix: `cb7b7074`; working-tree equivalent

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
Gaps: A current upstream duplicate review remains incomplete for the fork-specific backport status.

- https://github.com/mikefarah/yq/issues/2796 — Related; same reported lifecycle problem.
- https://github.com/mikefarah/yq/pull/2808 — Merged upstream cleanup fix with FD regression tests.

Contribution fit: The upstream issue owns the root cause; the fork still needs the merged fix.

## Proposed-Change

Return or otherwise retain explicit file ownership until evaluation completes, then close every opened input deterministically.

## Scope-and-Constraints

- Preserve: streaming evaluation, reader behavior, error propagation, and file ordering.
- Exclude: unrelated evaluator refactors and broad resource-management cleanup.
- Cost: requires lifecycle changes across reader and evaluator boundaries.

## Verification

- The stream evaluator closes each input-file callback after success and decode failure.
- The all-at-once evaluator closes each input-file callback before retaining decoded documents.
- GC-disabled FD regressions cover repeated files and decode errors.

## Publication-Blockers

- The fork remains affected until the cleanup fix is backported and verified.

## Next-Action

Summary: Run repository lifecycle gates
Action: Verify output parity, stdin ownership, and full repository quality checks.
Done-When: Input descriptors remain stable and stdin remains caller-owned.
