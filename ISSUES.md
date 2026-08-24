# Issue and Pull Request Tracking

Read this index at the start of every agent session before repository work.
`FORMAT.md` owns research, lifecycle, drafting, implementation, and publication rules.
Each linked `issues/ISSUE-NNN.md` is the complete authoritative record for one root cause.
This file owns `Next finding ID` and projects current issue-file state.

The migration preserves each former year-based identifier in the linked record's `Legacy-ID` field.
New findings use unscoped `ISSUE-NNN` identifiers.

- Official upstream: https://github.com/mikefarah/yq
- Personal fork: https://github.com/MikeeI/yq
- Current personal branch: `master`
- Upstream baseline: `upstream/master@c14f446382944492701b16c1ddb48bb9dbe683e3`

Next finding ID: ISSUE-025

## Open-Findings

| ID | Finding | State | Authorized-Work | Publication-Target | Contribution-Priority | Next-Action | External-Reference |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [ISSUE-001](issues/ISSUE-001.md) | evaluator: opened input files are not closed | Implementing | Not-Selected | Not-Selected | High | Run input cleanup regression and repository gates | https://github.com/mikefarah/yq/issues/2796 |
| [ISSUE-002](issues/ISSUE-002.md) | output: writeString forces a heap-escaping string conversion | Implementing | Not-Selected | Not-Selected | Medium | Run output parity benchmark and repository gates | https://github.com/mikefarah/yq/issues/2807 |
| [ISSUE-004](issues/ISSUE-004.md) | json: disabled debug logging still builds every scalar path | Implementing | Not-Selected | Not-Selected | Medium | Run focused and repository quality gates | Not published. |
| [ISSUE-005](issues/ISSUE-005.md) | output: split files are flushed but never closed | Submitted | Pull-Request-Implementation | Upstream-Pull-Request | High | Monitor PR review and CI | https://github.com/mikefarah/yq/pull/2838 |
| [ISSUE-006](issues/ISSUE-006.md) | hcl: comment injection repeatedly scans the full output | Investigating | Not-Selected | Not-Selected | High | Add scaling and output-parity guards | Not published. |
| [ISSUE-007](issues/ISSUE-007.md) | hcl: template literals allocate one token per byte | Investigating | Not-Selected | Not-Selected | Medium | Benchmark HCL literals | Not published. |
| [ISSUE-008](issues/ISSUE-008.md) | node copy: child keys are copied before being replaced | Investigating | Not-Selected | Not-Selected | Medium | Measure larger copies and metadata parity | Not published. |
| [ISSUE-009](issues/ISSUE-009.md) | transforms: selected subtrees are deep-copied twice | Investigating | Not-Selected | Not-Selected | Medium | Measure transform allocations and isolation | Not published. |
| [ISSUE-010](issues/ISSUE-010.md) | collect_object: aggregate is copied before multiply copies it again | Investigating | Not-Selected | Not-Selected | Medium | Verify aggregate copy | Not published. |
| [ISSUE-011](issues/ISSUE-011.md) | comments: leading-content extraction rebuilds helpers per node | Investigating | Not-Selected | Not-Selected | Medium | Benchmark comment extraction | Not published. |
| [ISSUE-012](issues/ISSUE-012.md) | sort: comparator repeatedly parses stable scalar operands | Investigating | Not-Selected | Not-Selected | High | Benchmark sort parsing | Not published. |
| [ISSUE-013](issues/ISSUE-013.md) | unique and group_by: SELF expressions use the full evaluator per child | Investigating | Not-Selected | Not-Selected | High | Measure SELF fast path | Not published. |
| [ISSUE-014](issues/ISSUE-014.md) | yaml: disabled header preprocessing retains the drained input | Investigating | Not-Selected | Not-Selected | Medium | Measure YAML retention | Not published. |
| [ISSUE-015](issues/ISSUE-015.md) | sort: compare nodes retain unused variable contexts | Investigating | Not-Selected | Not-Selected | Medium | Profile sort retention | Not published. |
| [ISSUE-016](issues/ISSUE-016.md) | map operators: repeated scalar-key scans may justify local indexes | Investigating | Not-Selected | Not-Selected | Medium | Benchmark map scans | Not published. |
| [ISSUE-017](issues/ISSUE-017.md) | expressions: interpolation reparses stable segments per candidate | Investigating | Not-Selected | Not-Selected | High | Resolve AST reuse | Not published. |
| [ISSUE-018](issues/ISSUE-018.md) | regex operators: submatches and indices run the engine twice | Investigating | Not-Selected | Not-Selected | Medium | Verify regex parity | Not published. |
| [ISSUE-019](issues/ISSUE-019.md) | contexts: apart loops copy variables into discarded results | Investigating | Not-Selected | Not-Selected | Medium | Verify apart context ownership | Not published. |
| [ISSUE-020](issues/ISSUE-020.md) | loader: format-aware load files are not closed | Submitted | Pull-Request-Implementation | Upstream-Pull-Request | High | Monitor PR review and CI | https://github.com/mikefarah/yq/pull/2839 |
| [ISSUE-021](issues/ISSUE-021.md) | toml: flat-key decoding rebuilds mappings through repeated traversals | Investigating | Not-Selected | Not-Selected | High | Verify TOML scaling and construction parity | Not published. |
| [ISSUE-022](issues/ISSUE-022.md) | properties: flat-key decoding deep-assigns every entry | Investigating | Not-Selected | Not-Selected | Medium | Verify Properties scaling and construction parity | Not published. |
| [ISSUE-023](issues/ISSUE-023.md) | xml: repeated sibling insertion scans existing name groups | Investigating | Not-Selected | Not-Selected | Medium | Verify XML scaling and child-group parity | Not published. |
| [ISSUE-024](issues/ISSUE-024.md) | colour: output is fully re-tokenised and rendered after encoding | Investigating | Not-Selected | Not-Selected | High | Reproduce colour scaling with output guards | https://github.com/mikefarah/yq/issues/1162 |

## Archived-Findings

| ID | Finding | Authorized-Work | Publication-Target | Contribution-Priority | Archive-Reason | External-Reference |
| --- | --- | --- | --- | --- | --- | --- |
| [ISSUE-003](issues/archive/ISSUE-003.md) | printer: document-separator regex is compiled for every result | Not-Selected | Not-Selected | Low | Not-Worth-Pursuing | Not published. |
