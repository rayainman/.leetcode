package main

/*
 * @lc app=leetcode id=74 lang=golang
 *
 * [74] Search a 2D Matrix
 */

// @lc code=start
func searchMatrix(matrix [][]int, target int) bool {

	top, down := -1, len(matrix)

	for top+1 < down {
		mid := top + (down-top)/2
		if matrix[mid][0] >= (target + 1) {
			down = mid
		} else {
			top = mid
		}
	}

	down--

	if down == -1 {
		return false
	}

	goal := lowerBound(matrix[down], target)

	if goal >= len(matrix[0]) {
		return false
	}

	return matrix[down][goal] == target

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

// @lc code=end

