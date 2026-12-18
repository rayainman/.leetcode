package main

/*
 * @lc app=leetcode id=1004 lang=golang
 *
 * [1004] Max Consecutive Ones III
 */

// @lc code=start
func longestOnes(nums []int, k int) int {

	l, ans := 0, 0
	cnt := make(map[int]int)

	for r := 0; r < len(nums); r++ {
		add := nums[r]
		cnt[add]++

		for cnt[0] > k {
			remove := nums[l]
			cnt[remove]--
			l++
		}

		ans = max(ans, r-l+1)
	}

	return ans
}

// @lc code=end

