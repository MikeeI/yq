# ISSUE-017 — expressions: interpolation reparses stable segments per candidate
Legacy-ID: 2026-017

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

Root-Cause [S]: String interpolation calls `ParseExpression` for each embedded segment and matching candidate instead of reusing invocation-local parsed structure.

## Reach-and-Impact

Reach [S]: Interpolation with many candidates repeats lexing and AST construction for identical segment text.
Impact [S]: Reuse is source-plausible, but AST ownership and allocation impact are not resolved.

## Evidence

- [S] Interpolation path — calls `ParseExpression` per embedded segment and candidate.
- [S] Stable segment text — remains identical within one invocation.
- [S] AST ownership — parent links and mutating operators make raw sharing unsafe.

## Prior-Art

Coverage: issues(open+closed), PRs(open+closed+merged), discussions, releases; checked=2026-08-22.
Gaps: AST ownership design, benchmark, and upstream duplicate research.

- Not published. — Distinct candidate; no external location.

Contribution fit: New issue after an ownership-safe reuse design is verified.

## Proposed-Change

Cache or clone invocation-local parsed segments only where parent links and operator mutation semantics remain correct.

## Scope-and-Constraints

- Preserve: interpolation evaluation, parent ownership, mutation behavior, errors, and ordering.
- Exclude: global AST cache and parser redesign.
- Cost: cloning may erase the expected allocation benefit.

## Verification

- Benchmark candidate-heavy interpolation and compare AST ownership, output, errors, and allocations.

## Publication-Blockers

- Safe AST ownership design and material benefit are incomplete.

## Next-Action

Summary: Resolve AST reuse
Action: Trace mutation and parent-link requirements before benchmarking reuse options.
Done-When: Safe scope, output parity, and allocation effect are recorded.
