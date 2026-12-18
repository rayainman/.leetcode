package main

/*
 * @lc app=leetcode id=2904 lang=golang
 *
 * [2904] Shortest and Lexicographically Smallest Beautiful String
 */

// @lc code=start
func shortestBeautifulSubstring(s string, k int) string {

	ones := 0
	l := 0
	ans := ""

	// Time O(n^2)

	// O(n)
	for r := 0; r < len(s); r++ {
		add := s[r]
		if add == '1' {
			ones++
		}

		for ones >= k {
			if ones == k {
				cur := s[l : r+1] // O(n)

				if ans == "" || len(cur) < len(ans) || (len(cur) == len(ans) && cur < ans) {
					ans = cur
				}
			}

			if s[l] == '1' {
				ones--
			}
			l++
		}

	}

	return ans

}

// @lc code=end

