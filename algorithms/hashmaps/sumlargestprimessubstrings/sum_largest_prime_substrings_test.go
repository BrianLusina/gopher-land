package sumlargestprimessubstrings

import (
	"fmt"
	"testing"
)

type testCase struct {
	s        string
	expected int
}

var testCases = []testCase{
	{"", 0},
	{"12234", 1469},
	{"111", 11},
	{"24680", 2},
	{"235711", 11639},
	{"9081726354", 287},
	{"1000000000", 0},
	{"3141592653", 1920971},
}

func TestSumOfLargestPrimes(t *testing.T) {
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("sumOfLargestPrimes(%s)", tc.s), func(t *testing.T) {
			result := sumOfLargestPrimes(tc.s)
			if result != tc.expected {
				t.Errorf("For input '%s', expected %d, got %d", tc.s, tc.expected, result)
			}
		})
	}
}

func BenchmarkSumOfLargestPrimes(b *testing.B) {
	if testing.Short() {
		b.Skip()
	}

	for b.Loop() {
		for _, tc := range testCases {
			b.Run(fmt.Sprintf("sumOfLargestPrimes(%s)", tc.s), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					sumOfLargestPrimes(tc.s)
				}
			})
		}
	}
}
