package main

import (
	"sort"
)

/*
 * @lc app=leetcode id=3634 lang=golang
 *
 * [3634] Minimum Removals to Balance Array
 */

// @lc code=start
func minRemoval(nums []int, k int) int {
	sort.Ints(nums)

	left := 0
	minNum := nums[0]
	maxNum := nums[0]
	maxLength := 0
	for right := 0; right < len(nums); right++ {

		maxNum = max(maxNum, nums[right])

		for minNum*k < maxNum {
			left++
			minNum = nums[left]
		}

		maxLength = max(maxLength, right-left+1)
	}

	return len(nums) - maxLength
}

// @lc code=end

