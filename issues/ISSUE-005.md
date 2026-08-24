# ISSUE-005 — output: split files are flushed but never closed
Legacy-ID: 2026-005

State: Submitted
Authorized-Work: Pull-Request-Implementation
Publication-Target: Upstream-Pull-Request
External-Reference: https://github.com/mikefarah/yq/pull/2838
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Reliability
Created: 2026-08-22
Updated: 2026-08-24
Source: `upstream/master@c14f446382944492701b16c1ddb48bb9dbe683e3`; submitted fix: `6274ced9`

## Root-Cause

Root-Cause [S]: `multiPrintWriter.GetWriter` returns only a buffered writer.
Callers can flush split files but cannot close the underlying `*os.File`.

## Reach-and-Impact

Reach [S]: One file is opened for each split result.
Impact [O]: A local reproduction with 300 results and `ulimit -n 128` failed with `too many open files`.

## Evidence

- [S] `multiPrintWriter.GetWriter` — creates one `*os.File` per split result.
- [S] `resultsPrinter.PrintResults` — can flush the returned buffer but cannot close the file.
- [O] Local reproduction — 300 results under `ulimit -n 128` exhausted file descriptors.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-24.
Gaps: No matching upstream fix or duplicate was found in the reviewed sources.

- https://github.com/mikefarah/yq/pull/2838 — Minimal split-writer ownership fix with FD regressions.

Contribution fit: Submitted as a focused reliability fix with no public interface change.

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

- None; PR #2838 is submitted.

## Next-Action

Summary: Monitor PR review and CI
Action: Address maintainer feedback and any CI failure on the submitted branch.
Done-When: The PR is merged, superseded, or closed with a recorded outcome.
