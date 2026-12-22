package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func makeFile(t *testing.T) (path string) {
	t.Helper()

	dir := t.TempDir()
	path = filepath.Join(dir, "words.txt")
	if err := os.WriteFile(path, []byte{}, 0600); err != nil {
		assert.Fail(t, "Failed to write data to file %s", path)
	}

	return
}

func TestValidator(t *testing.T) {
	validator := Validator{}
	errs := []error{
		errors.New("first"),
		errors.New("second"),
	}
	validator.Record(errs[0])
	validator.Record(errs[1])

	path := makeFile(t)
	words := *wordFile
	t.Cleanup(func() { *wordFile = words })

	*wordFile = path

	assert.ErrorIs(t, validator.Validate(), errs[0])
	assert.ErrorIs(t, validator.Validate(), errs[1])
}

func TestEnsureSource(t *testing.T) {
	assert.ErrorIs(t, ensureSource(), errProvideSource, "Defaults are invalid")

	path := makeFile(t)
	oldWord := *wordFile
	oldLoad := *loadFile
	t.Cleanup(func() {
		*wordFile = oldWord
		*loadFile = oldLoad
	})

	*wordFile = "foo"
	*loadFile = "bar"
	assert.ErrorIs(t, ensureSource(), errProvideSource, "Load and parse together are invalid")

	*wordFile = ""
	*loadFile = path
	assert.NoError(t, ensureSource(), "Just load file is valid")

	*loadFile = ""
	*wordFile = path
	assert.NoError(t, ensureSource(), "Just word file is valid")

	*wordFile = "./not-exists"
	assert.ErrorContains(t, ensureSource(), "does not exist", "Missing file is not valid")
	*wordFile = filepath.Dir(path)
	assert.ErrorContains(t, ensureSource(), "is directory", "Directories are not valid")
}

func TestEnsureSave(t *testing.T) {
	assert.NoError(t, ensureSave(), "Defaults are valid")

	path := makeFile(t)
	oldSave := *saveFile
	t.Cleanup(func() { *saveFile = oldSave })

	*saveFile = "./does-not-exist"
	assert.NoError(t, ensureSave(), "nonexistent file can be saved to")

	*saveFile = path
	assert.NoError(t, ensureSave(), "Overwriting existing file is allowed")

	*saveFile = filepath.Dir(path)
	assert.ErrorContains(t, ensureSave(), "path is directory", "Directory is not valid save path")
}

func TestEnsureSort(t *testing.T) {
	assert.NoError(t, ensureSort(), "Default sort is valid")
	oldAlpha := *sortAlpha
	oldLen := *sortLength
	t.Cleanup(func() {
		*sortAlpha = oldAlpha
		*sortLength = oldLen
	})

	*sortLength = true
	*sortAlpha = true
	assert.ErrorIs(t, ensureSort(), errAmbiguousSort, "Cannot set both sort flags")
}
