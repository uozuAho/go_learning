package main

import (
	"fmt"
	"katas/internal/abc"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: mycli <kata>")
		return
	}

	switch os.Args[1] {
	case "abc":
		abc.Run()
	default:
		fmt.Printf("Unknown kata: %s\n", os.Args[1])
		fmt.Println("Available katas: abc")
	}
}
