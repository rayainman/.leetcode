package main

/*
 * @lc app=leetcode id=1011 lang=golang
 *
 * [1011] Capacity To Ship Packages Within D Days
 */

// @lc code=start
func shipWithinDays(weights []int, days int) int {
	// 16:35 開始
	// 17:05 結束

	// 計算最小和最大運輸能力
	minCap := 0
	maxCap := 0
	for _, w := range weights {
		if w > minCap {
			minCap = w
		}
		maxCap += w
	}

	// 使用二分搜尋找出最小可行運輸能力
	for minCap < maxCap {
		midCap := (minCap + maxCap) / 2
		daysNeeded := 1
		currentLoad := 0
		for _, w := range weights {
			if currentLoad+w > midCap {
				daysNeeded++
				currentLoad = 0
			}
			currentLoad += w
		}
		if daysNeeded > days {
			minCap = midCap + 1
		} else {
			maxCap = midCap
		}
	}

	return minCap

}

// @lc code=end

