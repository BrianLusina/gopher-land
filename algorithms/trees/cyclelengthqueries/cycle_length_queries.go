package cyclelengthqueries

func cycleLengthQueries(n int, queries [][]int) []int {
	result := []int{}

	// Process each query
	for _, query := range queries {
		nodeA, nodeB := query[0], query[1]
		// Initialize cycle length (starts at 1 for the direct edge between a and b)
		cycleLength := 1
		// Find the lowest common ancestor (LCA) by moving up the tree
		// In a complete binary tree, parent of node x is x/2 (or x >> 1)
		for nodeA != nodeB {
			if nodeA > nodeB {
				// Move nodeA up to its parent
				nodeA >>= 1 // Equivalent to nodeB = nodeB / 2
			} else {
				// Move nodeB up to its parent
				nodeB >>= 1 // Equivalent to nodeB = nodeB / 2
			}
			// Increment cycle length for each step taken
			cycleLength++
		}
		// Store the cycle length for this query
		result = append(result, cycleLength)
	}

	return result
}
