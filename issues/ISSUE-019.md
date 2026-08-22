# ISSUE-019 — contexts: apart loops copy variables into discarded results
Legacy-ID: 2026-019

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

Root-Cause [S]: Apart execution paths build complete child contexts for every input item, then callers consume only `MatchingNodes` and discard copied variables.

## Reach-and-Impact

Reach [S]: Apart loops construct child contexts for each input item.
Impact [S]: Variable-list allocation is potentially wasted; outer-context and binding isolation effects require measurement and proof.

## Evidence

- [S] Apart execution paths — build complete child contexts for every item.
- [S] Callers — consume only `MatchingNodes` and discard copied variable maps and lists.
- [S] Existing constraint — final outer context and variable-binding isolation must remain unchanged.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Allocation benchmark and exact optimisation scope.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after context-isolation proof and allocation measurement.

## Proposed-Change

Provide an apart-specific result path that avoids discarded variable copies only where outer bindings and isolation remain equivalent.

## Scope-and-Constraints

- Preserve: variable visibility, binding isolation, matching nodes, errors, and traversal order.
- Exclude: global Context representation changes.
- Cost: a shortcut could leak or suppress bindings.

## Verification

- Compare apart outputs, variable behavior, errors, and allocations across nested and bound expressions.

## Publication-Blockers

- Exact safe scope, allocation impact, and upstream duplicate status are incomplete.

## Next-Action

Summary: Verify apart context ownership
Action: Trace discarded fields and benchmark nested variable-heavy apart loops.
Done-When: Safe shortcut boundary and semantic/allocation parity are recorded.
