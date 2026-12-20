// Created by rayainman at 2026/12/20 18:16
// leetgo: dev
// https://leetcode.com/problems/maximum-product-pair-with-target-sum/

package main

import (
	"bufio"
	"fmt"
	"math"
	"os"

	. "github.com/j178/leetgo/testutils/go"
)

// @lc code=begin

func maxProductPair(nums []int, target int) []int {
	goal := make(map[int]int)
	product := math.MinInt
	ans := []int{-1, -1}

	// T : O(n)
	// S : O(U)
	for i, n := range nums {
		if p, ok := goal[target-n]; ok &&
			n*(target-n) > product && n != (target-n) {
			product = n * (target - n)
			if n > (target - n) {
				ans = []int{i, p}
			} else {
				ans = []int{p, i}
			}
		} else {
			goal[n] = i
		}
	}

	return ans
}

// @lc code=end

func main() {
	stdin := bufio.NewReader(os.Stdin)
	nums := Deserialize[[]int](ReadLine(stdin))
	target := Deserialize[int](ReadLine(stdin))
	ans := maxProductPair(nums, target)

	fmt.Println("\noutput:", Serialize(ans))
}
