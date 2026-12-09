package maxabsvalexpr

import "math"

func maxAbsValExpr(arr1 []int, arr2 []int) int {
	// Direction coefficients for the 4 cases of removing absolute values
	// Each pair (dirs[k], dirs[k+1]) represents coefficients for arr1 and arr2
	directionCoefficients := []int{1, -1, -1, 1, 1}
	// Track the maximum result across all cases
	maxResult := -math.MaxInt

	// Iterate through 4 different sign combinations
	// These correspond to the 4 ways to remove absolute values from the expression
	for caseIdx := 0; caseIdx < 4; caseIdx++ {
		// Get coefficients for current case
		coefficientA := directionCoefficients[caseIdx]
		coefficientB := directionCoefficients[caseIdx+1]

		// Track maximum and minimum values for current case
		maxValue := -math.MaxInt
		minValue := math.MaxInt

		// Process each element in the array
		for i := 0; i < len(arr1); i++ {
			value1 := arr1[i]
			value2 := arr2[i]

			// Calculate the expression based on current coefficients
			currentCombination := coefficientA*value1 + coefficientB*value2 + i

			// Update maximum and minimum values seen so far
			maxValue = max(maxValue, currentCombination)
			minValue = min(minValue, currentCombination)

			// Update the overall maximum result
			// The difference (max - min) gives us the maximum absolute expression value
			maxResult = max(maxResult, maxValue-minValue)
		}
	}

	return maxResult
}
