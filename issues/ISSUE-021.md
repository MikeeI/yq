# ISSUE-021 — toml: flat-key decoding rebuilds mappings through repeated traversals

Legacy-ID: 2026-021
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

Root-Cause [S]: TOML flat-key decoding deep-assigns every key through the general evaluator.
The evaluator linearly scans mapping children before adding a missing key.

## Reach-and-Impact

Reach [S]: Flat TOML tables with many distinct keys exercise the repeated assignment path.
Impact [O]: The focused benchmark rose from 0.36 ms/op at 50 keys to 6.09 ms/op at 400 keys.
Allocations rose from 225 kB/op to 1.76 MB/op across the same inputs.

## Evidence

- [S] `tomlDecoder.processKeyValueIntoMap` computes each key path and assigns it through the general evaluator.
- [S] Mapping traversal scans existing children when a distinct key is inserted.
- [O] `BenchmarkTOMLDecodeFlatKeys` shows superlinear time and allocation growth across 50, 100, 200, and 400 keys.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Current upstream duplicate search and representative TOML corpus coverage remain incomplete.

- Not published. — No matching external report was found during this review.

Contribution fit: Publish only after representative input, output parity, and upstream duplicate review.

## Proposed-Change

Give TOML decoding an ownership-safe local construction path.
The path must avoid repeated scans without changing ordering, duplicate handling, comments, or table semantics.

## Scope-and-Constraints

- Preserve: TOML ordering, arrays of tables, comments, duplicate semantics, tags, and errors.
- Exclude: a shared decoder builder or global mapping index.
- Cost: construction shortcuts require parity coverage for nested tables and arrays of tables.

## Verification

- Extend the benchmark across nested tables and arrays of tables.
- Compare decoded output, comments, ordering, and errors before changing construction ownership.

## Publication-Blockers

- Representative corpus, semantic parity, and current upstream duplicate status remain incomplete.

## Next-Action

Summary: Verify TOML scaling and construction parity
Action: Add nested benchmark cases and trace the smallest ownership-safe construction change.
Done-When: A bounded speedup and complete TOML parity evidence are recorded.
