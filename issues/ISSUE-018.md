# ISSUE-018 — regex operators: submatches and indices run the engine twice
Legacy-ID: 2026-018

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

Root-Cause [S]: `getMatches` runs the regex engine once for submatch strings and again for submatch indices, although strings can be reconstructed from one index result.

## Reach-and-Impact

Reach [S]: Regex operators requesting matches execute the same pattern twice.
Impact [S]: A single execution may reduce work, but UTF-8 offsets and unmatched captures require parity checks.

## Evidence

- [S] `getMatches` — obtains submatch strings and indices through two regex executions.
- [S] Original value plus indices — can reconstruct matched strings in principle.
- [S] Existing constraint — UTF-8 offsets, unmatched captures, named captures, and ordering require parity checks.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused regex benchmark and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after complete regex semantic parity verification.

## Proposed-Change

Use one regex execution and derive submatch strings from its indices only if all capture semantics remain identical.

## Scope-and-Constraints

- Preserve: UTF-8 behavior, unmatched captures, named captures, global ordering, and error behavior.
- Exclude: regex syntax or engine changes.
- Cost: index reconstruction must not introduce invalid slicing.

## Verification

- Compare all match outputs and benchmark ASCII, UTF-8, unmatched, named, and global captures.

## Publication-Blockers

- Benchmark, semantic parity, and upstream duplicate status are incomplete.

## Next-Action

Summary: Verify regex parity
Action: Build capture-case matrix and measure one versus two executions.
Done-When: Output parity and material performance effect are recorded.
