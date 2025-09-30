package abc

import "testing"

func TestCanMakeWord(t *testing.T) {
	if !CanMakeWord("A") {
		t.Error()
	}
}
