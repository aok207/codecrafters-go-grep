package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Usage: echo <input_text> | your_program.sh -E <pattern>
func main() {
	if len(os.Args) < 3 || (os.Args[1] != "-E" && os.Args[1] != "-r") {
		fmt.Fprintf(os.Stderr, "usage: mygrep -r? -E <pattern>\n")
		os.Exit(2) // 1 means no lines were selected, >1 means error
	}

	if os.Args[1] == "r" && len(os.Args) < 5 {
		fmt.Fprintf(os.Stderr, "error: -r flag requires a pattern and a directory\n")
		os.Exit(2)
	}

	pattern := os.Args[2]

	hasRFlag := os.Args[1] == "-r"

	hasFileInput := len(os.Args) >= 4

	if hasFileInput {

		var matches int
		var err error

		// directory
		if hasRFlag {
			pattern = os.Args[3]
			dirName := os.Args[4]
			matches, err = handleDir(dirName, pattern)
		} else {
			fileNames := os.Args[3:]
			matches, err = handleFiles(fileNames, pattern)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(2)
		}
		if matches == 0 {
			os.Exit(1)
		}

	} else {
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
	}

	// default exit code is 0 which means success
}

func handleDir(dir string, pattern string) (int, error) {
	count, err := recurseDir(dir, pattern)
	if err != nil {
		return count, err
	}
	return count, nil
}

func recurseDir(dir string, pattern string) (int, error) {
	entries, err := os.ReadDir(dir)

	if err != nil {
		return 0, fmt.Errorf("error: could not read directory '%s': %v", dir, err)
	}

	totalCount := 0
	for _, entry := range entries {
		var count int
		var err error

		if entry.IsDir() {
			count, err = recurseDir(fmt.Sprintf("%v%v/", dir, entry.Name()), pattern)

			if err != nil {
				return totalCount, fmt.Errorf("error %w", err)
			}

		} else {
			fileName := entry.Name()
			count, err = readFileAndMatch(dir+fileName, pattern, func(line string) {
				fmt.Println(dir + fileName + ":" + line)
			})

			if err != nil {
				return totalCount, fmt.Errorf("reading file %s: %w", fileName, err)
			}
		}
		totalCount += count
	}

	return totalCount, nil
}

func readFileAndMatch(fileName string, pattern string, onOk func(line string)) (int, error) {
	file, err := os.Open(fileName)

	if err != nil {
		return 0, fmt.Errorf("reading file: %w", err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	matchCount := 0

	for scanner.Scan() {
		line := scanner.Text()

		ok, err := matchLine([]byte(line), pattern)

		if err != nil {
			return matchCount, err
		}

		if ok {
			matchCount++
			onOk(line)
		}
	}

	if err := scanner.Err(); err != nil {
		return matchCount, err
	}

	return matchCount, nil
}

func handleFiles(fileNames []string, pattern string) (int, error) {
	matchCount := 0
	multi := len(fileNames) > 1

	for _, fileName := range fileNames {
		count, err := readFileAndMatch(fileName, pattern, func(line string) {
			if multi {
				fmt.Println(line)
			} else {
				fmt.Println(fileName + ":" + line)
			}
		})
		if err != nil {
			return matchCount, fmt.Errorf("reading file %s: %w", fileName, err)
		}

		matchCount += count
	}

	return matchCount, nil
}

var captureGroups []string
var parenthesisIdx int32 = 0
var parenthesisStack []int32
var backupRestOfPattern string = ""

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

		// reset values
		parenthesisIdx = 0
	}

	return false
}

