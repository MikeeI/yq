# ISSUE-013 — unique and group_by: SELF expressions use the full evaluator per child
Legacy-ID: 2026-013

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

Root-Cause [S]: `unique` and `uniqueBy` evaluate a `SELF` expression through the full evaluator for every child, including `group_by(.)`.

## Reach-and-Impact

Reach [S]: Child-level uniqueness and grouping invoke repeated child-context allocation and evaluator dispatch.
Impact [S]: Direct child use appears source-equivalent for `selfReferenceOpType`; allocation impact is not measured.

## Evidence

- [S] `unique` — constructs a `SELF` RHS and evaluates it for every child.
- [S] `group_by(.)` — performs the same child-context and evaluator path.
- [S] `selfReferenceOpType` — provides the candidate direct-child equivalence boundary.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after evaluator-equivalence and allocation measurement.

## Proposed-Change

Use direct child access for the exact self-reference operation while retaining the general evaluator for other expressions.

## Scope-and-Constraints

- Preserve: child context, variables, errors, ordering, and expression semantics.
- Exclude: general evaluator bypasses.
- Cost: exact operator identity and context isolation must remain explicit.

## Verification

- Compare unique and grouping outputs, variable behavior, errors, and allocations for self and non-self expressions.

## Publication-Blockers

- Allocation impact, equivalence proof, and upstream duplicate status are incomplete.

## Next-Action

Summary: Measure SELF fast path
Action: Benchmark self-reference and guard non-self evaluator behavior.
Done-When: Output, context, error, and allocation parity are recorded.
