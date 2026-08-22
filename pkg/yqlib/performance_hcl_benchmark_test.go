//go:build !yq_nohcl

package yqlib

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkHCLInjectComments(b *testing.B) {
	for _, size := range []int{50, 100, 200, 400} {
		b.Run(fmt.Sprintf("comments=%d", size), func(b *testing.B) {
			outputBytes, comments := benchmarkHCLCommentInput(size)
			b.SetBytes(int64(len(outputBytes)))
			for b.Loop() {
				_ = (&hclEncoder{}).injectComments(outputBytes, comments)
			}
		})
	}
}

func benchmarkHCLCommentInput(size int) ([]byte, map[string]string) {
	var output strings.Builder
	comments := make(map[string]string, size)
	for i := range size {
		key := fmt.Sprintf("key-%d", i)
		fmt.Fprintf(&output, "%s = %d\n", key, i)
		comments[joinCommentPath(key, "head")] = fmt.Sprintf("# comment-%d", i)
	}
	return []byte(output.String()), comments
}
