# ISSUE-008 — node copy: child keys are copied before being replaced
Legacy-ID: 2026-008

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

Root-Cause [S]: `CandidateNode.doCopy` deep-copies the existing `Key`, then `AddKeyValueChild` or `AddChild` replaces that copied key with new key metadata.

## Reach-and-Impact

Reach [S]: Production `Copy` callers traverse the redundant child-key path.
Impact [S]: The redundant allocation is source-proven; its runtime and allocation impact are not measured.

## Evidence

- [S] `CandidateNode.doCopy` — deep-copies an existing `Key`.
- [S] `AddKeyValueChild` and `AddChild` — replace the copied key during child ownership setup.
- [S] Production `Copy` callers — make the path reachable.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after ownership-parity measurement.

## Proposed-Change

Avoid copying a child key that the ownership-establishing add operation will immediately replace.

## Scope-and-Constraints

- Preserve: key metadata, parent links, aliases, styles, comments, and copy isolation.
- Exclude: general node-copy redesign.
- Cost: requires deep-copy parity tests.

## Verification

- `BenchmarkCandidateNodeCopy` measured 11.1, 16.5, 40.5, and 83.7 µs/op for 25, 50, 100, and 200 entries.
- Allocation results rose from 19.2 kB/op at 25 entries to 154 kB/op at 200 entries.
- Copy isolation and metadata parity remain covered by existing node tests.

## Publication-Blockers

- Material impact and upstream duplicate status are incomplete.

## Next-Action

Summary: Measure larger copies and metadata parity
Action: Repeat the copy benchmark across mapping sizes and inspect allocation deltas.
Done-When: Allocation impact and all copy invariants are recorded.
