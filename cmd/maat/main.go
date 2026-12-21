package main

import (
	"fmt"
	"os"

	"maat/internal/maat"
)

func run(args []string) error {
	check := len(args) > 0 && args[0] == "--check"
	if check {
		args = args[1:]
	}
	if len(args) != 1 {
		return fmt.Errorf("Usage: maat [--check] <file.maat>")
	}
	path := args[0]
	program, err := maat.CompileFile(path)
	if err != nil || check {
		return err
	}
	return maat.Interpret(program, os.Stdin, os.Stdout)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
