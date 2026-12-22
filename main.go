package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
)

func getPuzzle() (rune, uint32) {
	confirmed := false

	center := ""
	chars := ""
	for !confirmed {
		fmt.Printf("Enter (single) center letter: ")
		fmt.Scanln(&center)

		for len(center) != 1 {
			fmt.Printf("Enter (single) center letter: ")
			fmt.Scanln(&center)
		}

		fmt.Printf("Enter other characters: ")
		fmt.Scanln(&chars)

		fmt.Printf("These letters correct? (%s)%s [y/N]:", center, chars)
		confirm := ""
		fmt.Scanln(&confirm)
		confirmed = strings.ToLower(confirm) == "y"
	}

	return rune(strings.ToLower(center)[0]), ToMask(strings.ToLower(center + chars))
}

func sortByAlpha(a string, b string) int {
	if a > b {
		return 1
	} else if a < b {
		return -1
	}

	return 0
}

func sortByLength(a string, b string) int {
	if len(a) > len(b) {
		return 1
	} else if len(a) < len(b) {
		return -1
	}
	return sortByAlpha(a, b)
}

func sortWords(words []string) {
	if *sortLength {
		slices.SortFunc(words, sortByLength)
	} else {
		slices.SortFunc(words, sortByAlpha)
	}
}

func main() {
	start(phaseParams)
	flag.Parse()
	valid := Validator{}
	if err := valid.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Parameters are invalid: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}
	stop(phaseParams)

	start(phaseLoad)
	trie, err := loadWords()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse/load word list: %v\n", err)
		os.Exit(2)
	}
	stop(phaseLoad)

	if *saveFile != "" {
		start(phaseSave)
		if err := trie.Save(*saveFile); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to save analyzed dictionary: %v", err)
			os.Exit(3)
		}
		stop(phaseSave)
	}

	center, puzzle := getPuzzle()
	start(phaseAnalyze)
	words := trie.Match(center, puzzle, "", false)
	stop(phaseAnalyze)

	start(phaseSort)
	sortWords(words)
	stop(phaseSort)

	start(phaseOutput)
	fmt.Println("Matching words:")
	for _, word := range words {
		fmt.Println(word)
	}
	stop(phaseOutput)

	if *profile {
		printTimes()
	}
}
