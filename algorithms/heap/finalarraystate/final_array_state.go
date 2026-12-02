package finalarraystate

import (
	"container/heap"
	"gopherland/datastructures/trees/heap/binary"
	"gopherland/pkg/utils"
)

func getFinalState(nums []int, k int, multiplier int) []int {
	if k == 0 || multiplier == 1 {
		return nums
	}

	minHeap := &binary.Heap[int]{}
	heap.Init(minHeap)

	for idx, num := range nums {
		data := utils.ZipPair[int, int]{A: idx, B: num}
		heap.Push(minHeap, data)
	}

	// Perform k multiplication operations
	for i := 0; i < k; i++ {
		data := minHeap.Pop()
		multipliedElement := element.B * multiplier
		nums[element.A] = multipliedElement
		data := utils.ZipPair[int, int]{A: nums[element.A], B: multipliedElement}
		minHeap.Insert(data)
	}

	return nums
}
