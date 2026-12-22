package main

import (
	"sort"
)

/*
 * @lc app=leetcode id=1385 lang=golang
 *
 * [1385] Find the Distance Value Between Two Arrays
 */

// @lc code=start
func findTheDistanceValue(arr1 []int, arr2 []int, d int) int {

	sort.Ints(arr2)

	ans := 0

	// Time Comp (m + n)(log n)

	for _, num := range arr1 {

		index := lowerBound(arr2, num)

		if index == len(arr2) {
			index = index - 1
		}

		n2 := arr2[index]

		if index > 0 {
			if abs(arr2[index-1]-num) < abs(n2-num) {
				n2 = arr2[index-1]
			}
		}

		if abs(num-n2) > d {
			ans++
		}
	}

	return ans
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

func abs(n int) int {
	if n < 0 {
		return n * (-1)
	}

	return n
}

// @lc code=end