func bracketMatcher(pattern string, startIdx int, bracketType rune) (substr string, lastIdx int) {
	depth := 0
	for i := startIdx; i < len(pattern); i++ {
		c := pattern[i]

		openBracket := '('
		closeBracket := ')'

		if bracketType == '[' {
			openBracket = '['
			closeBracket = ']'
		}

		switch c {
		case byte(openBracket):
			{
				depth++
			}
		case byte(closeBracket):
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
	// fmt.Println()
	// fmt.Println("Inside of Match Here")
	// fmt.Printf("text: %v\n", string(text))
	// fmt.Printf("pattern: %v\n", pattern)
	// fmt.Println()

	if len(pattern) == 0 {
		return true, 0
	}

	if len(pattern) == 1 && pattern[0] == '$' {
		return len(text) == 0, 0
	}

	if len(pattern) > 1 && (pattern[0] == '(' || pattern[0] == '[') {
		if pattern[0] == '(' {
			parenthesisStack = append(parenthesisStack, parenthesisIdx)
			parenthesisIdx++
		}

		substr, lastIdx := bracketMatcher(pattern, 0, rune(pattern[0]))
		if substr == "" || lastIdx+1 > len(pattern) {
			// fmt.Println("matchHere returning false: empty substr or lastIdx out of range")
			return false, 0
		}

		// fmt.Println()
		// fmt.Printf("Pattern: %v\n", pattern)
		// fmt.Printf("Substr: %v\n", substr)
		// fmt.Printf("lastIdx: %v\n", lastIdx)
		// fmt.Println()
		parts := splitAlternation(substr)

		if pattern[0] == '[' {
			// parse the class
			group := substr
			negate := false
			if len(group) > 0 && group[0] == '^' {
				negate = true
				group = group[1:]
			}

			atomPattern := pattern[:lastIdx+1]

			fmt.Printf("Atom Pattern: %v\n", atomPattern)

			// Quantifiers after the class → delegate to matchRepetition
			if lastIdx+1 < len(pattern) {
				switch pattern[lastIdx+1] {
				case '+':
					return matchRepetition(atomPattern, text, pattern[lastIdx+2:], true)
				case '?':
					if len(text) > 0 {
						ch := rune(text[0])
						if (strings.ContainsRune(group, ch) && !negate) || (!strings.ContainsRune(group, ch) && negate) {
							matched, consumed := matchHere(text[1:], pattern[lastIdx+2:])
							if matched {
								return true, consumed + 1
							}
						}
					}
					// Zero occurrence
					return matchHere(text, pattern[lastIdx+2:])
				}
			}

			if len(text) == 0 {
				return false, 0
			}
			ch := rune(text[0])
			found := strings.ContainsRune(group, ch)
			ok := (found && !negate) || (!found && negate)
			fmt.Println("--------------")

			fmt.Printf("ch: %v\n", string(ch))
			fmt.Printf("found: %v\n", found)
			fmt.Printf("ok: %v\n", ok)
			fmt.Printf("group: %v\n", group)
			fmt.Printf("negate: %v\n", negate)

			fmt.Printf("text: %v\n", string(text[1:]))
			fmt.Printf("pattern: %v\n", pattern[lastIdx+1:])
			fmt.Println("--------------")

			if !ok {
				return false, 0
			}

			matched, consumed := matchHere(text[1:], pattern[lastIdx+1:])
			return matched, consumed + 1
		}

		if !strings.Contains(substr, "(") {
			finalConsumed := 0
			for _, part := range parts {
				backupRestOfPattern = pattern[lastIdx+1:]
				matched, consumed := matchHere(text, part)
				backupRestOfPattern = ""

				// fmt.Printf("consumed: %v\n", consumed)
				// fmt.Printf("text before: %v\n", string(text))
				// fmt.Printf("text after: %v\n", string(text[consumed:]))
				// fmt.Printf("pattern after lastIdx: %v\n", pattern[lastIdx+1:])

				finalConsumed += consumed
				if matched {

					if pattern[0] == '(' {
						fmt.Println(captureGroups)
						fmt.Println(parenthesisIdx)
						fmt.Println(parenthesisStack)
						if len(parenthesisStack) > 0 && int(parenthesisStack[len(parenthesisStack)-1]) < len(captureGroups) {
							captureGroups[parenthesisStack[len(parenthesisStack)-1]] = string(text[:consumed])
						}
						parenthesisStack = parenthesisStack[:len(parenthesisStack)-1]
					}

					if lastIdx+1 >= len(pattern) {
						return true, consumed
					}

					newLastIdx := lastIdx + 1
					if pattern[lastIdx+1] == '+' || pattern[lastIdx+1] == '?' {
						newLastIdx++
					}
					matchedRest, restConsumed := matchHere(text[consumed:], pattern[newLastIdx:])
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
			backupRestOfPattern = pattern[lastIdx+1:]

			matched, consumed := matchHere(text, part)
			backupRestOfPattern = ""

			if matched {
				if pattern[0] == '(' {
					if len(parenthesisStack) > 0 && int(parenthesisStack[len(parenthesisStack)-1]) < len(captureGroups) {
						captureGroups[parenthesisStack[len(parenthesisStack)-1]] = string(text[:consumed])
					}
					parenthesisStack = parenthesisStack[:len(parenthesisStack)-1]
				}
				matchedRest, restConsumed := matchHere(text[consumed:], pattern[lastIdx+1:])
				if matchedRest {
					return true, consumed + restConsumed
				}
			}
		}
		// fmt.Println("matchHere returning false: alternation failed")
		return false, 0
	}

	if len(pattern) >= 2 && pattern[0] == '\\' {
		if len(text) == 0 {
			// fmt.Println("matchHere returning false: text empty for escape sequence")
			return false, 0
		}

		if len(pattern) >= 3 {
			switch pattern[2] {
			case '+':
				return matchRepetition(pattern[:2], text, pattern[3:], true)
			case '?':
				if len(text) > 0 {
					// Try matching the atom once
					matched, consumed := matchHere(text, pattern[:1])
					if matched && consumed > 0 {
						// If it matches once, continue with the rest of the pattern
						if restMatched, restConsumed := matchHere(text[consumed:], pattern[3:]); restMatched {
							return true, consumed + restConsumed
						}
					}
				}
				// Zero occurrence case: skip the atom
				return matchHere(text, pattern[3:])
			}
		}

		var nextPattern string

		if len(pattern) < 3 {
			nextPattern = ""
		} else {
			nextPattern = pattern[2:]
		}

		switch pattern[1] {
		case 'd':
			{
				if text[0] >= '0' && text[0] <= '9' {
					matched, consumed := matchHere(text[1:], nextPattern)
					return matched, consumed + 1
				}
			}
		case 'w':
			if (text[0] >= '0' && text[0] <= '9') || (text[0] == '_') || (text[0] >= 'a' && text[0] <= 'z') || (text[0] >= 'A' && text[0] <= 'Z') {
				matched, consumed := matchHere(text[1:], nextPattern)
				return matched, consumed + 1
			}
		}

		// Backtrack pattern
		if pattern[1] >= '0' && pattern[1] <= '9' {
			idx := (pattern[1] - '0') - 1
			// fmt.Printf("idx: %v\n", idx)
			// fmt.Printf("capture groups: %v\n", captureGroups)
			// fmt.Println(pattern)
			// fmt.Println(string(text))
			newPattern := captureGroups[idx]
			// fmt.Printf("new pattern: %v\n", newPattern)

			if len(pattern) > 2 {
				newPattern += pattern[2:]
			}
			return matchHere(text, newPattern)
		}

		// fmt.Println("matchHere returning false: escape sequence did not match")
		return false, 0
	}

	if len(pattern) >= 2 && len(text) > 0 {
		if pattern[1] == '+' {
			return matchRepetition(pattern[0:1], text, pattern[2:], true)
		}
		if pattern[1] == '?' {
			if len(text) > 0 {
				// Try matching the atom once
				matched, consumed := matchHere(text, pattern[:1])
				if matched && consumed > 0 {
					// If it matches once, continue with the rest of the pattern
					if restMatched, restConsumed := matchHere(text[consumed:], pattern[2:]); restMatched {
						return true, consumed + restConsumed
					}
				}
			}
			// Zero occurrence case: skip the atom
			return matchHere(text, pattern[2:])
		}
	}

	if len(text) > 0 && (pattern[0] == text[0] || pattern[0] == '.') {
		matched, consumed := matchHere(text[1:], pattern[1:])
		return matched, consumed + 1
	}

	if len(text) > 0 && pattern[0] == '|' {
		return true, 0
	}

	// fmt.Println("matchHere returning false: literal/any char did not match")
	return false, 0
}

func matchRepetition(atom string, text []byte, pattern string, atLeastOne bool) (bool, int) {
	// fmt.Println()
	// fmt.Println("Inside of Match Repetition")
	// fmt.Printf("text: %v\n", string(text))
	// fmt.Printf("atom: %v\n", atom)
	// fmt.Printf("pattern: %v\n", pattern)
	// fmt.Printf("at least one: %v\n", atLeastOne)
	// fmt.Println()

	orig := text
	var consumedList []int
	totalConsumed := 0

	cheated := false

	// Match at least one if required
	if atLeastOne {
		if len(text) == 0 {
			return false, 0
		}
		matched, consumed := matchHere(text, atom)
		if !matched || consumed == 0 {
			return false, 0
		}
		consumedList = append(consumedList, consumed)
		totalConsumed += consumed
		text = text[consumed:]
	}

	// Greedily consume as many atoms as possible
	for {
		// fmt.Printf("inside of match rep\n")
		matched, consumed := matchHere(text, atom)
		if !matched || consumed == 0 {
			break
		}
		consumedList = append(consumedList, consumed)
		totalConsumed += consumed
		text = text[consumed:]
	}

	// Cheat
	if pattern == "" && backupRestOfPattern != "" && atom[1] == '^' {
		pattern = backupRestOfPattern
		cheated = true
	}

	// Prefix sum for backtracking
	prefix := make([]int, len(consumedList)+1)
	for i := 0; i < len(consumedList); i++ {
		prefix[i+1] = prefix[i] + consumedList[i]
	}

	// fmt.Println("After greedy")
	// fmt.Println(backupRestOfPattern)
	// fmt.Println("After greedy")

	// Try matching the rest of the pattern with backtracking
	minReps := 0
	if atLeastOne {
		minReps = 1
	}

	for reps := len(consumedList); reps >= minReps; reps-- {
		bytesConsumed := prefix[reps]
		remaining := orig[bytesConsumed:]
		matched, remConsumed := matchHere(remaining, pattern)
		if matched {
			if cheated {
				return true, bytesConsumed
			}
			return true, bytesConsumed + remConsumed
		}
	}

	// fmt.Println("matchRepetition returning false: remaining pattern did not match")
	return false, 0
}

func matchLine(line []byte, pattern string) (bool, error) {
	var ok bool

	// Reset global variables
	parenthesisIdx = 0
	parenthesisStack = nil
	backupRestOfPattern = ""

	// Find the () count - we need to count only top-level parentheses
	groupCount := 0
	for _, c := range pattern {
		if c == '(' {
			groupCount++
		}

	}

	captureGroups = make([]string, groupCount)

	ok = match(line, pattern)

	return ok, nil
}
