package main

/*
 * @lc app=leetcode id=2105 lang=golang
 *
 * [2105] Watering Plants II
 */

// @lc code=start
func minimumRefill(plants []int, capacityA int, capacityB int) int {

	left, right := 0, len(plants)-1

	a, b := capacityA, capacityB
	ans := 0

	for left < right {
		if a < plants[left] {
			ans++
			a = capacityA
		}
		a -= plants[left]

		if b < plants[right] {
			ans++
			b = capacityB
		}
		b -= plants[right]

		left++
		right--
	}

	if left == right {
		water := a
		if b > water {
			water = b
		}

		if water < plants[left] {
			ans++
		}
	}

	return ans
}

// @lc code=end

