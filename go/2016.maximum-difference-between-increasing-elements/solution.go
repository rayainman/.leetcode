// Created by rayainman at 2026/12/20 20:15
// leetgo: dev
// https://leetcode.com/problems/maximum-difference-between-increasing-elements/

package main

import (
	"bufio"
	"fmt"
	"os"

	. "github.com/j178/leetgo/testutils/go"
)

// @lc code=begin

func maximumDifference(nums []int) int {
	diff := -1
	lo := nums[0]

	// T: O(n)

	for i := 1; i < len(nums); i++ {
		if nums[i] <= lo {
			lo = nums[i]
			continue
		}
		diff = max(diff, nums[i]-lo)
	}

	return diff
}

// @lc code=end

func main() {
	stdin := bufio.NewReader(os.Stdin)
	nums := Deserialize[[]int](ReadLine(stdin))
	ans := maximumDifference(nums)

	fmt.Println("\noutput:", Serialize(ans))
}
