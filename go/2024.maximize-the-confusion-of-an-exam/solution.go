package main

/*
 * @lc app=leetcode id=2024 lang=golang
 *
 * [2024] Maximize the Confusion of an Exam
 */

// @lc code=start
func maxConsecutiveAnswers(answerKey string, k int) int {

	rs := []rune(answerKey)
	l, maxT := 0, 0
	cnt := make(map[rune]int)

	for r := 0; r < len(rs); r++ {
		add := rs[r]
		cnt[add]++

		for cnt['F'] > k {
			remove := rs[l]
			cnt[remove]--
			l++
		}

		maxT = max(maxT, r-l+1)
	}

	maxF := 0
	l = 0
	cnt = map[rune]int{}

	for r := 0; r < len(rs); r++ {
		add := rs[r]
		cnt[add]++

		for cnt['T'] > k {
			remove := rs[l]
			cnt[remove]--
			l++
		}

		maxF = max(maxF, r-l+1)
	}

	return max(maxT, maxF)

}

// @lc code=end

