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

/* match: search for regexp anywhere in text */
func match(text []byte, pattern string) bool {
	if pattern[0] == '^' {
		return matchHere(text, pattern[1:])
	}

	for i := range text {
		if matchHere(text[i:], pattern) {
			return true
		}
	}

	return false
}

func matchHere(text []byte, pattern string) bool {

	if len(pattern) == 0 {
		return true
	}

	if len(pattern) == 1 && pattern[0] == '$' {
		return len(text) == 0
	}

	if len(pattern) >= 2 {
		if pattern[0:2] == "\\d" {
			match := "0123456789"
			if strings.ContainsRune(match, rune(text[0])) {
				return matchHere(text[1:], pattern[2:])
			}
		}

		if pattern[0:2] == "\\w" {
			match := "0123456789abcdefghijklmnopqrstuvwxyz_ABCDEFGHIJKLMNOPQRSTUVWXYZ"
			if strings.ContainsRune(match, rune(text[0])) {
				return matchHere(text[1:], pattern[2:])
			}
		}

		if pattern[1] == '+' || pattern[1] == '?' {
			c := pattern[0]

			// count how many chars match the c
			count := 0

			for count < len(text) && text[count] == c {
				count++
			}

			// handle '+' (Must have at least one)
			if pattern[1] == '+' && count == 0 {
				return false
			}

			// Skip Operator (To handle edge cases like 'As+set' which is the repeated 's' after '+')
			skip := 2
			for skip < len(pattern) && pattern[skip] == c {
				skip++
			}

			return matchHere(text[count:], pattern[skip:])
		}
	}

	if len(text) > 0 && (pattern[0] == text[0] || pattern[0] == '.') {
		return matchHere(text[1:], pattern[1:])
	}

	return false
}

func matchLine(line []byte, pattern string) (bool, error) {
	var ok bool

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	if strings.HasPrefix(pattern, "[^") && strings.HasSuffix(pattern, "]") {
		pattern = pattern[2 : len(pattern)-1]

		for _, c := range pattern {
			if !bytes.ContainsRune(line, c) {
				return true, nil
			}
		}

		return false, nil
	}

	if strings.HasPrefix(pattern, "[") && strings.HasSuffix(pattern, "]") {
		pattern = pattern[1 : len(pattern)-1]
		return bytes.ContainsAny(line, pattern), nil
	}

	ok = match(line, pattern)
	fmt.Printf("ok: %v\n", ok)

	return ok, nil
}
