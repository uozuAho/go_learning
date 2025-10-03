package twosum

import "testing"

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
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			if got := TwoSum(tt.nums, tt.target); !areEqual(got, tt.expected) {
				t.Errorf("TwoSum(%v) = %v; want %v", tt.nums, got, tt.expected)
			}
		})
	}
}
