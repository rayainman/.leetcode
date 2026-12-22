package main

import (
	"container/heap"
)

/*
 * @lc app=leetcode id=295 lang=golang
 *
 * [295] Find Median from Data Stream
 */

// @lc code=start

type MaxHeap []int

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MaxHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *MaxHeap) Pop() interface{} {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

type MinHeap []int

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// Space O(n)
type MedianFinder struct {
	small MinHeap
	large MaxHeap
	size  int
}

func Constructor() MedianFinder {
	return MedianFinder{}
}

// O(log n )
func (this *MedianFinder) AddNum(num int) {

	this.size++

	heap.Push(&this.large, num)
	n := heap.Pop(&this.large).(int)

	heap.Push(&this.small, n)

	if len(this.small) > len(this.large) {
		n = heap.Pop(&this.small).(int)
		heap.Push(&this.large, n)
	}
}

// O(1)
func (this *MedianFinder) FindMedian() float64 {

	if this.size%2 == 0 {
		return (float64(this.small[0]) + float64(this.large[0])) / 2.0
	}

	return float64(this.large[0])

}

/**
 * Your MedianFinder object will be instantiated and called as such:
 * obj := Constructor();
 * obj.AddNum(num);
 * param_2 := obj.FindMedian();
 */
// @lc code=end

