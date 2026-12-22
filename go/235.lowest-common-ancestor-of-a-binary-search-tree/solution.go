package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
 * @lc app=leetcode id=235 lang=golang
 *
 * [235] Lowest Common Ancestor of a Binary Search Tree
 */

// @lc code=start
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val   int
 *     Left  *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {


	// Time O(h) // h 請是樹高,最壞情況鏈狀時 h = n。
	// Space  O(h)
	
	// if p.Val < root.Val && q.Val < root.Val {
	// 	return lowestCommonAncestor(root.Left,p,q)
	// } else if  p.Val > root.Val && q.Val > root.Val {
	// 	return lowestCommonAncestor(root.Right,p,q)
	// }

	// return root // p、q 在這裡分道揚鑣,所以再往下就會丟掉其中一個


	// Time O(h)
	// Space  O(1)
	for root != nil{
		if  p.Val > root.Val && q.Val > root.Val {
			root = root.Right
			continue
		} 
		if  p.Val < root.Val && q.Val < root.Val {
			root = root.Left
			continue
		}
		break
	}

	return root
}
// @lc code=end


// BST 根據定義樹必須符合 
// 左子樹每個節點都必須小於右子樹的任一節點; 
// 右子樹的任一節點必須大於左子樹

// pq 都小於 node 向左
// pq 都大於 node 向右
// 其他node為答案