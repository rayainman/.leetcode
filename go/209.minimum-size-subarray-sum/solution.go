package main

import (
	"math"
)

/*
 * @lc app=leetcode id=209 lang=golang
 *
 * [209] Minimum Size Subarray Sum
 */

// @lc code=start
func minSubArrayLen(target int, nums []int) int {

	l := 0
	ans := math.MaxInt
	sum := 0

	//[1,2,3,4,5]
	for r := 0; r < len(nums); r++ {
		add := nums[r]
		sum += add

		for sum >= target {
			ans = min(ans, r-l+1)
			remove := nums[l]
			sum -= remove
			l++
		}

	}

	if ans == math.MaxInt {
		ans = 0
	}

	return ans
}

// @lc code=end

