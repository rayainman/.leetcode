package main

/*
 * @lc app=leetcode id=1287 lang=golang
 *
 * [1287] Element Appearing More Than 25% In Sorted Array
 */

// @lc code=start
func findSpecialInteger(arr []int) int {
	// 並定存在於 n/4 , n/2 , 3n/4 其中一個點
	n := len(arr)
	candidate := []int{arr[n/4], arr[n/2], arr[3*n/4]}

	for _, c := range candidate {
		i := lowerBound(arr, c)
		j := lowerBound(arr, c+1) - 1

		count := j - i + 1
		if count*4 > n {
			return c
		}
	}

	return candidate[0]
}

func lowerBound(nums []int, target int) int {
	left, right := -1, len(nums)

	for left+1 < right {
		mid := left + (right-left)/2
		if nums[mid] >= target {
			right = mid
		} else {
			left = mid
		}
	}

	return right
}

// @lc code=end

