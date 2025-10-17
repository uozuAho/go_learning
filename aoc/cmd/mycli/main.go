package main

import (
	"aoc/internal/twenty24"
	"aoc/internal/utils"
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	total := ""
	for scanner.Scan() {
		total += scanner.Text() + utils.Newline()
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
	}
	println(total)
	twenty24.Day6(total)
}
