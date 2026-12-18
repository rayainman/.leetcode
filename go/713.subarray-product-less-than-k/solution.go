package main

/*
 * @lc app=leetcode id=713 lang=golang
 *
 * [713] Subarray Product Less Than K
 */

// @lc code=start
func numSubarrayProductLessThanK(nums []int, k int) int {

	product := int64(1)
	ans := 0
	l := 0

	if k <= 1 {
		return 0
	}

	for r := 0; r < len(nums); r++ {
		add := nums[r]
		product *= int64(add)

		for product >= int64(k) {
			remove := nums[l]
			product /= int64(remove)
			l++
		}

		ans += (r - l + 1)

	}

	return ans

}

// @lc code=end

