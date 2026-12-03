package sumlargestprimessubstrings

import (
	"gopherland/math/primes"
	"sort"
)

func sumOfLargestPrimes(s string) int {
	uniquePrimes := make(map[int]bool)
	n := len(s)

	// Iterate through all possible substrings of the input string.
	for startIndex := 0; startIndex < n; startIndex++ {
		currentNum := 0
		for endIndex := startIndex; endIndex < n; endIndex++ {
			currentNum = currentNum*10 + int(s[endIndex]-'0')
			// Check if the current number is prime.
			if primes.IsPrime(currentNum) {
				if _, ok := uniquePrimes[currentNum]; !ok {
					uniquePrimes[currentNum] = true
				}
			}
		}
	}

	// sort the primes and return the sum of the largest three primes found.
	largestPrimes := make([]int, 0, len(uniquePrimes))
	for prime := range uniquePrimes {
		largestPrimes = append(largestPrimes, prime)
	}

	// Sort the slice of unique primes in descending order.
	sort.Sort(sort.Reverse(sort.IntSlice(largestPrimes)))

	// Calculate the sum of the largest three primes.
	sum := 0
	for i := 0; i < len(largestPrimes) && i < 3; i++ {
		sum += largestPrimes[i]
	}

	return sum
}
