//go:build !yq_noxml

package yqlib

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkXMLDecodeRepeatedSiblings(b *testing.B) {
	for _, size := range []int{50, 100, 200, 400} {
		b.Run(fmt.Sprintf("siblings=%d", size), func(b *testing.B) {
			input := benchmarkXMLRepeatedSiblings(size)
			b.SetBytes(int64(len(input)))
			for b.Loop() {
				decoder := NewXMLDecoder(ConfiguredXMLPreferences)
				if err := decoder.Init(strings.NewReader(input)); err != nil {
					b.Fatal(err)
				}
				if _, err := decoder.Decode(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func benchmarkXMLRepeatedSiblings(size int) string {
	var builder strings.Builder
	builder.WriteString("<root>")
	for i := range size {
		fmt.Fprintf(&builder, "<item-%d>value</item-%d>", i, i)
	}
	builder.WriteString("</root>")
	return builder.String()
}
