# ISSUE-002 — output: writeString forces a heap-escaping string conversion
Legacy-ID: 2026-002

State: Implementing
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: https://github.com/mikefarah/yq/issues/2807
Contribution-Priority: Medium
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`; upstream fix: `5c302ee3`; working-tree equivalent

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
Gaps: End-to-end impact on the fork remains unmeasured.

- https://github.com/mikefarah/yq/issues/2807 — Related; same conversion path.
- https://github.com/mikefarah/yq/pull/2809 — Merged `io.WriteString` fix with local allocation evidence.

Contribution fit: The upstream issue owns the root cause; the fork still needs the merged fix.

## Proposed-Change

Use the writer's string-writing capability where available without changing output ordering or error propagation.

## Scope-and-Constraints

- Preserve: exact bytes, writer errors, buffering, and non-string writer compatibility.
- Exclude: printer redesign and unmeasured broad allocation changes.
- Cost: requires a focused benchmark and interface-safe fallback.

## Verification

- `writeString` now delegates to `io.WriteString`.
- Focused tests cover string-writer and plain-writer output parity.
- Upstream microbenchmark evidence remains the only allocation delta currently recorded.

## Publication-Blockers

- Material end-to-end impact on the fork remains unmeasured.

## Next-Action

Summary: Run repository output gates
Action: Verify representative printer output and repository quality checks.
Done-When: Output parity holds and the recorded allocation and throughput delta remains valid.
