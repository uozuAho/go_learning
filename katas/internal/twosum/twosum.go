package twosum

import "sort"

// N^2, mem 0
// given a list of ints and target, find _the_ pair of
// numbers that add to the target, and return their indices
func NaiveTwoSum(nums []int, target int) []int {
	for i, x1 := range nums {
		for j, x2 := range nums[i+1:] {
			if x1+x2 == target {
				return []int{i, i + j + 1}
			}
		}
	}
	return []int{-1, -1}
}

// NlogN, mem N
// sorts nums, then uses binary search to find the two values that sum to the
// target. Returns the original slice indices of the two values.
func SortThenBinSearchTwoSum(nums []int, target int) []int {
	type pair struct{ val, idx int }
	if len(nums) < 2 {
		return []int{-1, -1}
	}
	pairs := make([]pair, len(nums))
	for i, v := range nums {
		pairs[i] = pair{v, i}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].val < pairs[j].val })

	// for each value, binary search for the complement
	for i := 0; i < len(pairs)-1; i++ {
		need := target - pairs[i].val
		lo, hi := i+1, len(pairs)-1
		for lo <= hi {
			mid := (lo + hi) / 2
			if pairs[mid].val == need {
				return []int{pairs[i].idx, pairs[mid].idx}
			}
			if pairs[mid].val < need {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	return []int{-1, -1}
}

// N, mem N
func MapTwoSum(nums []int, target int) []int {
	// num : idx
	m := make(map[int]int)
	for idx, num := range nums {
		want := target - num
		if otherIdx, ok := m[want]; ok {
			return []int{otherIdx, idx}
		}
		m[num] = idx
	}
	return []int{-1, -1}
}
