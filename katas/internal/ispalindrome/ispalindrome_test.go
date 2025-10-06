package ispalindrome

import (
	"strconv"
	"testing"
)

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		num      int
		expected bool
	}{
		{121, true},
		{1, true},
		{12, false},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.num), func(t *testing.T) {
			if IsPalindrome(tt.num) != tt.expected {
				t.Errorf("%d", tt.num)
			}
		})
	}
}
