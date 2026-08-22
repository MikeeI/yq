# ISSUE-009 — transforms: selected subtrees are deep-copied twice
Legacy-ID: 2026-009

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: Medium
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`; working-tree benchmark

## Root-Cause

Root-Cause [S]: `pick` and `omit` copy selected children before replacement nodes call `AddChildren`, which copies them again.

## Reach-and-Impact

Reach [S]: Selection and omission transformations use the duplicated ownership path.
Impact [S]: The duplicated copy is source-proven; allocation and output parity are not measured.

## Evidence

- [S] `pick` and `omit` — explicitly call `Copy` for selected or retained children.
- [S] Replacement nodes — call `AddChildren`, which deep-copies those children again.
- [S] Proposed ownership path — passing originals to the final owning copy may preserve isolation and ordering.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Ownership parity benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after copy isolation and output-parity verification.

## Proposed-Change

Pass original selected children to the ownership-establishing final copy and remove the earlier redundant copy where invariants permit.

## Scope-and-Constraints

- Preserve: deep isolation, ordering, keys, parents, comments, aliases, and styles.
- Exclude: unrelated transform refactors.
- Cost: incorrect ownership could introduce shared mutable trees.

## Verification

- `BenchmarkPickAndOmitMap` measured pick at 1.41–2.63 µs/op across 25–200 entries.
- The same benchmark measured omit at 23.1–132.7 µs/op across 25–200 entries.
- Existing operator scenarios cover output and ownership behaviour for the tested operators.

## Publication-Blockers

- Ownership parity, benchmark impact, and upstream duplicate status are incomplete.

## Next-Action

Summary: Measure transform allocations and isolation
Action: Repeat pick and omit benchmarks across sizes and add collect-object coverage before changing ownership.
Done-When: Isolation, output parity, and allocation effects are recorded.
