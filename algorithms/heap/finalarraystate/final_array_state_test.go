package finalarraystate

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

type finalArrayAfterKMultiplicationOpsTestCase struct {
	nums       []int
	k          int
	multiplier int
	expected   []int
}

var finalArrayAfterKMultiplicationOpsTestCases = []finalArrayAfterKMultiplicationOpsTestCase{
	{
		nums:       []int{2, 1, 3, 5, 6},
		k:          5,
		multiplier: 2,
		expected:   []int{8, 4, 6, 5, 6},
	},
	{
		nums:       []int{1, 2},
		k:          3,
		multiplier: 4,
		expected:   []int{16, 8},
	},
}

func TestFinalArrayStateAfterKMultOps(t *testing.T) {
	for _, tc := range finalArrayAfterKMultiplicationOpsTestCases {
		t.Run(fmt.Sprintf("getFinalState(nums: %v, k: %d, multiplier: %d)", tc.nums, tc.k, tc.multiplier), func(t *testing.T) {
			result := getFinalState(tc.nums, tc.k, tc.multiplier)
			assert.ElementsMatch(t, tc.expected, result)
		})
	}
}

func BenchmarkFinalArrayStateAfterKMultOps(b *testing.B) {
	if testing.Short() {
		b.Skip()
	}

	for b.Loop() {
		for _, tc := range finalArrayAfterKMultiplicationOpsTestCases {
			b.Run(fmt.Sprintf("getFinalState(nums: %v, k: %d, multiplier: %d)", tc.nums, tc.k, tc.multiplier), func(t *testing.B) {
				result := getFinalState(tc.nums, tc.k, tc.multiplier)
				assert.ElementsMatch(t, tc.expected, result)
			})
		}
	}
}
