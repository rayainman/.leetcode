package main

/*
 * @lc app=leetcode id=981 lang=golang
 *
 * [981] Time Based Key-Value Store
 */

// @lc code=start

type entry struct {
	ts  int
	val string
}

type TimeMap struct {
	m map[string][]entry
}

func Constructor() TimeMap {
	k := make(map[string][]entry)

	return TimeMap{
		m: k,
	}
}

// foo
// 1 bar
// 4 bar2

func (this *TimeMap) Set(key string, value string, timestamp int) {
	this.m[key] = append(this.m[key], entry{ts: timestamp, val: value})

}

func (this *TimeMap) Get(key string, timestamp int) string {

	if len(this.m[key]) == 0 {
		return ""
	}

	if timestamp < this.m[key][0].ts {
		return ""
	}

	// T: Set O(1) 攤銷;Get O(log n),n = 該 key 的筆數
	// S: O(N),N = Set 總呼叫次數
	i := lowerBound(this.m[key], timestamp+1) - 1

	return this.m[key][i].val

}

func lowerBound(nums []entry, target int) int {
	left, right := -1, len(nums)
	for left+1 < right {
		mid := left + (right-left)/2
		if nums[mid].ts >= target {
			right = mid
		} else {
			left = mid
		}
	}

	return right
}

/**
 * Your TimeMap object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Set(key,value,timestamp);
 * param_2 := obj.Get(key,timestamp);
 */
// @lc code=end
