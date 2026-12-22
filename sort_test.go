package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSortAlpha(t *testing.T) {
	assert.Equal(t, -1, sortByAlpha("abc", "abd"))
	assert.Equal(t, 1, sortByAlpha("abc", "abaa"))
	assert.Equal(t, -1, sortByAlpha("abc", "abca"))
}

func TestSortLength(t *testing.T) {
	assert.Equal(t, -1, sortByLength("abc", "abd"))
	assert.Equal(t, -1, sortByLength("abc", "abaa"))
	assert.Equal(t, -1, sortByLength("abc", "abca"))
	assert.Equal(t, 1, sortByLength("abc", "ab"))
	assert.Equal(t, 1, sortByLength("abc", "ad"))
}

func TestSortWords(t *testing.T) {
	words := []string{"hello", "bar", "foo", "why", "um"}
	sortWords(words)
	expected := []string{"bar", "foo", "hello", "um", "why"}
	assert.Equal(t, expected, words)

	*sortLength = true
	t.Cleanup(func() {
		*sortLength = false
		*sortAlpha = false
	})

	sortWords(words)
	expected = []string{"um", "bar", "foo", "why", "hello"}
	assert.Equal(t, expected, words)
}
