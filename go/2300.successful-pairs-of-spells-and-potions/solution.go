package main

import (
	"sort"
)

/*
 * @lc app=leetcode id=2300 lang=golang
 *
 * [2300] Successful Pairs of Spells and Potions
 */

// @lc code=start
func successfulPairs(spells []int, potions []int, success int64) []int {

	// T : M log(M) + N * log(M)
	// S : O(1)

	m := len(potions)
	n := len(spells)
	ans := make([]int, n)
	sort.Ints(potions)
	// n * log m
	for i, s := range spells {
		target := int(success-1)/s + 1
		// 最小的 p,使 s*p >= success
		// 向上取整數 (a-1)/b + 1
		index := lowerBound(potions, target)
		ans[i] = m - index
	}

	// 	p ≥ success / s  (p 是整數)
	// ⇔ p ≥ ⌈success / s⌉
	// ⌈a / b⌉ = (a - 1) / b + 1   (a ≥ 1,整數除法)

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

// @lc code=end

