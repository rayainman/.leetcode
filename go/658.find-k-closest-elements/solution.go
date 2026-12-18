package main

/*
 * @lc app=leetcode id=658 lang=golang
 *
 * [658] Find K Closest Elements
 */

// @lc code=start
func findClosestElements(arr []int, k int, x int) []int {
    
	left:=0
	right := len(arr)-k

	for left < right {
		mid := left + (right - left ) / 2
		if x - arr[mid] > arr[mid]
	}
}
// @lc code=end

