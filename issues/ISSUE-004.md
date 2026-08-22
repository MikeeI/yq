# ISSUE-004 — json: disabled debug logging still builds every scalar path
Legacy-ID: 2026-004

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

Root-Cause [S]: `CandidateNode.GetValueRep` computes `GetNicePath()` before `Logger.Debugf` can determine that debug logging is disabled.

## Reach-and-Impact

Reach [S]: JSON encoding reaches the path for scalar nodes.
Impact [S]: Recursive path construction is performed even with disabled debug logging; allocation and runtime impact are not measured.

## Evidence

- [S] `CandidateNode.GetValueRep` — constructs `GetNicePath()` before the debug call.
- [S] `Logger.Debugf` — receives the already-computed path argument.
- [S] JSON encoder path — reaches scalar value representation.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Upstream duplicate research is incomplete.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue only after benchmark and upstream search.

## Proposed-Change

Guard expensive path construction behind the logger's enabled check while preserving debug output exactly.

## Scope-and-Constraints

- Preserve: debug text, path formatting, and disabled-logging behavior.
- Exclude: broad logging redesign.
- Cost: requires a focused benchmark and diagnostics parity check.

## Verification

- Benchmark JSON encoding with logging disabled and enabled, then compare debug output.

## Publication-Blockers

- Upstream duplicate search and material impact are incomplete.

## Next-Action

Summary: Benchmark disabled logging
Action: Measure scalar-heavy JSON encoding with logging disabled.
Done-When: Allocation and runtime impact plus debug parity are recorded.
