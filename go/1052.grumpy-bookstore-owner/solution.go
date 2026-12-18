package main

/*
 * @lc app=leetcode id=1052 lang=golang
 *
 * [1052] Grumpy Bookstore Owner
 */

// @lc code=start
func maxSatisfied(customers []int, grumpy []int, minutes int) int {
	// 0846

	// 先找固定滿意的 base
	base := 0
	n := len(customers)
	for i := 0; i < n; i++ {
		if grumpy[i] == 0 {
			base += customers[i]
		}
	}
	// 基本滿意的
	ans := base
	// 找到連續 3 個 額外滿意的 只記錄 生氣日
	bonus := 0
	for i := 0; i < minutes; i++ {
		if grumpy[i] == 1 {
			bonus += customers[i]
		}
	}

	ans = base + bonus

	for i := minutes; i < n; i++ {
		if grumpy[i] == 1 {
			bonus += customers[i]
		}
		if grumpy[i-minutes] == 1 {
			bonus -= customers[i-minutes]
		}

		ans = max(ans, base+bonus)
	}

	return ans
}

// @lc code=end

