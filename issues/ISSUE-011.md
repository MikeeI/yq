# ISSUE-011 — comments: leading-content extraction rebuilds helpers per node
Legacy-ID: 2026-011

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

Root-Cause [S]: `getCommentsOperator` creates a regex, buffer, buffered writer, and YAML encoder for every matching node even though the encoder is stateless for this use.

## Reach-and-Impact

Reach [S]: The path is reachable through `headComment`.
Impact [S]: Helper allocation and regex setup repeat per node; runtime and allocation impact are not measured.

## Evidence

- [S] `getCommentsOperator` — constructs the chomp regex, buffer, writer, and encoder per node.
- [S] Comment extraction — only needs a single-newline trim after serialization.
- [S] `headComment` — reaches the operator path.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after comment-output parity measurement.

## Proposed-Change

Reuse stateless helpers where safe and replace regex-only single-newline trimming with direct logic.

## Scope-and-Constraints

- Preserve: comment text, YAML serialization, newline behavior, and error propagation.
- Exclude: comment model changes.
- Cost: output parity must cover empty and multiline comments.

## Verification

- Benchmark node-heavy `headComment` workloads and compare exact serialized comments.

## Publication-Blockers

- Reachable workload impact and upstream duplicate status are incomplete.

## Next-Action

Summary: Benchmark comment extraction
Action: Measure helper allocation and exact output parity.
Done-When: Allocation delta and all newline edge cases are recorded.
