package cyclelengthqueries

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

type testCase struct {
	n        int
	queries  [][]int
	expected []int
}

var testCases = []testCase{
	{n: 3, queries: [][]int{{5, 3}, {4, 7}, {2, 3}}, expected: []int{4, 5, 3}},
	{n: 2, queries: [][]int{{1, 2}}, expected: []int{2}},
	{n: 4, queries: [][]int{{4, 7}, {8, 11}}, expected: []int{5, 5}},
	{n: 2, queries: [][]int{{2, 3}}, expected: []int{3}},
	{n: 5, queries: [][]int{{1, 16}, {2, 17}}, expected: []int{5, 4}},
	{n: 10, queries: [][]int{{512, 1023}, {512, 513}}, expected: []int{19, 3}},
	{n: 25, queries: [][]int{{1, 16777216}, {16777216, 33554431}, {16777216, 16777217}}, expected: []int{25, 49, 3}},
}

func TestCycleLengthQueries(t *testing.T) {
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("cycleLengthQueries(%d, %v)", tc.n, tc.queries), func(t *testing.T) {
			result := cycleLengthQueries(tc.n, tc.queries)
			assert.ElementsMatch(t, tc.expected, result)
		})
	}
}

func BenchmarkCycleLengthQueries(b *testing.B) {
	if testing.Short() {
		b.Skip()
	}

	for _, tc := range testCases {
		b.Run(fmt.Sprintf("cycleLengthQueries(%d, %v)", tc.n, tc.queries), func(b *testing.B) {
			for b.Loop() {
				cycleLengthQueries(tc.n, tc.queries)
			}
		})
	}
}
