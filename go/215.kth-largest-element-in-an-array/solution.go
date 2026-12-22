package main

import (
	"container/heap"
)

/*
 * @lc app=leetcode id=215 lang=golang
 *
 * [215] Kth Largest Element in an Array
 */

// @lc code=start

type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // > 最大堆積
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func findKthLargest(nums []int, k int) int {

	// Time Comp O(klogk) + O(n) = O(n log k)
	// Space Comp O(k)

	h := &IntHeap{}

	// O (k log k)
	for i := 0; i < k; i++ {
		heap.Push(h, nums[i]) // O( log k)
	}

	// O(n-k) * O(log k)= O (n)
	for i := k; i < len(nums); i++ {
		if nums[i] > (*h)[0] {
			// heap.Pop(h)  O(log k)
			// heap.Push(h, nums[i]) O(log k)
			(*h)[0] = nums[i]
			heap.Fix(h, 0)
		}
	}

	return (*h)[0]
}

// @lc code=end

