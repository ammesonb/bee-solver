package main

import (
	"errors"
	"fmt"
	"time"
)

type phase uint

const (
	phaseParams phase = iota
	phaseLoad
	phaseAnalyze
	phaseSave
	phaseSort
	phaseOutput
)

var started = map[phase]time.Time{}
var elapsed = map[phase]time.Duration{}

func start(name phase) {
	started[name] = time.Now()
}

func stop(name phase) error {
	if _, ok := started[name]; !ok {
		return errors.New("Timer was never started")
	}
	elapsed[name] = time.Since(started[name])

	return nil
}

func printTimes() {
	fmt.Println("## Performance")
	fmt.Printf("Parameter validation: %s\n", elapsed[phaseParams].String())
	fmt.Printf("Loading words: %s\n", elapsed[phaseLoad].String())
	if *saveFile != "" {
		fmt.Printf("Saving trie: %s\n", elapsed[phaseSave].String())
	}
	fmt.Printf("Analyzing puzzle: %s\n", elapsed[phaseAnalyze].String())
	fmt.Printf("Ordering words: %s\n", elapsed[phaseSort].String())
	fmt.Printf("Outputting solution: %s\n", elapsed[phaseOutput].String())
}
