package increasingtriplets

import (
	"fmt"
	"testing"
)

type testCase struct {
	nums     []int
	expected bool
}

var increasingTripletTestCases = []testCase{
	{
		nums:     []int{1, 2, 3, 4, 5},
		expected: true,
	},
	{
		nums:     []int{5, 4, 3, 2, 1},
		expected: false,
	},
	{
		nums:     []int{2, 1, 5, 0, 4, 6},
		expected: true,
	},
}

func TestIncreasingTriplet(t *testing.T) {
	for _, tc := range increasingTripletTestCases {
		t.Run(fmt.Sprintf("nums=%v", tc.nums), func(t *testing.T) {
			result := increasingTriplet(tc.nums)
			if result != tc.expected {
				t.Errorf("Expected %v, but got %v", tc.expected, result)
			}
		})
	}
}

func BenchmarkIncreasingTriplet(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping benchmark in short mode.")
	}
	for _, tc := range increasingTripletTestCases {
		b.Run(fmt.Sprintf("nums=%v", tc.nums), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				increasingTriplet(tc.nums)
			}
		})
	}
}
