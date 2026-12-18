package main

/*
 * @lc app=leetcode id=1695 lang=golang
 *
 * [1695] Maximum Erasure Value
 */

// @lc code=start
func maximumUniqueSubarray(nums []int) int {

	// [left,right] 最多不同元素
	site := make(map[int]int)
	left := 0
	sum := 0
	ans := 0
	for right := 0; right < len(nums); right++ {

		add := nums[right]
		sum += add
		site[add]++

		for site[add] > 1 {
			remove := nums[left]
			site[remove]--
			sum -= remove
			left++
		}

		ans = max(ans, sum)

	}

	return ans
}

// @lc code=end

