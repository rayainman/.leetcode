package main

/*
 * @lc app=leetcode id=3679 lang=golang
 *
 * [3679]  Minimum Discards to Balance Inventory
 */

// @lc code=start
func minArrivalsToDiscard(arrivals []int, w int, m int) int {

	// m :
	// 最少丟棄次數
	// 要考慮的天數是 [i-w,i]

	freq := make(map[int]int) // 物品有幾個 >= m 要拋棄
	kept := make([]bool, len(arrivals))
	// // 只有到的那天可以丟 // 不再窗口內的也算是丟掉 但不計數
	ans := 0

	for i, kind := range arrivals {

		if i >= w && kept[i-w] {
			out := arrivals[i-w]
			if freq[out] > 0 {
				freq[out]--
			}
		}

		if freq[kind] >= m {
			ans++
			continue
		}

		kept[i] = true
		freq[kind]++
	}

	return ans
}

// @lc code=end

