package main

import (
	"fmt"
	"strings"
	"unicode"
	"io"
	"os"
)

func count(str string) map[string]int {
	var freq = make(map[string]int)

	for word := range strings.FieldsFuncSeq(str, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '-' && r != '_'
	}) {
		word = strings.ToLower(word)
		word = strings.Trim(word, "-'")
		if word == "" {
			continue
		}
		freq[word]++
	}

	return freq
}

func read(in io.Reader) (string, error) {
	data, err := io.ReadAll(in)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func main() {
	str, err := read(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	freq := count(str)

	for word, qt := range freq {
		fmt.Println(word, ": ", qt)
	}
}
