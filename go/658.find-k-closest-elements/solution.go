package main

/*
 * @lc app=leetcode id=658 lang=golang
 *
 * [658] Find K Closest Elements
 */

// @lc code=start
func findClosestElements(arr []int, k int, x int) []int {

	// T: O log (n) + O(k)
	// S: O(1)

	left, right := -1, len(arr)-k
	for left+1 < right {
		mid := left + (right-left)/2
		if x-arr[mid] <= arr[mid+k]-x {
			right = mid
		} else {
			left = mid
		}
	}

	return arr[right : right+k]
}

func abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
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
