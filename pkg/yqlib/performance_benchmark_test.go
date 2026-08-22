package yqlib

import (
	"bytes"
	"fmt"
	"testing"
)

func BenchmarkColorizeAndPrint(b *testing.B) {
	yamlBytes := []byte("root:\n  enabled: true\n  count: 42\n  message: benchmark\n")
	b.SetBytes(int64(len(yamlBytes)))

	for b.Loop() {
		var output bytes.Buffer
		if err := colorizeAndPrint(yamlBytes, &output); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCandidateNodeGetValueRep(b *testing.B) {
	node := &CandidateNode{Kind: ScalarNode, Tag: "!!int", Value: "123456"}

	for b.Loop() {
		if _, err := node.GetValueRep(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCandidateNodeCopy(b *testing.B) {
	for _, size := range []int{25, 50, 100, 200} {
		b.Run(fmt.Sprintf("entries=%d", size), func(b *testing.B) {
			node := benchmarkMappingNode(size)
			b.SetBytes(int64(len(node.Content)))
			for b.Loop() {
				_ = node.Copy()
			}
		})
	}
}

func BenchmarkPickAndOmitMap(b *testing.B) {
	for _, size := range []int{25, 50, 100, 200} {
		b.Run(fmt.Sprintf("entries=%d", size), func(b *testing.B) {
			original := benchmarkMappingNode(size)
			indices := &CandidateNode{
				Kind: ScalarNode,
				Tag:  "!!seq",
				Content: []*CandidateNode{
					{Kind: ScalarNode, Tag: "!!str", Value: "key-10"},
					{Kind: ScalarNode, Tag: "!!str", Value: "key-50"},
				},
			}

			b.Run("pick", func(b *testing.B) {
				for b.Loop() {
					_ = pickMap(original, indices)
				}
			})
			b.Run("omit", func(b *testing.B) {
				for b.Loop() {
					_ = omitMap(original, indices)
				}
			})
		})
	}
}

func benchmarkMappingNode(size int) *CandidateNode {
	node := &CandidateNode{Kind: MappingNode, Tag: "!!map"}
	for i := range size {
		node.AddKeyValueChild(
			&CandidateNode{Kind: ScalarNode, Tag: "!!str", Value: fmt.Sprintf("key-%d", i)},
			&CandidateNode{Kind: ScalarNode, Tag: "!!str", Value: fmt.Sprintf("value-%d", i)},
		)
	}
	return node
}
