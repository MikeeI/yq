//go:build !yq_noprops

package yqlib

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkPropertiesDecodeFlatKeys(b *testing.B) {
	for _, size := range []int{50, 100, 200, 400} {
		b.Run(fmt.Sprintf("keys=%d", size), func(b *testing.B) {
			input := benchmarkPropertiesFlatKeys(size)
			b.SetBytes(int64(len(input)))
			for b.Loop() {
				decoder := NewPropertiesDecoder()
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

func benchmarkPropertiesFlatKeys(size int) string {
	var builder strings.Builder
	for i := range size {
		fmt.Fprintf(&builder, "key-%d=value-%d\n", i, i)
	}
	return builder.String()
}
