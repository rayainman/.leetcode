// Created by rayainman at 2026/12/20 20:35
// leetgo: dev
// https://leetcode.com/problems/maximum-distance-in-arrays/

package main

import (
	"bufio"
	"fmt"
	"os"

	. "github.com/j178/leetgo/testutils/go"
)

// @lc code=begin

func maxDistance(arrays [][]int) int {
	lo := arrays[0][0]
	hi := arrays[len(arrays)-1][len(arrays[len(arrays)-1])]
}

func abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
}

// @lc code=end

func main() {
	stdin := bufio.NewReader(os.Stdin)
	arrays := Deserialize[[][]int](ReadLine(stdin))
	ans := maxDistance(arrays)

	fmt.Println("\noutput:", Serialize(ans))
}
