package threesum

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNaive(t *testing.T) {
	nums := []int{-1, 0, 1}
	assert.Equal(t, [][]int{nums}, Naive(nums))
}

func TestNaive2(t *testing.T) {
	nums := []int{-100, -70, -60, 110, 120, 130, 160}
	expected := [][]int{{-100, -60, 160}, {-70, -60, 130}}
	assert.Equal(t, expected, Naive(nums))
}

func TestNaive3(t *testing.T) {
	nums := []int{-1, 0, 1, 2, -1, -4}
	expected := [][]int{{-1, 0, 1}, {-1, -1, 2}}
	assert.Equal(t, expected, Naive(nums))
}

func TestBinSearch(t *testing.T) {
	nums := []int{-1, 0, 1}
	assert.Equal(t, [][]int{nums}, Naive(nums))

	nums = []int{-100, -70, -60, 110, 120, 130, 160}
	expected := [][]int{{-100, -60, 160}, {-70, -60, 130}}
	assert.Equal(t, expected, BinSearch(nums))
}

func BenchmarkNaiveZeros(b *testing.B) {
	cases := []struct {
		name string
		size int
	}{
		{"10", 10},
		{"100", 100},
		{"200", 200},
	}

	for _, c := range cases {
		size := c.size
		zeros := make([]int, size)

		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				Naive(zeros)
			}
		})
	}
}
