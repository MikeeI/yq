# ISSUE-005 — output: split files are flushed but never closed
Legacy-ID: 2026-005

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Reliability
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `multiPrintWriter.GetWriter` returns only a buffered writer, so callers can flush split files but cannot close the underlying `*os.File`.

## Reach-and-Impact

Reach [S]: One file is opened for each split result.
Impact [O]: A local reproduction with 300 results and `ulimit -n 128` failed with `too many open files`.

## Evidence

- [S] `multiPrintWriter.GetWriter` — creates one `*os.File` per split result.
- [S] `resultsPrinter.PrintResults` — can flush the returned buffer but cannot close the file.
- [O] Local reproduction — 300 results under `ulimit -n 128` exhausted file descriptors.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Current upstream duplicate review remains.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after current upstream search and lifecycle review.

## Proposed-Change

Make split-output ownership explicit and close each file after its buffered writer is flushed.

## Scope-and-Constraints

- Preserve: split filenames, output bytes, flush ordering, and partial-write errors.
- Exclude: unrelated printer redesign.
- Cost: lifecycle ownership must cover errors and all split writers.

## Verification

- Re-run the 300-result `ulimit -n 128` reproduction and verify output files byte-for-byte.

## Publication-Blockers

- Current upstream source and duplicate status require verification.

## Next-Action

Summary: Revalidate split closure
Action: Inspect current split-writer lifecycle and reproduce descriptor exhaustion.
Done-When: Current anchors, resource counts, and output parity are recorded.
