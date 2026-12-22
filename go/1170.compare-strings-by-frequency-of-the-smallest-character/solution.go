package main

import (
	"sort"
)

/*
 * @lc app=leetcode id=1170 lang=golang
 *
 * [1170] Compare Strings by Frequency of the Smallest Character
 */

// @lc code=start
func numSmallerByFrequency(queries []string, words []string) []int {

	// W = len(words)、Q = len(queries)、L 是字串長度,複雜度是

	// W*L + W log(W) + Q*L + Q log(W)
	// O(W)

	n := len(words)
	wordsInt := make([]int, n)
	ans := make([]int, len(queries))

	// W*L
	for i, word := range words { // W
		wordsInt[i] = f(word) //  L
	}

	sort.Ints(wordsInt) //  W log(W)

	// Q* L + Q* log(W)
	for i, q := range queries {
		ans[i] = n - lowerBounds(wordsInt, f(q)+1)
	}

	return ans

}

func lowerBounds(nums []int, target int) int {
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

// L
func f(s string) int {
	minChar := s[0]
	count := 0

	for i := 0; i < len(s); i++ {
		if s[i] < minChar {
			minChar = s[i]
			count = 1
		} else if s[i] == minChar {
			count++
		}
	}

	return count
}

// @lc code=end

