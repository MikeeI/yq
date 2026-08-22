# ISSUE-023 — xml: repeated sibling insertion scans existing name groups

Legacy-ID: 2026-023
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

Root-Cause [S]: XML decoding stores child groups in a slice and scans that slice for every new element name.
Distinct repeated-sibling workloads therefore perform repeated linear searches while building the intermediate tree.

## Reach-and-Impact

Reach [S]: XML documents with many distinct sibling names exercise the insertion scan.
Impact [O]: The focused benchmark rose from 0.12 ms/op at 50 siblings to 1.27 ms/op at 400 siblings.
Allocations rose from 107 kB/op to 841 kB/op across the same inputs.

## Evidence

- [S] `xmlNode.AddChild` scans `n.Children` before appending a new child group.
- [S] Distinct element names create a new group after the existing groups have been scanned.
- [O] `BenchmarkXMLDecodeRepeatedSiblings` shows superlinear time and allocation growth across four sizes.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: Current upstream duplicate search and mixed XML corpus coverage remain incomplete.

- Not published. — No matching external report was found during this review.

Contribution fit: Publish only after representative input, output parity, and upstream duplicate review.

## Proposed-Change

Give XML decoding a local child-group lookup that preserves first-seen ordering and repeated-element grouping.

## Scope-and-Constraints

- Preserve: element ordering, repeated-element sequences, comments, attributes, namespaces, and errors.
- Exclude: a global XML map or parser replacement.
- Cost: any local index must remain private to one intermediate XML node.

## Verification

- Extend the benchmark across repeated names, distinct names, nesting, and comments.
- Compare decoded output and ordering before changing intermediate-tree ownership.

## Publication-Blockers

- Representative corpus, semantic parity, and current upstream duplicate status remain incomplete.

## Next-Action

Summary: Verify XML scaling and child-group parity
Action: Add mixed sibling benchmarks and trace the smallest ownership-safe lookup change.
Done-When: A bounded speedup and complete XML parity evidence are recorded.
