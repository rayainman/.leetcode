package main

/*
 * @lc app=leetcode id=207 lang=golang
 *
 * [207] Course Schedule
 */

// @lc code=start

type Node struct {
	Status int
	Next   []int
}

func canFinish(numCourses int, prerequisites [][]int) bool {

	if len(prerequisites) == 0 {
		return true
	}

	// SPACE O(V + E),遞迴最深 O(V),合起來 O(V + E)。
	// T :O(V + E)  V = numCourses,E = len(prerequisites)
	graph := make([]*Node, numCourses)

	for i := 0; i < len(prerequisites); i++ {
		if graph[prerequisites[i][1]] == nil {
			node := new(Node)
			node.Status = 0
			graph[prerequisites[i][1]] = node
		}

		graph[prerequisites[i][1]].Next = append(graph[prerequisites[i][1]].Next, prerequisites[i][0])
	}

	// T :O(V + E)  V = numCourses,E = len(prerequisites)
	for i := 0; i < len(prerequisites); i++ {
		if !dfs(graph, prerequisites[i][1]) {
			return false
		}
	}

	return true
}

// T: O(numCourses*numCourses)
func dfs(graph []*Node, number int) bool {

	if graph[number] == nil {
		return true
	}

	if graph[number].Status == 1 {
		return false
	}

	if graph[number].Status == 2 {
		return true
	}

	graph[number].Status = 1

	for _, n := range graph[number].Next {
		if !dfs(graph, n) {
			return false
		}
	}

	graph[number].Status = 2

	return true

}

// @lc code=end

