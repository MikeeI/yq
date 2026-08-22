# ISSUE-012 — sort: comparator repeatedly parses stable scalar operands
Legacy-ID: 2026-012

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `sortableNodeArray.compare` repeats custom-tag inference and numeric or timestamp parsing for unchanged operands across Θ(`N log N`) comparisons.

## Reach-and-Impact

Reach [S]: Stable sorting compares the same scalar operands repeatedly.
Impact [S]: Repeated parsing is source-proven; benchmark and diagnostic parity are incomplete.

## Evidence

- [S] `sortableNodeArray.compare` — repeats tag inference and numeric or timestamp parsing.
- [S] Stable sorting — performs Θ(`N log N`) comparisons for unchanged values.
- [S] Existing constraint — a lazy local cache must preserve warning and panic timing.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Comparator benchmarks and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after ordering and diagnostic parity verification.

## Proposed-Change

Cache parsed comparison operands per sortable item for the duration of one sort while preserving diagnostics and ordering.

## Scope-and-Constraints

- Preserve: pairwise ordering, stable behavior, warning timing, panic timing, and custom tags.
- Exclude: sorting semantics changes.
- Cost: cache state must not survive beyond one sort.

## Verification

- Benchmark numeric, timestamp, invalid, and custom-tag sorting with diagnostic parity checks.

## Publication-Blockers

- Focused benchmark, timing parity, and upstream duplicate status are incomplete.

## Next-Action

Summary: Benchmark sort parsing
Action: Measure comparator parsing and verify diagnostics and ordering.
Done-When: Speed, allocations, output, warnings, and panics are compared.
