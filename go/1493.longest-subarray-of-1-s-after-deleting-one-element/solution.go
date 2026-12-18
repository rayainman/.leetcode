package main

/*
 * @lc app=leetcode id=1493 lang=golang
 *
 * [1493] Longest Subarray of 1's After Deleting One Element
 */

// @lc code=start
func longestSubarray(nums []int) int {
	// [left,right] 至少一個0的合法區間

	zeroCnt := 0
	left := 0
	ans := 0

	for right := 0; right < len(nums); right++ {
		if nums[right] == 0 {
			zeroCnt++
		}

		for zeroCnt > 1 {
			if nums[left] == 0 {
				zeroCnt--
			}
			left++
		}

		ans = max(ans, right-left)
	}

	return ans
}

// @lc code=end

