package main

/*
 * @lc app=leetcode id=1358 lang=golang
 *
 * [1358] Number of Substrings Containing All Three Characters
 */

// @lc code=start
func numberOfSubstrings(s string) int {

	as, bs, cs := 0, 0, 0
	ans := 0
	l := 0
	for r := 0; r < len(s); r++ {
		switch s[r] {
		case 'a':
			as++
		case 'b':
			bs++
		case 'c':
			cs++
		}

		for as > 0 && bs > 0 && cs > 0 {
			ans += len(s) - r

			switch s[l] {
			case 'a':
				as--
			case 'b':
				bs--
			case 'c':
				cs--
			}

			l++
		}
	}

	return ans

}

// @lc code=end

