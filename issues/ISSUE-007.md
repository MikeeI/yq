# ISSUE-007 — hcl: template literals allocate one token per byte
Legacy-ID: 2026-007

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

Root-Cause [S]: `encodeTemplateAttribute` emits one `TokenQuotedLit` and byte slice per normal template byte instead of one token per maximal literal run.

## Reach-and-Impact

Reach [S]: Long HCL templates with interpolation-free runs create per-byte token objects.
Impact [S]: The allocation pattern is source-proven; realistic runtime and allocation impact is not measured.

## Evidence

- [S] `encodeTemplateAttribute` — emits one token and byte slice for each normal template byte.
- [S] Literal runs between interpolations — can preserve order and boundaries as one token.
- [S] Existing ledger — allocation and runtime impact remain unmeasured.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after long-template measurement and semantic review.

## Proposed-Change

Aggregate maximal normal literal runs into one token while preserving interpolation boundaries and byte order.

## Scope-and-Constraints

- Preserve: exact template bytes, interpolation parsing, token order, and diagnostics.
- Exclude: HCL lexer redesign.
- Cost: requires parser and round-trip guards.

## Verification

- Benchmark long templates with and without interpolations and compare encoded output.

## Publication-Blockers

- Realistic allocation impact and upstream duplicate status are incomplete.

## Next-Action

Summary: Benchmark HCL literals
Action: Measure long-template allocations and verify token/output parity.
Done-When: Allocation delta, diagnostics, and round-trip behavior are recorded.
