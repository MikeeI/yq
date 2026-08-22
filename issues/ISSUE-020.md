# ISSUE-020 — loader: format-aware load files are not closed

Legacy-ID: 2026-020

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

Root-Cause [S]: `loadWithDecoder` wraps an opened `*os.File` in `*bufio.Reader` and never closes the file.

## Reach-and-Impact

Reach [S]: `load()` and format-aware `load_*()` operators call `loadWithDecoder` synchronously.
Impact [S]: Every successful or failed loader call can retain one file descriptor until process cleanup.
`loadString()` uses `os.ReadFile` and is outside this finding.

## Evidence

- [S] `pkg/yqlib/operator_load.go:33-62` opens a file and passes a buffered reader to `readDocuments`.
- [S] `pkg/yqlib/utils.go:61-80` closes only a direct `*os.File`, not the buffered reader passed by the loader.
- [S] Current upstream `c14f446` retains the same `loadWithDecoder` ownership path.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: A focused current upstream duplicate search and FD reproduction remain to be recorded.

- Not published. — No matching upstream issue was found during the current review.

Contribution fit: A new upstream issue is appropriate only after deterministic FD reproduction.

## Proposed-Change

Close the opened file in `loadWithDecoder` on every success and error path.

## Scope-and-Constraints

- Preserve: decoder behavior, multi-document loading, error identity, and file ordering.
- Exclude: changes to caller-owned readers and unrelated decoder refactors.
- Cost: ownership remains local to the function that opens the file.

## Verification

- `loadWithDecoder` now defers closure immediately after opening its file.
- GC-disabled repeated loader calls keep descriptor counts stable.
- Decoder-error coverage exercises the stream evaluator boundary.
- Existing loader scenarios cover output parity.

## Publication-Blockers

- Current upstream duplicate status and deterministic resource-growth evidence remain incomplete.

## Next-Action

Summary: Run repository loader gates
Action: Verify multi-document output and full repository quality checks.
Done-When: Success and error paths show stable descriptor counts with output parity.
