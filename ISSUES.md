# Issue Publication Status

This file is the compact finding overview and allocator for the personal fork.

- Official upstream: https://github.com/mikefarah/yq
- Personal fork: https://github.com/MikeeI/yq
- Current personal branch: `master`
- Upstream-ready source changes MUST exclude this fork-only ledger.

`FORMAT.md` owns research, lifecycle, contribution authorization, drafting, disclosure, approval, and publication rules. This legacy ledger remains authoritative until an explicit migration creates complete `issues/ISSUE-NNN.md` records.

Next finding ID: ISSUE-2026-020

## Evaluation Issues

### ISSUE-2026-001 — evaluator: opened input files are not closed

- `readStream` opens each file and returns a `*bufio.Reader` that hides the underlying `*os.File`.
- The close type-switches in `readDocuments` and `streamEvaluator.EvaluateFiles` therefore never match these readers.
- A local `strace` reproduction observed both input files remain open until process exit; upstream impact is not measured.

Status: Published as an open GitHub issue.
Location: [mikefarah/yq#2796](https://github.com/mikefarah/yq/issues/2796)

## Output Issues

### ISSUE-2026-002 — output: writeString forces a heap-escaping string conversion

- `writeString` calls `writer.Write([]byte(txt))` for every string fragment emitted through the helper.
- Go escape analysis reports that the `[]byte(txt)` conversion escapes to the heap in the current implementation.
- Standard printer paths use `*bufio.Writer`, which supports `io.WriteString`; end-to-end impact is not measured.

Status: Published as an open GitHub issue.
Location: [mikefarah/yq#2807](https://github.com/mikefarah/yq/issues/2807)

### ISSUE-2026-003 — printer: document-separator regex is compiled for every result

- `resultsPrinter.PrintResults` calls `regexp.MustCompile` inside its loop over matching nodes.
- The constant pattern only checks for the literal `$yqDocSeparator$` prefix in `LeadingContent`.
- The repeated compile path is source-proven; CPU and allocation impact are not measured.

Status: Dismissed — source-proven micro-optimisation without measured material impact.
Location: Not published.

### ISSUE-2026-004 — json: disabled debug logging still builds every scalar path

- `CandidateNode.GetValueRep` computes `GetNicePath()` before calling `Logger.Debugf`.
- Go evaluates that recursive path construction before `Debugf` checks whether debug logging is enabled.
- JSON encoding reaches this path for scalar nodes; allocation and runtime impact are not measured.

Status: Hold — upstream duplicate research is incomplete.
Location: Not published.

### ISSUE-2026-005 — output: split files are flushed but never closed

- `multiPrintWriter.GetWriter` creates one `*os.File` for every split result.
- It returns only a `*bufio.Writer`, so `resultsPrinter.PrintResults` can flush but cannot close the file.
- A local reproduction with 300 results and `ulimit -n 128` failed with `too many open files`.

Status: Hold — upstream duplicate research is incomplete.
Location: Not published.

## Candidate Performance Issues

### ISSUE-2026-006 — hcl: comment injection repeatedly scans the full output

- `hclEncoder.injectComments` compiles a key-specific regex for every head comment.
- Each comment then scans and usually copies the complete, growing output buffer.
- End-to-end runs with 500, 1000, and 2000 commented attributes took 0.11, 0.57, and 2.12 seconds.

Status: Hold — focused benchmark isolation and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-007 — hcl: template literals allocate one token per byte

- `encodeTemplateAttribute` emits one `TokenQuotedLit` and one byte slice per normal template byte.
- Maximal literal runs between interpolations could use one token while preserving byte order and boundaries.
- The allocation and runtime impact on realistic long templates are not measured.

Status: Hold — focused allocation measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-008 — node copy: child keys are copied before being replaced

- `CandidateNode.doCopy` deep-copies a node's existing `Key`.
- `AddKeyValueChild` and `AddChild` then replace that copied key with newly owned key metadata.
- The redundant allocation path is source-proven across production `Copy` callers; impact is not measured.

Status: Hold — focused allocation measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-009 — transforms: selected subtrees are deep-copied twice

- `pick` and `omit` explicitly call `Copy` for selected or retained children.
- Their replacement nodes then call `AddChildren`, which deep-copies the same children again.
- Passing original children to the ownership-establishing final copy can preserve isolation and ordering.

Status: Hold — ownership parity measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-010 — collect_object: aggregate is copied before multiply copies it again

- `collect` calls `aggCandidate.Copy()` immediately before passing the result to `multiply`.
- Every `multiply` branch returns a fresh node or copies its left operand before mutation.
- Removing the first copy is source-supported; allocation and output parity are not measured.

Status: Hold — focused allocation measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-011 — comments: leading-content extraction rebuilds helpers per node

- `getCommentsOperator` creates a chomp regex, buffer, buffered writer, and YAML encoder per matching node.
- The encoder is stateless for this use, and the single-newline trim does not require a regex.
- The path is reachable through `headComment`; allocation and runtime impact are not measured.

Status: Hold — focused allocation measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-012 — sort: comparator repeatedly parses stable scalar operands

- `sortableNodeArray.compare` repeats custom-tag inference and numeric or timestamp parsing per comparison.
- Stable sorting performs Θ(`N log N`) comparisons although each operand value is unchanged during one sort.
- A lazy operand-local cache must preserve pairwise ordering, warning timing, and panic timing.

Status: Hold — comparator benchmarks and diagnostic parity checks are incomplete.
Location: Not published.

### ISSUE-2026-013 — unique and group_by: SELF expressions use the full evaluator per child

- `unique` constructs a `SELF` RHS and `uniqueBy` evaluates it once for every child.
- `group_by(.)` performs the same child-context allocation and evaluator dispatch.
- Direct child use is source-equivalent for `selfReferenceOpType`; allocation impact is not measured.

Status: Hold — focused allocation measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-014 — yaml: disabled header preprocessing retains the drained input

- With leading-content preprocessing disabled, `yamlDecoder.Init` tees parser input into `bufferRead`.
- After a real document succeeds, the comments-only fallback cannot consume that retained copy.
- The path is conditional and its peak-memory impact on large streams is not measured.

Status: Hold — conditional memory measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-015 — sort: compare nodes retain unused variable contexts

- `sortableNode` retains the complete `CompareContext` until sorting finishes.
- The comparator reads only `MatchingNodes`; `dateTimeLayout` is already stored separately.
- Large variable lists can therefore remain live once per sortable item; heap impact is not measured.

Status: Hold — focused heap measurement and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-016 — map operators: repeated scalar-key scans may justify local indexes

- `pick`, `omit`, and map addition repeatedly scan the same map content for scalar keys.
- Their duplicate, null, custom-tag, and equality rules differ, so a shared raw `(Tag, Value)` index is unsafe.
- Operator-local indexes require cardinality benchmarks and complete semantic fallbacks.

Status: Hold — operator-local benchmarks and equality design are incomplete.
Location: Not published.

### ISSUE-2026-017 — expressions: interpolation reparses stable segments per candidate

- String interpolation calls `ParseExpression` for each embedded segment and matching candidate.
- Invocation-local reuse could remove repeated lexing and AST construction for identical segment text.
- Raw AST sharing is unsafe because expression trees have parent links and some operators mutate them.

Status: Hold — AST ownership design, benchmarks, and upstream duplicate research are incomplete.
Location: Not published.

### ISSUE-2026-018 — regex operators: submatches and indices run the engine twice

- `getMatches` obtains submatch strings and submatch indices through two separate regex executions.
- The strings can be reconstructed from the original value and the single index result.
- UTF-8 offsets, unmatched captures, named captures, and global ordering require parity checks.

Status: Hold — focused regex benchmarks and output parity checks are incomplete.
Location: Not published.

### ISSUE-2026-019 — contexts: apart loops copy variables into discarded results

- Apart execution paths build complete child contexts for every input item.
- Callers then consume only `MatchingNodes` and discard the copied variable maps and lists.
- The final outer context and variable-binding isolation must remain unchanged.

Status: Hold — allocation benchmarks and exact optimisation scope are incomplete.
Location: Not published.
