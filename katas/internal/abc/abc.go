package abc

type Block struct {
	Letter1 byte
	Letter2 byte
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

func CanMakeWord(word string) bool {
	for i := 0; i < len(word); i++ {
		for _, block := range DefaultBlocks {
			if block.Letter1 == word[i] {
				return true
			}
		}
	}
	return false
}
