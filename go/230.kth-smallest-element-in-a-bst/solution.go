package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
 * @lc app=leetcode id=230 lang=golang
 *
 * [230] Kth Smallest Element in a BST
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
func kthSmallest(root *TreeNode, k int) int {
	count := 0
	result := 0

	// Time Comp O(h+k)
	// Space O(h)

	traverse(root, k, &count, &result)
	return result
}

func traverse(node *TreeNode, k int, count *int, result *int) {
	if node == nil || *count >= k {
		return
	}
	// ← 前序:在這裡處理 node
	traverse(node.Left, k, count, result)

	*count++
	if *count == k {
		*result = node.Val
		return
	}
	traverse(node.Right, k, count, result)

	// ← 後序:在這裡處理 node

	return
}

// @lc code=end

