package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
 * @lc app=leetcode id=2476 lang=golang
 *
 * [2476] Closest Nodes Queries in a Binary Search Tree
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
func closestNodes(root *TreeNode, queries []int) [][]int {
	arr := []int{}

	// T  : O(n + q log(n))
	// S  : O(n)
	inorder(root, &arr)

	var ans [][]int
	ans = make([][]int, len(queries))

	//
	for i, q := range queries {
		less := lowerBound(arr, q+1) - 1
		bigger := lowerBound(arr, q)
		ans[i] = make([]int, 2)
		lo, hi := -1, -1
		if less != -1 {
			lo = arr[less]
		}
		if bigger < len(arr) {
			hi = arr[bigger]
		}
		ans[i] = []int{lo, hi}
	}

	return ans
}

func lowerBound(nums []int, target int) int {
	left, right := -1, len(nums)
	for left+1 < right {
		mid := left + (right-left)/2
		if nums[mid] >= target {
			right = mid
		} else {
			left = mid
		}
	}

	return right
}

func inorder(root *TreeNode, arr *[]int) {
	if root == nil {
		return
	}

	inorder(root.Left, arr)
	*arr = append(*arr, root.Val)
	inorder(root.Right, arr)
}

// @lc code=end

