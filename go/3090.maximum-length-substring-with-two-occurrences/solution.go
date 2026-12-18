package main

/*
 * @lc app=leetcode id=3090 lang=golang
 *
 * [3090] Maximum Length Substring With Two Occurrences
 */

// @lc code=start
func maximumLengthSubstring(s string) int {

	rs := []rune(s)

	left, ans := 0, 0

	cnt := make(map[rune]int)

	for right, ch := range rs {

		cnt[ch]++

		for cnt[ch] > 2 {
			c := rs[left]
			cnt[c]--
			left++
		}

		ans = max(ans, right-left+1)

	}

	return ans

}

// @lc code=end

