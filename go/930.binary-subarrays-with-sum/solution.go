package main

/*
 * @lc app=leetcode id=930 lang=golang
 *
 * [930] Binary Subarrays With Sum
 */

// @lc code=start
func numSubarraysWithSum(nums []int, goal int) int {

	return solve(nums, goal) - solve(nums, goal+1)
}

func solve(nums []int, goal int) int {
	ones := 0
	left := 0
	ret := 0
	for right := 0; right < len(nums); right++ {

		if nums[right] == 1 {
			ones++
		}

		for ones > goal-1 && left <= right {
			ret += len(nums) - right
			if nums[left] == 1 {
				ones--
			}
			left++
		}
	}

	return ret

}

// @lc code=end

