package main

/*
 * @lc app=leetcode id=1208 lang=golang
 *
 * [1208] Get Equal Substrings Within Budget
 */

// @lc code=start
func equalSubstring(s string, t string, maxCost int) int {

	// 找到最長的連續 0 預算是 maxCost
	cost := 0
	ans := 0
	left := 0

	for right := 0; right < len(s); right++ {
		cost += abs(int(t[right]) - int(s[right]))

		for cost > maxCost {
			cost = cost - abs(int(t[left])-int(s[left]))
			left++
		}

		ans = max(ans, right-left+1)
	}

	return ans
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// @lc code=end

