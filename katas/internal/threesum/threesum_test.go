package threesum

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type ThreeSumFunc func(nums []int) [][]int

var ThreeSumImpls = []struct {
	name string
	fn   ThreeSumFunc
}{
	{"NaiveTwoSum", Naive},
	{"SortThenBinSearchTwoSum", BinSearch},
	{"NaiveNoFmt", NaiveNoFmt},
}

func TestImpls(t *testing.T) {
	cases := []struct {
		nums     []int
		expected [][]int
	}{
		{[]int{-1, 0, 1}, [][]int{{-1, 0, 1}}},
		{[]int{-1, 0, 1, 2, -1, -4}, [][]int{{-1, 0, 1}, {-1, -1, 2}}},
		{[]int{-100, -70, -60, 110, 120, 130, 160}, [][]int{{-100, -60, 160}, {-70, -60, 130}}},
	}

	for _, impl := range ThreeSumImpls {
		for _, c := range cases {
			t.Run(impl.name, func(t *testing.T) {
				actual := impl.fn(c.nums)
				assert.ElementsMatch(t, c.expected, actual)
			})
		}
	}
}

func BenchmarkImpls(b *testing.B) {
	cases := []struct {
		name string
		size int
	}{
		{"10", 10},
		{"20", 20},
		{"40", 40},
	}

	for _, impl := range ThreeSumImpls {
		for _, c := range cases {
			size := c.size
			zeros := make([]int, size)

			b.Run(impl.name+c.name, func(b *testing.B) {
				for b.Loop() {
					impl.fn(zeros)
				}
			})
		}
	}
}
