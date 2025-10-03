package twosum

import "testing"

func BenchmarkNaiveTwoSum_WorstCase(b *testing.B) {
	cases := []struct {
		name string
		size int
	}{
		{"10", 10},
		{"100", 100},
		{"1000", 1000},
	}

	for _, c := range cases {
		size := c.size
		zeros := make([]int, size)

		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				NaiveTwoSum(zeros, 1) // worst case: search all pairs
			}
		})
	}
}
