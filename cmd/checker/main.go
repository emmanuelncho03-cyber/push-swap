package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"push-swap/internal/parser"
	"push-swap/internal/stack"
)

func main() {
	if len(os.Args) == 1 {
		return
	}

	values, err := parser.ParseArgs(os.Args[1:])
	if err != nil {
		printError()
	}

	state := stack.New(values)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		instruction := strings.TrimSuffix(scanner.Text(), "\r")
		if !state.Apply(instruction) {
			printError()
		}
	}
	if scanner.Err() != nil {
		printError()
	}

	if state.IsSorted() {
		fmt.Fprintln(os.Stdout, "OK")
		return
	}
	fmt.Fprintln(os.Stdout, "KO")
}

func printError() {
	fmt.Fprintln(os.Stderr, "Error")
	os.Exit(1)
}
