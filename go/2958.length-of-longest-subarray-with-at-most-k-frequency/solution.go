package main

/*
 * @lc app=leetcode id=2958 lang=golang
 *
 * [2958] Length of Longest Subarray With at Most K Frequency
 */

// @lc code=start
func maxSubarrayLength(nums []int, k int) int {

	// [left,right] 每個數字最多出現 k 次

	left := 0
	ans := 0
	cnt := make(map[int]int)
	for r := 0; r < len(nums); r++ {
		add := nums[r]
		cnt[add]++
		for cnt[add] > k {
			remove := nums[left]
			cnt[remove]--
			left++
		}

		ans = max(ans, r-left+1)

	}

	return ans

}

// @lc code=end

