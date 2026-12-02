package increasingtriplets

import "math"

// increasingTriplet checks if there exists a triplet (i, j, k) such that i < j < k and nums[i] < nums[j] < nums[k].
func increasingTriplet(nums []int) bool {
	// If the length of the input array is less than 3, it's impossible to have a triplet.
	if len(nums) < 3 {
		return false
	}

	// Initialize two variables to track the smallest and second smallest numbers found so far.
	minimum := math.MaxInt32
	middle := math.MaxInt32

	// Iterate through the array to find the increasing triplet.
	for _, currentNumber := range nums {

		// If the current number is greater than the second smallest number (middle), we have found a triplet.
		// This means we have found three numbers in increasing order: minimum < middle < currentNumber.
		if currentNumber > middle {
			return true
		}

		// If the current number is less than or equal to the smallest number (minimum), update minimum.
		// Otherwise, update middle to the current number.
		if currentNumber <= minimum {
			minimum = currentNumber
		} else {
			middle = currentNumber
		}
	}

	// If we finish iterating through the array without finding a triplet, return false.
	return false
}
