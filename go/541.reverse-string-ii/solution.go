package main

/*
 * @lc app=leetcode id=541 lang=golang
 *
 * [541] Reverse String II
 */

// @lc code=start
func reverseStr(s string, k int) string {

	bs := []byte(s)
	i := 0
	for i = 0; i < len(bs); i = i + 2*k {

		left := i
		right := (i + k) - 1
		if right >= len(bs) || i >= len(bs) {
			break
		}

		for left < right {
			bs[left], bs[right] = bs[right], bs[left]
			left++
			right--
		}

	}

	right := len(s) - 1

	for i < right {
		bs[i], bs[right] = bs[right], bs[i]
		i++
		right--
	}

	return string(bs)

}

// @lc code=end

