package main

import (
	"fmt"
	"os"
	"strings"
)

func readWords() ([]string, error) {
	contents, err := os.ReadFile(*wordFile)
	if err != nil {
		return nil, err
	}

	words := make([]string, 0)
	delimit := func(char rune) bool {
		return char == '\n' || char == '\r' || char == '\t' || char == ' ' || char == ','
	}
	for _, word := range strings.FieldsFunc(string(contents), delimit) {
		letters := make([]string, 0)

		for _, letter := range strings.ToLower(word) {
			if letter >= 'a' && letter <= 'z' {
				letters = append(letters, string(letter))
			}
		}

		if len(letters) > 0 {
			words = append(words, strings.Join(letters, ""))
		}
	}

	return words, nil
}

func loadWords() (*Letter, error) {
	// root contains no character, so its mask provides the values of the letters present
	// just like any sequential letter would
	root := &Letter{}
	if *wordFile != "" {
		words, err := readWords()
		if err != nil {
			return nil, fmt.Errorf("failed to load word list from %s: %w", *wordFile, err)
		}

		for _, word := range words {
			root.Add(word)
		}
	} else if *loadFile != "" {
		contents, err := os.ReadFile(*loadFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load serialized words from %s: %w", *loadFile, err)
		}

		root.Load(contents)
	}

	return root, nil
}
