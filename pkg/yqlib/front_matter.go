package yqlib

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// stripUTF8BOM returns a reader that skips a leading UTF-8 BOM, if present.
func stripUTF8BOM(r io.Reader) io.Reader {
	br := bufio.NewReader(r)

	peek, err := br.Peek(3)
	if err == nil && bytes.Equal(peek, utf8BOM) {
		_, _ = br.Discard(3)
	}

	return br
}

type frontMatterHandler interface {
	Split() error
	GetYamlFrontMatterFilename() string
	GetContentReader() io.Reader
	CleanUp()
}

type frontMatterHandlerImpl struct {
	originalFilename        string
	yamlFrontMatterFilename string
	contentReader           io.Reader
	contentClose            func()
	yamlTempFile            *os.File
}

func NewFrontMatterHandler(originalFilename string) frontMatterHandler {
	return &frontMatterHandlerImpl{originalFilename: originalFilename}
}

func (f *frontMatterHandlerImpl) GetYamlFrontMatterFilename() string {
	return f.yamlFrontMatterFilename
}

func (f *frontMatterHandlerImpl) GetContentReader() io.Reader {
	return f.contentReader
}

func (f *frontMatterHandlerImpl) CleanUp() {
	if f.contentClose != nil {
		f.contentClose()
		f.contentClose = nil
	}
	if f.yamlTempFile != nil {
		safelyCloseFile(f.yamlTempFile)
		f.yamlTempFile = nil
	}
	if f.yamlFrontMatterFilename != "" {
		tryRemoveTempFile(f.yamlFrontMatterFilename)
		f.yamlFrontMatterFilename = ""
	}
	f.contentReader = nil
}

// Splits the given file by yaml front matter
// yaml content will be saved to first temporary file
// remaining content will be saved to second temporary file
func (f *frontMatterHandlerImpl) Split() (err error) {
	f.CleanUp()
	defer func() {
		if err != nil {
			f.CleanUp()
		}
	}()

	var reader *bufio.Reader
	if f.originalFilename == "-" {
		reader = bufio.NewReader(stripUTF8BOM(os.Stdin))
		f.contentClose = func() {}
	} else {
		file, openErr := os.Open(f.originalFilename) // #nosec
		if openErr != nil {
			return openErr
		}
		reader = bufio.NewReader(stripUTF8BOM(file))
		f.contentClose = func() { safelyCloseFile(file) }
	}
	f.contentReader = reader

	yamlTempFile, createErr := createTempFile()
	if createErr != nil {
		return createErr
	}
	f.yamlTempFile = yamlTempFile
	f.yamlFrontMatterFilename = yamlTempFile.Name()
	log.Debugf("yamlTempFile: %v", yamlTempFile.Name())

	lineCount := 0
	for {
		peekBytes, peekErr := reader.Peek(3)
		if errors.Is(peekErr, io.EOF) {
			break
		} else if peekErr != nil {
			return peekErr
		}
		if lineCount > 0 && string(peekBytes) == "---" {
			break
		}
		line, readErr := reader.ReadString('\n')
		lineCount++
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}

		if _, writeErr := yamlTempFile.WriteString(line); writeErr != nil {
			return writeErr
		}
	}

	safelyCloseFile(yamlTempFile)
	f.yamlTempFile = nil
	return nil
}
