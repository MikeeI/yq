# ISSUE-005 — output: split files are flushed but never closed
Legacy-ID: 2026-005

State: Implementing
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Reliability
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`; working-tree fix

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
Gaps: No matching current upstream fix or duplicate was found in the reviewed sources.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after current upstream source and lifecycle review.

## Proposed-Change

Make split-output ownership explicit and close each file after its buffered writer is flushed.

## Scope-and-Constraints

- Preserve: split filenames, output bytes, flush ordering, and partial-write errors.
- Exclude: unrelated printer redesign.
- Cost: lifecycle ownership must cover errors and all split writers.

## Verification

- Split output flushes and closes each owned file through the internal writer lifecycle helper.
- GC-disabled repeated split output keeps descriptor counts stable and preserves file bytes.
- Appendix output with split writers now returns an explicit unsupported-operation error.

## Publication-Blockers

- A current upstream reproduction and exact output-parity evidence remain required before publication.

## Next-Action

Summary: Run repository split-output gates
Action: Reproduce the low-limit case and verify output parity through the full quality checks.
Done-When: Descriptor counts stay stable and split output remains byte-identical.
