package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// Usage: echo <input_text> | your_program.sh -E <pattern>
func main() {
	if len(os.Args) < 3 || os.Args[1] != "-E" {
		fmt.Fprintf(os.Stderr, "usage: mygrep -E <pattern>\n")
		os.Exit(2) // 1 means no lines were selected, >1 means error
	}

	pattern := os.Args[2]

	line, err := io.ReadAll(os.Stdin) // assume we're only dealing with a single line
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read input text: %v\n", err)
		os.Exit(2)
	}

	ok, err := matchLine(line, pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	if !ok {
		os.Exit(1)
	}

	// default exit code is 0 which means success
}

func matchLine(line []byte, pattern string) (bool, error) {
	var ok bool

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	pattern = strings.ReplaceAll(pattern, "\\d", "0123456789")
	pattern = strings.ReplaceAll(pattern, "\\w", "0123456789abcdefghijklmnopqrstuvwxyz_ABCDEFGHIJKLMNOPQRSTUVWXYZ")

	if strings.HasPrefix(pattern, "[^") && strings.HasSuffix(pattern, "]") {
		pattern = pattern[2 : len(pattern)-1]

		for _, c := range pattern {
			if !bytes.ContainsRune(line, c) {
				ok = true
				return ok, nil
			}

			ok = false
		}

		return ok, nil
	}

	if strings.HasPrefix(pattern, "[") && strings.HasSuffix(pattern, "]") {
		pattern = pattern[1 : len(pattern)-1]
	}

	fmt.Printf("pattern: %s\n", pattern)

	// Uncomment this to pass the first stage
	ok = bytes.ContainsAny(line, pattern)

	return ok, nil
}
