# ISSUE-022 — properties: flat-key decoding deep-assigns every entry

Legacy-ID: 2026-022
State: Investigating
Authorized-Work: Not-Selected
Publication-Target: Not-Selected
External-Reference: Not published.
Contribution-Priority: Medium
Root-Cause-Confidence: High
Finding-Category: Performance
Created: 2026-08-22
Updated: 2026-08-22
Source: `origin/master@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf`; working-tree benchmark

## Root-Cause

Root-Cause [S]: Properties decoding applies every parsed key through the general deep-assignment evaluator.
The evaluator repeatedly scans mapping children for distinct flat keys.

## Reach-and-Impact

Reach [S]: Flat Properties files with many distinct keys exercise the repeated assignment path.
Impact [O]: The focused benchmark rose from 0.42 ms/op at 50 keys to 5.76 ms/op at 400 keys.
Allocations rose from 229 kB/op to 1.82 MB/op across the same inputs.

## Evidence

- [S] `propertiesDecoder.applyProperty` parses each key and calls `DeeplyAssign`.
- [S] `propertiesDecoder.Decode` applies every key from `properties.Keys()` to one growing mapping.
- [O] `BenchmarkPropertiesDecodeFlatKeys` shows superlinear time and allocation growth across four sizes.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Current upstream duplicate search and representative Properties corpus coverage remain incomplete.

- Not published. — No matching external report was found during this review.

Contribution fit: Publish only after representative input, output parity, and upstream duplicate review.

## Proposed-Change

Give Properties decoding an ownership-safe local construction path.
The path must preserve key parsing, comments, arrays, ordering, and type inference.

## Scope-and-Constraints

- Preserve: key syntax, comments, arrays, ordering, tags, duplicate handling, and errors.
- Exclude: a shared decoder builder or global mapping index.
- Cost: construction shortcuts require parity coverage for nested keys and array notation.

## Verification

- Extend the benchmark across nested keys, comments, and array notation.
- Compare decoded output, comments, ordering, and errors before changing construction ownership.

## Publication-Blockers

- Representative corpus, semantic parity, and current upstream duplicate status remain incomplete.

## Next-Action

Summary: Verify Properties scaling and construction parity
Action: Add nested benchmark cases and trace the smallest ownership-safe construction change.
Done-When: A bounded speedup and complete Properties parity evidence are recorded.
