package main

/*
 * @lc app=leetcode id=977 lang=golang
 *
 * [977] Squares of a Sorted Array
 */

// @lc code=start
func sortedSquares(nums []int) []int {

	n := len(nums)
	ret := make([]int, n)
	left := 0
	right := n - 1
	for i := n - 1; i >= 0; i-- {
		s1 := nums[left] * nums[left]
		s2 := nums[right] * nums[right]

		if s1 >= s2 {
			ret[i] = s1
			left++
		} else {
			ret[i] = s2
			right--
		}
	}

	return ret
}

// @lc code=end

