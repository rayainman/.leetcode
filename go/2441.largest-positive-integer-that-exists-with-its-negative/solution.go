package main

/*
 * @lc app=leetcode id=2441 lang=golang
 *
 * [2441] Largest Positive Integer That Exists With Its Negative
 */

// @lc code=start
func findMaxK(nums []int) int {
	seen := make(map[int]bool)
	ans := -1

	// T: O(N)
	// S: O(U)
	for _, n := range nums {
		if seen[-n] {
			ans = max(ans, abs(n))
		}
		seen[n] = true

	}

	return ans
}

func abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
}

// @lc code=end

