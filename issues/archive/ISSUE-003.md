# ISSUE-003 — printer: document-separator regex is compiled for every result
Legacy-ID: 2026-003

State: Archived
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: Low
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `resultsPrinter.PrintResults` compiles a constant document-separator regex inside its result loop.

## Reach-and-Impact

Reach [S]: The path runs once per matching result.
Impact [S]: The repeated compile is source-proven, but no material CPU or allocation effect was measured.

## Evidence

- [S] `resultsPrinter.PrintResults` — calls `regexp.MustCompile` inside the result loop.
- [S] The pattern only checks the literal `$yqDocSeparator$` prefix.
- [S] Ledger status — previously dismissed as an unmeasured micro-optimisation.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: None recorded for the dismissal decision.

- Not published. — Distinct; no external report.

Contribution fit: None — source-only micro-optimisation without measured material impact.

## Proposed-Change

None while material impact remains unmeasured.

## Scope-and-Constraints

- Preserve: output detection and result ordering.
- Exclude: speculative printer cleanup.
- Cost: measurement cost exceeds demonstrated benefit.

## Verification

- Reopen only if a representative benchmark demonstrates material impact.

## Publication-Blockers

- No measured material impact.

## Next-Action

Summary: —
Action: None.
Done-When: None.

## Archive

Archive-Reason: Not-Worth-Pursuing
Detail: None.
Evidence: Internal ledger status.
Checked: 2026-08-22
