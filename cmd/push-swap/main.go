package main

import (
	"fmt"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/solver"
)

func main() {
	values, err := parser.ParseArgs(os.Args[1:])
	if err != nil {
		printError()
	}

	for _, instruction := range solver.Sort(values) {
		fmt.Fprintln(os.Stdout, instruction)
	}
}

func printError() {
	fmt.Fprintln(os.Stderr, "Error")
	os.Exit(1)
}
