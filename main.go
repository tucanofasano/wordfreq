package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	var freq = make(map[string]int)

	var str = "The quick dog jumped over and over over the dog, who was quick. i-quick-dev. Eow wow wow. No way. -i- - -hla- -dog"
	for word := range strings.FieldsFuncSeq(str, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '-'
	}) {
		word = strings.ToLower(word)
		word = strings.Trim(word, "-'")
		if word == "" {
			continue
		}
		freq[word]++
	}

	for word, qt := range freq {
		fmt.Println(word, ": ", qt)
	}
}
