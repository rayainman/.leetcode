package main

/*
 * @lc app=leetcode id=2379 lang=golang
 *
 * [2379] Minimum Recolors to Get K Consecutive Black Blocks
 */

// @lc code=start
func minimumRecolors(blocks string, k int) int {
	// 找個 [L,R] 裡面 W 最少的
	// Time Comp O(n)
	// Space Comp O(n)

	rs := []rune(blocks)
	color := make(map[rune]int)

	n := len(rs)

	for i := 0; i < k; i++ {
		color[rs[i]]++
	}

	minNum := color['W']

	for i := k; i < n; i++ {

		color[rs[i]]++
		color[rs[i-k]]--

		if color['W'] == 0 {
			return 0
		}

		if color['W'] < minNum {
			minNum = color['W']
		}
	}

	return minNum
}

// @lc code=end

