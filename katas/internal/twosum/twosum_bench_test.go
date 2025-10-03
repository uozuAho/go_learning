package twosum

import "testing"

func BenchmarkNaiveTwoSum(b *testing.B) {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	for b.Loop() {
		NaiveTwoSum(nums, 3)
	}
}
