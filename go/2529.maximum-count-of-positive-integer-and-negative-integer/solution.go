package main

/*
 * @lc app=leetcode id=2529 lang=golang
 *
 * [2529] Maximum Count of Positive Integer and Negative Integer
 */

// @lc code=start
func maximumCount(nums []int) int {

	// Time Comp : O(log n)
	// Space : O(1)

	n := len(nums)

	positive := lowerBound(nums, 1)

	pos := n - positive

	zero := lowerBound(nums, 0)

	neg := zero

	return max(pos, neg)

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

