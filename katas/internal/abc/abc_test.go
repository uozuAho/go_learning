package abc

import "testing"

func TestCanMakeWord(t *testing.T) {
	tests := []struct {
		word     string
		expected bool
	}{
		{"A", true},
		{"BARK", true},
		{"BOOK", false},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			if got := CanMakeWord(tt.word); got != tt.expected {
				t.Errorf("CanMakeWord(%q) = %v; want %v", tt.word, got, tt.expected)
			}
		})
	}
}
