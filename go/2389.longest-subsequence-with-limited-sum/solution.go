package main

import (
	"sort"
)

/*
 * @lc app=leetcode id=2389 lang=golang
 *
 * [2389] Longest Subsequence With Limited Sum
 */

// @lc code=start
func answerQueries(nums []int, queries []int) []int {

	// T: n log (n) + n + q log( n)
	// S: O(1)

	sort.Ints(nums)

	for i := 1; i < len(nums); i++ {
		nums[i] = nums[i] + nums[i-1]
	}

	ans := make([]int, len(queries))

	for i, q := range queries {
		ans[i] = lowerBound(nums, q+1)
	}

	return ans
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

