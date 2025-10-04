package twosum

import "testing"

type TwoSumFunc func([]int, int) []int

var TwoSumImpls = []struct {
	name string
	fn   TwoSumFunc
}{
	{"NaiveTwoSum", NaiveTwoSum},
	{"SortThenBinSearchTwoSum", SortThenBinSearchTwoSum},
	{"MapTwoSum", MapTwoSum},
}

func areEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums     []int
		target   int
		expected []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
	}
	for _, tt := range tests {
		for _, impl := range TwoSumImpls {
			t.Run(impl.name, func(t *testing.T) {
				if got := impl.fn(tt.nums, tt.target); !areEqual(got, tt.expected) {
					t.Errorf("%s(%v,%v) = %v; want %v", impl.name, tt.nums, tt.target, got, tt.expected)
				}
			})
		}
	}
}

func BenchmarkTwoSum_WorstCase(b *testing.B) {
	// worst case: search all pairs. Target = 1, nums = all zeros
	cases := []struct {
		name string
		size int
	}{
		{"10", 10},
		{"100", 100},
		{"1000", 1000},
	}

	for _, impl := range TwoSumImpls {
		for _, c := range cases {
			size := c.size
			zeros := make([]int, size)

			b.Run(impl.name+c.name, func(b *testing.B) {
				for b.Loop() {
					impl.fn(zeros, 1)
				}
			})
		}
	}
}
