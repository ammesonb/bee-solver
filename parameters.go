package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
)

var wordFile *string = flag.String("words", "", "File containing dictionary words, one per line")
var loadFile *string = flag.String("load", "", "Load from the provided file")
var saveFile *string = flag.String("save", "", "Save to the provided file")
var sortAlpha *bool = flag.Bool("sort-alpha", false, "Sort results alphabetically")
var sortLength *bool = flag.Bool("sort-length", false, "Sort results by length")
var profile *bool = flag.Bool("profile", false, "Output timings after completion")

var errProvideSource = fmt.Errorf("must provide exactly one of --words or --load")
var errAmbiguousSort = fmt.Errorf("must set at most one of --sort-alpha and --sort-length")

// Validator ensures the provided parameters are valid
type Validator struct {
	errs []error
}

// Record adds a validation error to the slice
func (v *Validator) Record(e error) {
	v.errs = append(v.errs, e)
}

// Validate ensures the parameters are valid and returns errors, if any
func (v *Validator) Validate() error {
	if err := ensureSource(); err != nil {
		v.Record(err)
	}
	if err := ensureSave(); err != nil {
		v.Record(err)
	}
	if err := ensureSort(); err != nil {
		v.Record(err)
	}
	return errors.Join(v.errs...)
}

func ensureSource() error {
	if *wordFile == "" && *loadFile == "" {
		return errProvideSource
	} else if *wordFile != "" && *loadFile != "" {
		return errProvideSource
	}

	source := *wordFile
	if *loadFile != "" {
		source = *loadFile
	}

	stats, err := os.Stat(source)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("file %s does not exist", source)
		} else if errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("could not read source file %s", source)
		}
		return fmt.Errorf("failed to check source %s: %w", source, err)
	}

	if stats.IsDir() {
		return fmt.Errorf("path %s is directory, not file", source)
	}

	return nil
}

func ensureSave() error {
	if *saveFile == "" {
		return nil
	}

	stats, err := os.Stat(*saveFile)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}

		// File doesn't exist means safe to write
		return nil
	}

	if stats.IsDir() {
		return fmt.Errorf("Cannot save to %s, path is directory", *saveFile)
	}

	return nil
}

func ensureSort() error {
	if *sortAlpha && *sortLength {
		return errAmbiguousSort
	}

	return nil
}
