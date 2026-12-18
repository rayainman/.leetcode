package main

/*
 * @lc app=leetcode id=3794 lang=golang
 *
 * [3794] Reverse String Prefix
 */

// @lc code=start
func reversePrefix(s string, k int) string {

	bs := []byte(s)
	left, right := 0, k-1

	for left < right {
		bs[left], bs[right] = bs[right], bs[left]
		left++
		right--
	}

	return string(bs)
}

// @lc code=end

