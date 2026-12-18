package main

-/*
 * @lc app=leetcode id=904 lang=golang
 *
 * [904] Fruit Into Baskets
 */

// @lc code=start
func totalFruit(fruits []int) int {
    
	// [] 兩個數字的最長組合

	baskets := make(map[int]int)
	left,ans:=0,0

	for right:=0 ; right < len(fruits) ; right++ {

		baskets[fruits[right]]++

		for len(baskets) > 2 {	
			baskets[fruits[left]]--
			if baskets[fruits[left]] == 0 {
				delete(baskets,fruits[left])
			}
			left++
		}

		ans = max(ans, right-left+1)

	}

	return ans
}
// @lc code=end

