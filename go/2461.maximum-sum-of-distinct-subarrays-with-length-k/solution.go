package main

/*
 * @lc app=leetcode id=2461 lang=golang
 *
 * [2461] Maximum Sum of Distinct Subarrays With Length K
 */

// @lc code=start
func maximumSubarraySum(nums []int, k int) int64 {
	// [left,right]  不重複數組的最大值

	n := len(nums)
	sum := int64(0)
	dup := 0

	cnt := make(map[int]int)
	for i := 0; i < k; i++ {
		cnt[nums[i]]++
		if cnt[nums[i]] == 2 {
			dup++
		}
		sum += int64(nums[i])
	}

	ans := int64(0)
	if dup == 0 {
		ans = sum
	}

	for i := k; i < n; i++ {
		add := nums[i]
		remove := nums[i-k]

		sum += int64(add) - int64(remove)

		cnt[add]++

		if cnt[add] == 2 {
			dup++
		}

		if cnt[remove] == 2 {
			dup--
		}

		cnt[remove]--

		if dup == 0 {
			ans = max(ans, sum)
		}
	}

	return ans
}

// @lc code=end

