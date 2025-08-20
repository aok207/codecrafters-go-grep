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
		matched, _ := matchHere(text, pattern[1:])
		return matched
	}

	for i := range text {
		matched, _ := matchHere(text[i:], pattern)
		if matched {
			return true
		}
	}

	return false
}

func bracketMatcher(pattern string, startIdx int) (substr string, lastIdx int) {
	depth := 0
	for i := startIdx; i < len(pattern); i++ {
		c := pattern[i]

		switch c {
		case '(':
			{
				depth++
			}
		case ')':
			{
				depth--
				if depth == 0 {
					substr = pattern[startIdx+1 : i]
					lastIdx = i
					return substr, lastIdx

				}
			}
		}

	}

	return "", 0
}

func splitAlternation(expr string) []string {
	var parts []string
	depth := 0

	last := 0

	for i := 0; i < len(expr); i++ {
		c := expr[i]

		switch c {
		case '(':
			{
				depth++
			}
		case ')':
			{
				depth--
			}
		case '|':
			{
				if depth == 0 {
					parts = append(parts, expr[last:i])
					last = i + 1
				}
			}

		}
	}

	parts = append(parts, expr[last:])

	return parts
}

func matchHere(text []byte, pattern string) (bool, int) {
	fmt.Println()
	fmt.Println("Inside of Match Here")
	fmt.Printf("text: %v\n", string(text))
	fmt.Printf("pattern: %v\n", pattern)
	fmt.Println()

	if len(pattern) == 0 {
		return true, 0
	}

	if len(pattern) == 1 && pattern[0] == '$' {
		return len(text) == 0, 0
	}

	if len(pattern) >= 5 && pattern[0] == '(' {
		substr, lastIdx := bracketMatcher(pattern, 0)
		if substr == "" || lastIdx+1 > len(pattern) {
			fmt.Println("matchHere returning false: empty substr or lastIdx out of range")
			return false, 0
		}

		fmt.Println()
		fmt.Printf("Pattern: %v\n", pattern)
		fmt.Printf("Substr: %v\n", substr)
		fmt.Printf("lastIdx: %v\n", lastIdx)
		fmt.Println()
		parts := splitAlternation(substr)

		if !strings.Contains(substr, "(") {
			finalConsumed := 0
			for _, part := range parts {
				matched, consumed := matchHere(text, part)
				finalConsumed += consumed
				if matched {
					fmt.Printf("lastIdx: %v\n", lastIdx)
					fmt.Printf("len: %v\n", len(pattern))
					fmt.Printf("length: %v\n", len(pattern) < lastIdx)
					if lastIdx+1 >= len(pattern) {
						return true, consumed
					}

					newLastIdx := lastIdx + 1
					if pattern[lastIdx+1] == '+' || pattern[lastIdx+1] == '?' {
						newLastIdx++
					}
					matchedRest, restConsumed := matchHere(text[consumed:], pattern[lastIdx+1:])
					if matchedRest {
						return true, consumed + restConsumed
					}
				}
			}

			if lastIdx+1 < len(pattern) && pattern[lastIdx+1] == '?' {
				return true, finalConsumed
			} else {
				return false, 0
			}
		}

		if lastIdx+1 < len(pattern) {
			switch pattern[lastIdx+1] {
			case '+':
				return matchRepetition(substr, text, pattern[lastIdx+2:], true)
			case '?':
				return matchRepetition(substr, text, pattern[lastIdx+2:], false)
			}
		}

		for _, part := range parts {
			matched, consumed := matchHere(text, part)
			if matched {
				matchedRest, restConsumed := matchHere(text[consumed:], pattern[lastIdx+1:])
				if matchedRest {
					return true, consumed + restConsumed
				}
			}
		}
		fmt.Println("matchHere returning false: alternation failed")
		return false, 0
	}

	if len(pattern) >= 2 && pattern[0] == '\\' {
		if len(text) == 0 {
			fmt.Println("matchHere returning false: text empty for escape sequence")
			return false, 0
		}
		switch pattern[1] {
		case 'd':
			if text[0] >= '0' && text[0] <= '9' {
				match := "0123456789"
				if strings.ContainsRune(match, rune(text[0])) {
					matched, consumed := matchHere(text[1:], pattern[2:])
					return matched, consumed + 1
				}
			}
		case 'w':
			match := "0123456789abcdefghijklmnopqrstuvwxyz_ABCDEFGHIJKLMNOPQRSTUVWXYZ"
			if strings.ContainsRune(match, rune(text[0])) {
				matched, consumed := matchHere(text[1:], pattern[2:])
				return matched, consumed + 1
			}

		}
		fmt.Printf("%v\n", pattern)
		fmt.Printf("%v\n", string(text))
		fmt.Println("matchHere returning false: escape sequence did not match")
		return false, 0
	}

	if len(pattern) >= 2 && len(text) > 0 {
		if pattern[1] == '+' {
			return matchRepetition(pattern[0:1], text, pattern[2:], true)
		}
		if pattern[1] == '?' {
			return matchRepetition(pattern[0:1], text, pattern[2:], false)
		}
	}

	if len(text) > 0 && (pattern[0] == text[0] || pattern[0] == '.') {
		matched, consumed := matchHere(text[1:], pattern[1:])
		return matched, consumed + 1
	}

	if len(text) > 0 && pattern[0] == '|' {
		return true, 0
	}

	fmt.Println("matchHere returning false: literal/any char did not match")
	return false, 0
}

func matchRepetition(atom string, text []byte, pattern string, atLeastOne bool) (bool, int) {
	fmt.Println()
	fmt.Println("Inside of Match Repetition")
	fmt.Printf("text: %v\n", string(text))
	fmt.Printf("atom: %v\n", atom)
	fmt.Printf("pattern: %v\n", pattern)
	fmt.Printf("at least one: %v\n", atLeastOne)
	fmt.Println()

	totalConsumed := 0

	if atLeastOne {
		if len(text) == 0 {
			fmt.Println("matchRepetition returning false: atLeastOne but text empty")
			return false, 0
		}
		matched, consumed := matchHere(text, atom)
		if !matched || consumed == 0 {
			fmt.Println("matchRepetition returning false: atLeastOne failed to match atom")
			return false, 0
		}
		text = text[consumed:]
		totalConsumed += consumed
	}

	for len(text) > 0 {
		matched, consumed := matchHere(text, atom)
		if !matched || consumed == 0 {
			break
		}
		text = text[consumed:]
		totalConsumed += consumed
	}

	if totalConsumed > len(text)+totalConsumed {
		fmt.Println("matchRepetition returning false: safety guard triggered")
		return false, 0
	}

	fmt.Printf("pattern: %v\n", pattern)
	fmt.Printf("text: %v\n", string(text))

	matched, consumed := matchHere(text, pattern)
	if matched {
		return true, totalConsumed + consumed
	}

	fmt.Println("matchRepetition returning false: remaining pattern did not match")
	return false, 0
}

func nextAtom(pattern string) (string, string, error) {
	if len(pattern) == 0 {
		return "", "", fmt.Errorf("empty pattern")
	}

	switch pattern[0] {
	case '(':
		atom, lastIdx := bracketMatcher(pattern, 0)
		if lastIdx == -1 {
			return "", "", fmt.Errorf("unmatched '('")
		}
		return atom, pattern[lastIdx+1:], nil

	case '\\':
		if len(pattern) < 2 {
			return "", "", fmt.Errorf("dangling escape")
		}
		return pattern[:2], pattern[2:], nil

	default:
		return pattern[:1], pattern[1:], nil
	}
}

// func matchAtom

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
