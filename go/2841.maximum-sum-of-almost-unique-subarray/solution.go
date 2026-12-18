package main

/*
 * @lc app=leetcode id=2841 lang=golang
 *
 * [2841] Maximum Sum of Almost Unique Subarray
 */

// @lc code=start
func maxSum(nums []int, m int, k int) int64 {

	// [L,R] window k 裡面 至少 m 種數字
	// 找出 sum (window) 最大值
	// nums 1 <= nums[i] <= 100000000

	// Time: O(n)
	// Space: O(k)（最壞情況每個元素都不同）
	counter := make(map[int]int)
	sum := int64(0)
	for i := 0; i < k; i++ {
		counter[nums[i]]++
		sum += int64(nums[i])
	}

	// fmt.Print(sum)
	ans := int64(0)

	if len(counter) >= m {
		ans = max(ans, sum)
	}

	for i := k; i < len(nums); i++ {
		sum += int64(nums[i])
		sum -= int64(nums[i-k])
		counter[nums[i]]++
		counter[nums[i-k]]--
		if counter[nums[i-k]] == 0 {
			delete(counter, nums[i-k])
		}

		if len(counter) >= m {
			ans = max(ans, sum)
		}
	}

	return ans
}

// @lc code=end

