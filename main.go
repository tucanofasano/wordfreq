package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Hello World!")

	var freq = make(map[string]int)

	var str = "The quick dog jumped over and over over the dog, who was quick."
	for word := range strings.FieldsSeq(str) {
		word = strings.ToLower(word)
		freq[word]++
	}

	for word, qt := range freq {
		fmt.Println(word, ": ", qt)
	}
}
