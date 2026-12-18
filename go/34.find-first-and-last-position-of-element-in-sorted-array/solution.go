package main

/*
 * @lc app=leetcode id=34 lang=golang
 *
 * [34] Find First and Last Position of Element in Sorted Array
 */

// @lc code=start
func searchRange(nums []int, target int) []int {

	// Time Comp : O(log n)
	// Space : O(1)

	front := lowerBound(nums, target)

	if front >= len(nums) || nums[front] != target {
		return []int{-1, -1}
	}

	end := lowerBound(nums, target+1) - 1

	return []int{front, end}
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

