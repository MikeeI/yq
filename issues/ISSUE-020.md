# ISSUE-020 — loader: format-aware load files are not closed

Legacy-ID: 2026-020

State: Submitted
Authorized-Work: Pull-Request-Implementation
Publication-Target: Upstream-Pull-Request
External-Reference: https://github.com/mikefarah/yq/pull/2839
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Reliability
Created: 2026-08-22
Updated: 2026-08-24
Source: `upstream/master@c14f446382944492701b16c1ddb48bb9dbe683e3`; submitted fix: `81a9b39b`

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

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-24.
Gaps: No matching upstream issue, pull request, or source fix was found.

- https://github.com/mikefarah/yq/pull/2839 — Minimal loader ownership fix with success and error regressions.

Contribution fit: Submitted as a focused reliability fix local to the function that opens the file.

## Proposed-Change

Close the opened file in `loadWithDecoder` on every success and error path.

## Scope-and-Constraints

- Preserve: decoder behavior, multi-document loading, error identity, and file ordering.
- Exclude: changes to caller-owned readers and unrelated decoder refactors.
- Cost: ownership remains local to the function that opens the file.

## Verification

- `loadWithDecoder` now defers closure immediately after opening its file.
- GC-disabled success and decoder-error regressions keep descriptor counts stable.
- Existing loader scenarios cover output parity and multi-document behavior.

## Publication-Blockers

- None; PR #2839 is submitted.

## Next-Action

Summary: Monitor PR review and CI
Action: Address maintainer feedback and any CI failure on the submitted branch.
Done-When: The PR is merged, superseded, or closed with a recorded outcome.
