package abc

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// I'm testing internals cos I'm still learning go

func TestHasLetter(t *testing.T) {
	b := Block{'B', 'R'}
	assert.True(t, b.HasLetter('B'))
}

func TestHasLetterNot(t *testing.T) {
	b := Block{'B', 'R'}
	assert.True(t, !b.HasLetter('E'))
}

func TestCopyBlocks(t *testing.T) {
	newBlocks := CopyBlocks(DefaultBlocks[:])

	if len(newBlocks) != len(DefaultBlocks) {
		t.Error("blocks lengths differ")
	}

	for i := 0; i < len(newBlocks); i++ {
		if newBlocks[i] != DefaultBlocks[i] {
			t.Errorf("Blocks differ at %d: %v vs %v", i, newBlocks[i], DefaultBlocks[i])
		}
	}
}

func TestFindBlockWithLetter(t *testing.T) {
	blocks := [...]Block{
		{'B', 'O'},
		{'X', 'K'},
	}
	if FindBlockWithLetter(blocks[:], 'B') != 0 {
		t.Error()
	}
	if FindBlockWithLetter(blocks[:], 'K') != 1 {
		t.Error()
	}
	if FindBlockWithLetter(blocks[:], 'Z') != -1 {
		t.Error()
	}
}

func TestRmIdx(t *testing.T) {
	blocks := [...]Block{
		{'B', 'O'},
		{'X', 'K'},
	}
	newBlocks, _ := RemoveAt(blocks[:], 0)
	if newBlocks[0] != blocks[1] {
		t.Error()
	}
}

func TestCanMakeWord(t *testing.T) {
	tests := []struct {
		word     string
		expected bool
	}{
		{"A", true},
		{"BARK", true},
		{"BOOK", false},
		{"TREAT", true},
		{"COMMON", false},
		{"SQUAD", true},
		{"CONFUSE", true},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			if got := CanMakeWord(tt.word); got != tt.expected {
				t.Errorf("CanMakeWord(%q) = %v; want %v", tt.word, got, tt.expected)
			}
		})
	}
}
