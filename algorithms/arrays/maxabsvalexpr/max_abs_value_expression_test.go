package maxabsvalexpr

import (
	"fmt"
	"testing"
)

type testCase struct {
	arr1     []int
	arr2     []int
	expected int
}

var testCases = []testCase{
	{[]int{1, 2, 3, 4}, []int{-1, 4, 5, 6}, 13},
	{[]int{1, -2, -5, 0, 10}, []int{0, -2, -1, -7, -4}, 20},
	{[]int{1, 4, -2, 3}, []int{2, -1, 3, -4}, 13},
	{[]int{1000000, -1000000}, []int{-1000000, 1000000}, 4000001},
	{[]int{7, 7, 7, 7, 7, 7}, []int{0, 0, 0, 0, 0, 0}, 5},
	{[]int{0, 1, 2, 3, 4, 5, 6, 7, 8}, []int{8, 7, 6, 5, 4, 3, 2, 1, 0}, 24},
	{[]int{1, 1, 1, 1, -1, -1, -1, -1}, []int{1, -1, 1, -1, 1, -1, 1, -1}, 11},
}

func TestMaxAbsoluteValueExpression(t *testing.T) {
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("maxAbsValExpr(%v, %v)", tc.arr1, tc.arr2), func(t *testing.T) {
			result := maxAbsValExpr(tc.arr1, tc.arr2)
			if result != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, result)
			}
		})
	}
}

func BenchmarkMaxAbsoluteValueExpression(b *testing.B) {
	if testing.Short() {
		b.Skip()
	}

	for _, tc := range testCases {
		b.Run(fmt.Sprintf("maxAbsValExpr(%v, %v)", tc.arr1, tc.arr2), func(b *testing.B) {
			for b.Loop() {
				maxAbsValExpr(tc.arr1, tc.arr2)
			}
		})
	}
}
