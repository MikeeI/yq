package yqlib

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func TestStreamEvaluatorClosesInputFiles(t *testing.T) {
	testEvaluatorClosesInputFiles(t, func(expression string, filenames []string, printer Printer, decoder Decoder) error {
		return NewStreamEvaluator().EvaluateFiles(expression, filenames, printer, decoder)
	})
}

func TestAllAtOnceEvaluatorClosesInputFiles(t *testing.T) {
	testEvaluatorClosesInputFiles(t, func(expression string, filenames []string, printer Printer, decoder Decoder) error {
		return NewAllAtOnceEvaluator().EvaluateFiles(expression, filenames, printer, decoder)
	})
}

func testEvaluatorClosesInputFiles(t *testing.T, evaluate func(string, []string, Printer, Decoder) error) {
	t.Helper()
	InitExpressionParser()

	filenames := make([]string, 40)
	for i := range filenames {
		filename := filepath.Join(t.TempDir(), "input.yml")
		if err := os.WriteFile(filename, []byte("value: test\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		filenames[i] = filename
	}

	oldGCPercent := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(oldGCPercent) })

	before := countOpenFileDescriptors(t)
	printer := NewPrinter(
		NewYamlEncoder(NewDefaultYamlPreferences()),
		NewSinglePrinterWriter(io.Discard),
	)
	if err := evaluate("select(false)", filenames, printer, NewYamlDecoder(NewDefaultYamlPreferences())); err != nil {
		t.Fatal(err)
	}
	after := countOpenFileDescriptors(t)
	if after > before {
		t.Fatalf("open file descriptors grew from %d to %d", before, after)
	}
}

func countOpenFileDescriptors(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("open file descriptor inspection is unavailable: %v", err)
	}
	return len(entries)
}

func TestWriteStringPreservesWriterOutput(t *testing.T) {
	const input = "a string with unicode: ä\n"

	t.Run("string writer", func(t *testing.T) {
		var output bytes.Buffer
		writer := bufio.NewWriter(&output)
		if err := writeString(writer, input); err != nil {
			t.Fatal(err)
		}
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}
		if output.String() != input {
			t.Fatalf("got %q, want %q", output.String(), input)
		}
	})

	t.Run("plain writer", func(t *testing.T) {
		var output bytes.Buffer
		if err := writeString(&output, input); err != nil {
			t.Fatal(err)
		}
		if output.String() != input {
			t.Fatalf("got %q, want %q", output.String(), input)
		}
	})
}

func TestStreamEvaluatorClosesInputFilesOnDecodeError(t *testing.T) {
	InitExpressionParser()
	filename := filepath.Join(t.TempDir(), "invalid.yml")
	if err := os.WriteFile(filename, []byte("invalid: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	oldGCPercent := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(oldGCPercent) })
	before := countOpenFileDescriptors(t)
	printer := NewPrinter(
		NewYamlEncoder(NewDefaultYamlPreferences()),
		NewSinglePrinterWriter(io.Discard),
	)
	err := NewStreamEvaluator().EvaluateFiles(
		".",
		[]string{filename},
		printer,
		NewYamlDecoder(NewDefaultYamlPreferences()),
	)
	if err == nil || !strings.Contains(err.Error(), "bad file") {
		t.Fatalf("expected decoder error, got %v", err)
	}
	after := countOpenFileDescriptors(t)
	if after > before {
		t.Fatalf("open file descriptors grew from %d to %d after decode error", before, after)
	}
}
