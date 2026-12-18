package main

/*
 * @lc app=leetcode id=3488 lang=golang
 *
 * [3488] Closest Equal Element Queries
 */

// @lc code=start
func solveQueries(nums []int, queries []int) []int {

	// [1,3,1,4,1,3,2]

	// [1]=>[0,2,4,100,500,1000,]
	// [3]=>[1,5]
	// [4]=>[3]
	// [2]=>[6]

	// T: O(n) + Q log (n)
	// O: O(n)

	sites := make(map[int][]int)

	for i, num := range nums {
		sites[num] = append(sites[num], i)
	}

	ans := make([]int, len(queries))

	for i, index := range queries {
		num := nums[index]
		arr := sites[num]
		if len(arr) == 1 {
			ans[i] = -1
			continue
		}
		n := lowerBound(arr, index)

		left := (n - 1 + len(arr)) % len(arr)
		right := (n + 1) % len(arr)

		ans[i] = min(dist(arr[n], arr[left], len(nums)), dist(arr[n], arr[right], len(nums)))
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

// 環狀陣列上 a、b 的距離:直走 d 步,或反方向繞 total-d 步
func dist(a, b, total int) int {
	d := abs(a - b)
	return min(d, total-d)
}

func abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
}

// @lc code=end

