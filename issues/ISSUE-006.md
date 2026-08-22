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
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`; working-tree benchmark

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

Workload: 50, 100, 200, and 400 HCL attributes with head comments.
Candidate [O]: `BenchmarkHCLInjectComments` measured 1.81, 9.26, 33.5, and 152.7 ms/op.
Allocation results rose from 301 kB/op at 50 comments to 10.2 MB/op at 400 comments.
Guard [O]: Output parity and end-to-end CLI impact remain unmeasured.
Boundary: The benchmark isolates comment injection and does not establish end-to-end CLI impact.
End-to-End-Measurement: Not measured

## Publication-Blockers

- Isolated benchmark, output guard, and upstream duplicate search are required.

## Next-Action

Summary: Add scaling and output-parity guards
Action: Reproduce the 500, 1000, and 2000-attribute series with benchmark variance and byte parity.
Done-When: Complexity, allocations, parity, and current upstream ownership are recorded.
