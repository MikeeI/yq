# ISSUE-014 — yaml: disabled header preprocessing retains the drained input
Legacy-ID: 2026-014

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

Root-Cause [S]: With leading-content preprocessing disabled, `yamlDecoder.Init` tees parser input into `bufferRead`, retaining a drained copy after a real document succeeds.

## Reach-and-Impact

Reach [S]: The conditional path runs when YAML header preprocessing is disabled.
Impact [S]: Retained input may increase peak memory for large streams; the effect is not measured.

## Evidence

- [S] `yamlDecoder.Init` — tees parser input into `bufferRead` when preprocessing is disabled.
- [S] Real-document success — the comments-only fallback cannot consume the retained copy afterward.
- [S] Existing ledger — conditional peak-memory impact remains unmeasured.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Conditional benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after large-stream memory measurement.

## Proposed-Change

Release or avoid the retained drained input once the real-document path has completed, without breaking comments-only fallback behavior.

## Scope-and-Constraints

- Preserve: YAML document decoding, leading comments, fallback behavior, and stream boundaries.
- Exclude: YAML parser redesign.
- Cost: lifecycle must distinguish fallback availability from completed documents.

## Verification

- Measure RSS and heap retention for large streams with preprocessing enabled and disabled.

## Publication-Blockers

- Conditional memory impact and current upstream duplicate status are incomplete.

## Next-Action

Summary: Measure YAML retention
Action: Profile large streams across both preprocessing modes.
Done-When: Retention boundary, output parity, and memory effect are recorded.
