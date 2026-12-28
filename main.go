package main

import (
	"fmt"
	"strings"
	"unicode"
	"io"
	"os"
	"slices"
	"cmp"
)

type entry struct {
	word string
	amount int
}

const SHOW_COUNT int = 10

func count(str string) map[string]int {
	var freq = make(map[string]int)

	for word := range strings.FieldsFuncSeq(str, func (r rune) bool {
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

func sorted(freq map[string]int) []entry {
	entries := make([]entry, 0, len(freq))

	for word, amount := range freq {
		entries = append(entries, entry{word, amount})
	}
	
	slices.SortFunc(entries, func (a, b entry) int {
		if a.amount != b.amount {
			return cmp.Compare(b.amount, a.amount)
		}
		return cmp.Compare(a.word, b.word)
	})

	return entries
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
	entries := sorted(freq)

	for _, e := range entries[:min(SHOW_COUNT, len(entries))] {
		fmt.Println(e.word, ": ", e.amount)
	}
}
