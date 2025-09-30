package abc

import (
	"errors"
)

type Block struct {
	Letter1 byte
	Letter2 byte
}

func (b Block) HasLetter(letter byte) bool {
	if b.Letter1 == letter {
		return true
	}
	if b.Letter2 == letter {
		return true
	}
	return false
}

var DefaultBlocks = [...]Block{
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
	copy(s, blocks[:])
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

func idxOf(blocks []Block, block Block) int {
	for i, b := range blocks {
		if b == block {
			return i
		}
	}
	return -1
}

func RmIdx(blocks []Block, idx int) ([]Block, error) {
	if idx < 0 || idx > len(blocks)-1 {
		return nil, errors.New("out of range")
	} else {
		newBlocks := blocks[:]
		newBlocks[idx] = newBlocks[len(newBlocks)-1]
		return newBlocks[:len(newBlocks)-1], nil
	}
}

// func CanMakeWord(word string) bool {
// 	myBlocks := CopyBlocks(DefaultBlocks[:])
// 	for i := 0; i < len(word); i++ {
// 		// weFoundIt := false
// 		// var foundBlock Block
// 		// for _, block := range myBlocks {
// 		// 	if block.HasLetter(word[i]) {
// 		// 		foundBlock = block
// 		// 		weFoundIt = true
// 		// 		break
// 		// 	}
// 		// }
// 		// if weFoundIt {
// 		// 	newBlocks, err := rm(myBlocks, foundBlock)
// 		// 	if err != nil {
// 		// 		panic("asdf")
// 		// 	}
// 		// 	myBlocks = newBlocks
// 		// }
// 	}
// 	return false
// }
