package main

/*
 * @lc app=leetcode id=1423 lang=golang
 *
 * [1423] Maximum Points You Can Obtain from Cards
 */

// @lc code=start
func maxScore(cardPoints []int, k int) int {
	// 0815
	// 從左或右一次拿一張從 K 張

	// 先拿正K張

	// O(k)
	n := len(cardPoints)

	sum := 0

	for i := 0; i < k; i++ {
		sum += cardPoints[i]
	}

	ans := sum
	// 換拿負 k 張 並且把 正放回去
	// O(k)
	for i, j := n-1, k-1; j >= 0; i, j = i-1, j-1 {
		sum += cardPoints[i]
		sum -= cardPoints[j]

		ans = max(ans, sum)
	}

	return ans

}

// @lc code=end

