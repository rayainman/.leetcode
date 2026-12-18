package main

/*
 * @lc app=leetcode id=1 lang=golang
 *
 * [1] Two Sum
 */

// @lc code=start
func twoSum(nums []int, target int) []int {

	exist := make(map[int]int)

	for i := 0; i < len(nums); i++ {
		need := target - nums[i]

		if j, ok := exist[nums[i]]; ok {
			return []int{j, i}
		}

		exist[need] = i
	}

	return []int{}
}

// @lc code=end

