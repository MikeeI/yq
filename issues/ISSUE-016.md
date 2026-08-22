# ISSUE-016 — map operators: repeated scalar-key scans may justify local indexes
Legacy-ID: 2026-016

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: Medium
Root-Cause-Confidence: Medium
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `pick`, `omit`, and map addition repeatedly scan the same map content for scalar keys, but their equality rules differ.

## Reach-and-Impact

Reach [S]: Large maps with repeated scalar-key lookups can rescan mapping content.
Impact [S]: A shared raw `(Tag, Value)` index is unsafe; operator-local index benefit is not measured.

## Evidence

- [S] `pick`, `omit`, and map addition — repeatedly scan map content for scalar keys.
- [S] Their duplicate, null, custom-tag, and equality rules differ.
- [S] Existing ledger — cardinality benchmarks and equality design are required.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Operator-local benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue only for an operator-local design with complete semantic fallback.

## Proposed-Change

Measure and, if justified, add indexes owned by each operator's equality semantics rather than a shared raw index.

## Scope-and-Constraints

- Preserve: duplicate handling, nulls, custom tags, key equality, ordering, and errors.
- Exclude: shared generic index abstraction.
- Cost: index construction may exceed scan cost for small maps.

## Verification

- Benchmark each operator across map cardinality and key distributions with semantic parity cases.

## Publication-Blockers

- Benefit threshold, operator-specific design, and upstream duplicate status are incomplete.

## Next-Action

Summary: Benchmark map scans
Action: Measure operator-local lookup costs across cardinalities and semantics.
Done-When: A bounded index decision and parity evidence are recorded.
