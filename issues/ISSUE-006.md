# ISSUE-006 — hcl: comment injection repeatedly scans the full output
Legacy-ID: 2026-006

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `hclEncoder.injectComments` compiles a key-specific regex and scans the complete growing output for every head comment.

## Reach-and-Impact

Reach [S]: HCL encoding with multiple commented attributes repeats the scan and copy work.
Impact [O]: Runs with 500, 1000, and 2000 commented attributes took 0.11, 0.57, and 2.12 seconds; benchmark isolation is incomplete.

## Evidence

- [S] `hclEncoder.injectComments` — compiles a regex per head comment.
- [S] Comment injection — scans and usually copies the complete growing output.
- [O] Existing runs — 500, 1000, and 2000 attributes took 0.11, 0.57, and 2.12 seconds.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused benchmark isolation and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after isolating the benchmark and checking upstream.

## Proposed-Change

Inject comments without recompiling a key-specific regex and rescanning the complete output for each comment.

## Scope-and-Constraints

- Preserve: comment placement, HCL syntax, ordering, and error behavior.
- Exclude: unrelated HCL encoder changes.
- Cost: requires comment-position and output-parity tests.

## Verification

- Benchmark representative comment densities and compare output byte-for-byte.

## Performance-Evidence

Workload: HCL documents with 500, 1000, and 2000 commented attributes.
Baseline [O]: 0.11, 0.57, and 2.12 seconds; variance not recorded.
Candidate [O]: Not measured.
Guard [O]: Output parity not recorded.
Boundary: End-to-end impact beyond the existing runs remains unmeasured.
End-to-end-Measurement: Not measured

## Publication-Blockers

- Isolated benchmark, output guard, and upstream duplicate search are required.

## Next-Action

Summary: Isolate HCL benchmark
Action: Reproduce the scaling series with variance and output guards.
Done-When: Complexity, allocations, parity, and current upstream ownership are recorded.
