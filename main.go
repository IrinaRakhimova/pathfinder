package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() {
	// 1
	input, err := ParseArgs()
	if err != nil {
		return err
	}
	// test
	fmt.Printf("%+v\n", input)
	// 2

	return nil
}
