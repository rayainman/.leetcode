package main

import (
	"math"
)

/*
 * @lc app=leetcode id=3795 lang=golang
 *
 * [3795] Minimum Subarray Length With Distinct Sum At Least K
 */

// @lc code=start
func minLength(nums []int, k int) int {

	// [left,right] >= k

	cnt := make(map[int]int)
	sum, l := 0, 0
	ans := math.MaxInt
	for r := 0; r < len(nums); r++ {
		add := nums[r]
		cnt[add]++
		if cnt[add] > 1 {
			continue
		}
		sum += add

		for sum >= k && l < len(nums) {
			ans = min(ans, r-l+1)
			remove := nums[l]

			if cnt[remove] == 1 {
				sum -= remove
			}
			cnt[remove]--
			l++
		}

	}

	if ans == math.MaxInt {
		return -1
	}

	return ans

}

// @lc code=end

