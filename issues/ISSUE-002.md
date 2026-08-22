# ISSUE-002 — output: writeString forces a heap-escaping string conversion
Legacy-ID: 2026-002

State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: https://github.com/mikefarah/yq/issues/2807
Contribution-Priority: Medium
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`

## Root-Cause

Root-Cause [S]: `writeString` converts every string fragment to `[]byte`, creating an escaping allocation instead of using the writer's string path.

## Reach-and-Impact

Reach [S]: Standard printer paths call the helper with `*bufio.Writer`.
Impact [S]: Go escape analysis proves the conversion escapes; end-to-end impact is not measured.

## Evidence

- [S] `writeString` — calls `writer.Write([]byte(txt))` for every fragment.
- [S] Standard printer paths — use `*bufio.Writer`, which supports `io.WriteString`.
- [S] https://github.com/mikefarah/yq/issues/2807 — related upstream report.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Focused upstream duplicate and benchmark review remains.

- https://github.com/mikefarah/yq/issues/2807 — Related; same conversion path.

Contribution fit: https://github.com/mikefarah/yq/issues/2807 — existing upstream issue owns the report.

## Proposed-Change

Use the writer's string-writing capability where available without changing output ordering or error propagation.

## Scope-and-Constraints

- Preserve: exact bytes, writer errors, buffering, and non-string writer compatibility.
- Exclude: printer redesign and unmeasured broad allocation changes.
- Cost: requires a focused benchmark and interface-safe fallback.

## Verification

- Compare `go test -bench` and `-benchmem` results for representative printer workloads.

## Publication-Blockers

- Material end-to-end impact and current upstream duplicate status are not established.

## Next-Action

Summary: Benchmark string output
Action: Isolate `writeString` in representative printer benchmarks.
Done-When: Allocation and throughput deltas are measured with output parity.
