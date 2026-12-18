package main

/*
 * @lc app=leetcode id=200 lang=golang
 *
 * [200] Number of Islands
 */

// @lc code=start
func numIslands(grid [][]byte) int {

	nums := 0
	// grid[m][n]
	// O(m * n)
	// 每一格最多五次外層一次dfs 上下左右都可能進一次
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[i]); j++ {
			if grid[i][j] == '1' {
				dfs(grid, i, j)
				nums++
			}
		}
	}

	return nums
}

// space O(m * n) // 最糟情況是全部要走一次
func dfs(grid [][]byte, x, y int) {

	if x >= len(grid) || x < 0 || y >= len(grid[x]) ||
		y < 0 || grid[x][y] == '0' {
		return
	}

	grid[x][y] = '0'

	dfs(grid, x+1, y)
	dfs(grid, x-1, y)
	dfs(grid, x, y+1)
	dfs(grid, x, y-1)

}

// @lc code=end

