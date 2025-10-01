package abc

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func Run() {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigs
		fmt.Println("\ngoodbye")
		// this doesn't exit cleanly, dunno why
		os.Exit(0)
	}()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Enter a word (Ctrl+C to exit): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			break
		}
		word := strings.TrimSpace(input)
		if word == "" {
			continue
		}
		fmt.Println(CanMakeWord(strings.ToUpper(word)))
	}
}
