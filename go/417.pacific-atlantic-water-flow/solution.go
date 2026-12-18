package main

/*
 * @lc app=leetcode id=417 lang=golang
 *
 * [417] Pacific Atlantic Water Flow
 */

// @lc code=start

func pacificAtlantic(heights [][]int) [][]int {
	rows := len(heights)
	cols := len(heights[0])

	pai := make([][]bool, rows)
	alt := make([][]bool, rows)

	for i := 0; i < rows; i++ {
		pai[i] = make([]bool, cols)
		alt[i] = make([]bool, cols)
	}

	// Pacific
	for row := 0; row < rows; row++ {
		dfs(pai, heights, row, 0)
	}

	for col := 0; col < cols; col++ {
		dfs(pai, heights, 0, col)
	}

	// Atlantic
	for row := 0; row < rows; row++ {
		dfs(alt, heights, row, cols-1)
	}

	for col := 0; col < cols; col++ {
		dfs(alt, heights, rows-1, col)
	}

	ans := [][]int{}

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if pai[row][col] && alt[row][col] {
				ans = append(ans, []int{row, col})
			}
		}
	}

	return ans
}

// Time 最糟糕全部都要填上 O(row size* col size)
// Space 最糟糕全部走一次 O(row size* col size)
// 從海洋往探索到的了都是海洋
func dfs(ocean [][]bool, heights [][]int, row int, col int) {

	if row < 0 || row >= len(heights) ||
		col < 0 || col >= len(heights[0]) ||
		ocean[row][col] {
		return
	}

	ocean[row][col] = true

	if row < len(heights)-1 &&
		heights[row+1][col] >= heights[row][col] {
		dfs(ocean, heights, row+1, col)
	}

	if row > 0 &&
		heights[row-1][col] >= heights[row][col] {
		dfs(ocean, heights, row-1, col)
	}

	if col < len(heights[0])-1 &&
		heights[row][col+1] >= heights[row][col] {
		dfs(ocean, heights, row, col+1)
	}

	if col > 0 &&
		heights[row][col-1] >= heights[row][col] {
		dfs(ocean, heights, row, col-1)
	}
}

// @lc code=end

