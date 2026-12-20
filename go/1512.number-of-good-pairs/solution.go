package main

/*
 * @lc app=leetcode id=1512 lang=golang
 *
 * [1512] Number of Good Pairs
 */

// @lc code=start
func numIdenticalPairs(nums []int) int {
	ans := 0
	cnt := make(map[int]int)

	// T : O(n)
	// S : O(U)

	for _, n := range nums {
		ans += cnt[n]
		cnt[n]++
	}

	return ans
}

// @lc code=end

