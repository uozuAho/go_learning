package threesum

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBasic(t *testing.T) {
	nums := []int{-1, 0, 1}
	assert.Equal(t, [][]int{nums}, naive(nums))
}

func TestBasic2(t *testing.T) {
	nums := []int{-100, -70, -60, 110, 120, 130, 160}
	expected := [][]int{{-100, -60, 160}, {-70, -60, 130}}
	assert.Equal(t, expected, naive(nums))
}

func Test2(t *testing.T) {
	nums := []int{-1, 0, 1, 2, -1, -4}
	expected := [][]int{{-1, 0, 1}, {-1, -1, 2}}
	assert.Equal(t, expected, naive(nums))
}
