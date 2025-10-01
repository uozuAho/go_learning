package abc

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Run() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Enter a word (Ctrl+C to exit): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}
		word := strings.TrimSpace(input)
		if word == "" {
			continue
		}
		fmt.Println(CanMakeWord(strings.ToUpper(word)))
	}
}
