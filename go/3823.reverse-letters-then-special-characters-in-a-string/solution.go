package main

/*
 * @lc app=leetcode id=3823 lang=golang
 *
 * [3823] Reverse Letters Then Special Characters in a String
 */

// @lc code=start
func reverseByType(s string) string {
	rs := []rune(s)
	n := len(rs)

	letter := n - 1
	special := n - 1

	for i := 0; i < n; i++ {
		if isLetter(rs[i]) {
			for letter > i && !isLetter(rs[letter]) {
				letter--
			}

			if letter <= i {
				continue
			}

			rs[i], rs[letter] = rs[letter], rs[i]
			letter--
		} else {
			for special > i && isLetter(rs[special]) {
				special--
			}

			if special <= i {
				continue
			}

			rs[i], rs[special] = rs[special], rs[i]
			special--
		}
	}

	return string(rs)
}

func isLetter(c rune) bool {
	return c >= 'a' && c <= 'z'
}

// @lc code=end

