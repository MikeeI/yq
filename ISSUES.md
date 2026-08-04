# Issue Publication Status

This file is the sole source of truth for every finding's ID, lifecycle status, and published location.
Read and update status here instead of inferring it from chat history or earlier search output.

Next finding ID: ISSUE-2026-005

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

Status: Hold — upstream duplicate research is incomplete.
Location: Not published.

### ISSUE-2026-003 — printer: document-separator regex is compiled for every result

- `resultsPrinter.PrintResults` calls `regexp.MustCompile` inside its loop over matching nodes.
- The constant pattern only checks for the literal `$yqDocSeparator$` prefix in `LeadingContent`.
- The repeated compile path is source-proven; CPU and allocation impact are not measured.

Status: Hold — upstream duplicate research is incomplete.
Location: Not published.

### ISSUE-2026-004 — json: disabled debug logging still builds every scalar path

- `CandidateNode.GetValueRep` computes `GetNicePath()` before calling `Logger.Debugf`.
- Go evaluates that recursive path construction before `Debugf` checks whether debug logging is enabled.
- JSON encoding reaches this path for scalar nodes; allocation and runtime impact are not measured.

Status: Hold — upstream duplicate research is incomplete.
Location: Not published.
