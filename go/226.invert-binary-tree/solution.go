package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
 * @lc app=leetcode id=226 lang=golang
 *
 * [226] Invert Binary Tree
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
// Time Comp O(n)
// Space Comp O(h)
// 遞迴用掉的是 call stack,深度等於樹高。平衡樹時 h = log n,只有退化成一條鏈的最壞情況才是 n。寫 O(n) 不算錯,但是寬鬆的上界,面試官會問你「那平衡樹呢」。標準答案是 O(h),最壞 O(n)、平衡時 O(log n)。
func invertTree(root *TreeNode) *TreeNode {
	if root == nil {
		return root
	}

	invertTree(root.Left)
	invertTree(root.Right)

	root.Left, root.Right = root.Right, root.Left

	return root

}

// @lc code=end

