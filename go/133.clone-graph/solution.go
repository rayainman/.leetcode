package main

type Node struct {
	Val       int
	Neighbors []*Node
}

/*
 * @lc app=leetcode id=133 lang=golang
 *
 * [133] Clone Graph
 */

// @lc code=start
/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Neighbors []*Node
 * }
 */

// V = 節點數、E = 邊數
// T O(V + E) 每個節點只展開一次(V),每條邊最多被兩個端點各走一次(2E),先後累計,所以是 O(V + E)。
// S O(V)
// return copy
func cloneGraph(node *Node) *Node {

	var exists = make(map[*Node]*Node)
	return dfs(node, exists)
}

func dfs(node *Node, m map[*Node]*Node) *Node {

	if node == nil {
		return nil
	}

	if v, ok := m[node]; ok {
		return v
	}

	n := new(Node)
	m[node] = n

	n.Val = node.Val

	for _, nei := range node.Neighbors {
		//
		n.Neighbors = append(n.Neighbors, dfs(nei, m))
	}

	return n
}

// @lc code=end

