package abc

import (
	"errors"
)

type Block struct {
	Letter1 byte
	Letter2 byte
}

func (b Block) HasLetter(letter byte) bool {
	return b.Letter1 == letter || b.Letter2 == letter
}

var DefaultBlocks = []Block{
	{'B', 'O'},
	{'X', 'K'},
	{'D', 'Q'},
	{'C', 'P'},
	{'N', 'A'},
	{'G', 'T'},
	{'R', 'E'},
	{'T', 'G'},
	{'Q', 'D'},
	{'F', 'S'},
	{'J', 'W'},
	{'H', 'U'},
	{'V', 'I'},
	{'A', 'N'},
	{'O', 'B'},
	{'E', 'R'},
	{'F', 'S'},
	{'L', 'Y'},
	{'P', 'C'},
	{'Z', 'M'},
}

func CopyBlocks(blocks []Block) []Block {
	s := make([]Block, len(blocks))
	copy(s, blocks)
	return s
}

func FindBlockWithLetter(blocks []Block, letter byte) int {
	for i, b := range blocks {
		if b.HasLetter(letter) {
			return i
		}
	}
	return -1
}

func RemoveAt(blocks []Block, idx int) ([]Block, error) {
	if idx < 0 || idx > len(blocks)-1 {
		return nil, errors.New("out of range")
	} else {
		blocks[idx] = blocks[len(blocks)-1]
		return blocks[:len(blocks)-1], nil
	}
}

func CanMakeWord(word string) bool {
	blocks := CopyBlocks(DefaultBlocks[:])
	for i := 0; i < len(word); i++ {
		ch := word[i]
		idx := FindBlockWithLetter(blocks, ch)
		if idx == -1 {
			return false
		} else {
			newBlocks, err := RemoveAt(blocks, idx)
			if err != nil {
				panic(err)
			}
			blocks = newBlocks
		}
	}
	return true
}
