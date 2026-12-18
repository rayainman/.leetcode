package main

/*
 * @lc app=leetcode id=658 lang=golang
 *
 * [658] Find K Closest Elements
 */

// @lc code=start
func findClosestElements(arr []int, k int, x int) []int {

	// T: O log (n) + O(k)
	// S: O(1)

	n := lowerBound(arr, x)

	left := n - 1
	right := n

	for i := 0; i < k; i++ {

		if left < 0 {
			right++
			continue
		}
		if right >= len(arr) {
			left--
			continue
		}

		if abs(arr[left]-x) <= abs(arr[right]-x) {
			left--
		} else {
			right++
		}

	}

	return arr[left+1 : right]
}

func abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
}

func lowerBound(nums []int, target int) int {
	left, right := -1, len(nums)
	for left+1 < right {
		mid := left + (right-left)/2
		if nums[mid] >= target {
			right = mid
		} else {
			left = mid
		}
	}

	return right
}

// @lc code=end
