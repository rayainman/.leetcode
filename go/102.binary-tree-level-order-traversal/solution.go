package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
 * @lc app=leetcode id=102 lang=golang
 *
 * [102] Binary Tree Level Order Traversal
 */

// @lc code=start
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func levelOrder(root *TreeNode) [][]int {
    
	panic("TODO")
}

// 先口述兩件事再寫:
// 1. BFS 用什麼資料結構?為什麼不是 stack?
// 2. 怎麼知道「一層到哪裡結束」?(不要加額外的標記節點。想想每輪開始時 queue 裡有什麼,和下一輪有什麼不同。)


// fun bfs(node *Tree)

// @lc code=end

