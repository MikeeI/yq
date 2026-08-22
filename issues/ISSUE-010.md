# ISSUE-010 — collect_object: aggregate is copied before multiply copies it again
Legacy-ID: 2026-010

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: Medium
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `collect` copies `aggCandidate` immediately before `multiply` returns a fresh node or copies its left operand before mutation.

## Reach-and-Impact

Reach [S]: `collect_object` aggregation reaches `multiply`.
Impact [S]: The first copy is source-supported as redundant; allocation and output parity are not measured.

## Evidence

- [S] `collect` — calls `aggCandidate.Copy()` before `multiply`.
- [S] `multiply` — returns a fresh node or copies its left operand before mutation.
- [S] Existing ledger — removal requires output and allocation parity evidence.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after aggregation output-parity verification.

## Proposed-Change

Remove only the pre-`multiply` copy if all mutation and alias-isolation invariants remain intact.

## Scope-and-Constraints

- Preserve: aggregate ordering, alias behavior, mutation isolation, errors, and output.
- Exclude: general collect or multiply redesign.
- Cost: requires branch-by-branch parity checks.

## Verification

- Exercise every `multiply` branch and compare output, aliases, and allocations.

## Publication-Blockers

- Output parity, allocation impact, and upstream duplicate status are incomplete.

## Next-Action

Summary: Verify aggregate copy
Action: Trace every `multiply` branch and benchmark aggregate workloads.
Done-When: Branch parity and measurable allocation impact are recorded.
