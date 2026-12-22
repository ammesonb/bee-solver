package main

import (
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

var words = `word
"test",
Bar #Foo

` + "\t" + `
um,why-
`

func TestReadWords(t *testing.T) {
	path := makeFile(t)
	os.WriteFile(path, []byte(words), 0600)

	oldWord := *wordFile
	t.Cleanup(func() { *wordFile = oldWord })

	*wordFile = "./does-not-exist"
	words, err := readWords()
	assert.Nil(t, words)
	assert.ErrorIs(t, err, fs.ErrNotExist)

	*wordFile = path
	words, err = readWords()
	assert.NoError(t, err)
	expected := []string{"word", "test", "bar", "foo", "um", "why"}
	assert.Len(t, words, len(expected))
	assert.Equal(t, expected, words)
}
