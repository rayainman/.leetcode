package main

/*
 * @lc app=leetcode id=3258 lang=golang
 *
 * [3258] Count Substrings That Satisfy K-Constraint I
 */

// @lc code=start
func countKConstraintSubstrings(s string, k int) int {

	zeros, ones := 0, 0
	l, ans := 0, 0

	for r := 0; r < len(s); r++ {
		if s[r] == '1' {
			ones++
		} else {
			zeros++
		}

		for ones > k && zeros > k {
			if s[l] == '1' {
				ones--
			} else {
				zeros--
			}

			l++
		}

		ans += (r - l + 1)
	}

	return ans
}

// @lc code=end

