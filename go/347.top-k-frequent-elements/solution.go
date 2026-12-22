package main

import (
	"container/heap"
)

/*
 * @lc app=leetcode id=347 lang=golang
 *
 * [347] Top K Frequent Elements
 */

// @lc code=start

type Pair struct {
	num   int
	count int
}
type IntHeap []Pair

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i].count < h[j].count } // > 最大堆積
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x interface{}) {
	*h = append(*h, x.(Pair))
}

func (h *IntHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int)

	// Time O(n) + O(mlogk)
	// Space O(m)

	// Time O(n)
	// Space O(m)
	for _, num := range nums {
		counts[num]++ //
	}

	h := &IntHeap{}
	heap.Init(h)

	// Time O(mlogk)
	for num, freq := range counts {
		heap.Push(h, Pair{num, freq})
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	res := make([]int, h.Len())
	for i := len(res) - 1; i >= 0; i-- {
		res[i] = heap.Pop(h).(Pair).num
	}
	return res
}

// @lc code=end

