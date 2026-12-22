package main

import (
	"math"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
 * @lc app=leetcode id=98 lang=golang
 *
 * [98] Validate Binary Search Tree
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
func isValidBST(root *TreeNode) bool {

	// Time Comp O(h * m)  n = depth of root , m = width of root
	// Space Comp O(h)
	return checkWindow(root, math.MinInt64, math.MaxInt64)
}

func checkWindow(root *TreeNode, lo, hi int64) bool {

	if root == nil {
		return true
	}

	if int64(root.Val) <= lo || int64(root.Val) >= hi {
		return false
	}

	return checkWindow(root.Left, lo, int64(root.Val)) && checkWindow(root.Right, int64(root.Val), hi)

}

// @lc code=end

