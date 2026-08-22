# ISSUE-024 — colour: output is fully re-tokenised and rendered after encoding

Legacy-ID: 2026-024
State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: https://github.com/mikefarah/yq/issues/1162
Contribution-Priority: High
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`; working-tree benchmark

## Root-Cause

Root-Cause [S]: Colour-enabled encoders buffer the complete document.
They send it through a second YAML lexer and renderer.
The colour path therefore materialises and reprocesses output that the encoder already produced.

## Reach-and-Impact

Reach [S]: YAML, JSON, and KYAML colour-enabled encoders call `colorizeAndPrint` after serialisation.
Impact [O]: The focused benchmark measured 9.10 µs/op and 4.77 kB/op for a small coloured YAML fragment.
Historical scaling evidence indicates much larger costs for large documents.

## Evidence

- [S] `colorizeAndPrint` tokenises the complete encoded byte slice.
- [S] The goccy printer renders the complete token stream into a second output string.
- [O] Upstream issue #1162 reports 36.762 seconds with colours versus 0.382 seconds without colours on a large workload.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: A current end-to-end reproduction and upstream ownership review remain incomplete.

- https://github.com/mikefarah/yq/issues/1162 — Historical colour-output performance report.

Contribution fit: The historical upstream report owns related evidence; a current fork report requires new measurements.

## Proposed-Change

Integrate colour decisions into encoder output or provide a streaming token path without changing serialised bytes.

## Scope-and-Constraints

- Preserve: YAML syntax, comments, quoting, anchors, aliases, colour placement, and writer errors.
- Exclude: a broad encoder rewrite before end-to-end profiling.
- Cost: token-level colour parity is required across all affected output formats.

## Verification

- Measure coloured and uncoloured output across document sizes with allocations and output guards.
- Compare YAML, JSON, and KYAML output semantics before choosing an implementation boundary.

## Publication-Blockers

- Current end-to-end measurements, semantic parity, and upstream duplicate status remain incomplete.

## Next-Action

Summary: Reproduce colour scaling with output guards
Action: Benchmark representative documents and isolate the smallest streaming-safe colour change.
Done-When: Scaling, allocations, output parity, and current upstream ownership are recorded.
