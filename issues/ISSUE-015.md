# ISSUE-015 — sort: compare nodes retain unused variable contexts
Legacy-ID: 2026-015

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

Root-Cause [S]: `sortableNode` retains the complete `CompareContext` until sorting finishes even though the comparator reads only `MatchingNodes` and `dateTimeLayout` is separate.

## Reach-and-Impact

Reach [S]: Each sortable item can retain its variable lists during sorting.
Impact [S]: Large variable lists may increase heap retention; the effect is not measured.

## Evidence

- [S] `sortableNode` — retains the complete `CompareContext`.
- [S] Comparator — reads only `MatchingNodes`; `dateTimeLayout` is stored separately.
- [S] Existing ledger — heap impact remains unmeasured.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused heap benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after heap-retention measurement and context-isolation review.

## Proposed-Change

Retain only the comparison data required for sorting, while preserving all expression and variable semantics before sorting begins.

## Scope-and-Constraints

- Preserve: variable lookup, comparison results, diagnostics, ordering, and context isolation.
- Exclude: broad Context representation changes.
- Cost: premature context release could break deferred evaluation.

## Verification

- Heap-profile large sorts with large variable contexts and compare all outputs and diagnostics.

## Publication-Blockers

- Heap impact and deferred-context safety are incomplete.

## Next-Action

Summary: Profile sort retention
Action: Identify live context consumers and measure heap retention.
Done-When: Safe release boundary and measurable heap effect are recorded.
